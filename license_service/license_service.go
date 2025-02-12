package license_service

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"gitlab.com/l3178/sdk-go/core/models/objects"
	core_request "gitlab.com/l3178/sdk-go/core/models/request"
	core_response "gitlab.com/l3178/sdk-go/core/models/response"
	"gitlab.com/l3178/sdk-go/license_client"
	"gitlab.com/l3178/sdk-go/license_file"
)

// LicenseService provides various methods to manage licenses and interact with LicenseSpring.
type LicenseService struct {
	LicenseClient license_client.LicenseClient
	LicenseData   *objects.LicenseData
	DataStorage   license_file.DataStorage
	objects.OfflineActivationGuard
}

// Configure function is called to set the configuration data of the license service object.
func (ls *LicenseService) Configure(apiKey, sharedKey, productCode string, verbose bool, verifySignature bool, enableGuardFile bool, cryptoProvider license_file.CryptoProvider, data_location license_file.DataLocation, gracePeriod, syncPeriod int) {
	config := license_client.NewLicenseClientConfigurationCustom(cryptoProvider, data_location, apiKey, sharedKey, productCode, gracePeriod, syncPeriod)
	config.Verbose = verbose
	config.VerifySignature = verifySignature
	config.EnableGuardFile = enableGuardFile
	ls.LicenseClient = license_client.NewLicenseClient(config)
	ls.DataStorage = license_file.DataStorage{
		CryptoProvider: cryptoProvider,
		DataLocation:   data_location,
	}
}

// ActivateLicense activates a license using the provided credentials.
// It retrieves the license data from the server, updates the local license data, sets default values,
// and saves the updated license information to the license file.
func (ls *LicenseService) ActivateLicense(ctx context.Context) (*objects.LicenseData, error) {
	config := ls.LicenseClient.LicenseClientConfiguration

	authData := ls.LicenseData.AuthenticationData

	// create a request using config
	request := core_request.ActivationRequest{
		LicenseRequest: core_request.LicenseRequest{
			HardwareId: config.HardwareId,
			Product:    config.ProductCode,
			Auth:       authData,
		},
	}

	resp := ls.LicenseClient.ActivateLicense(ctx, request)

	if resp.Error != nil {
		return &objects.LicenseData{}, resp.Error
	}

	lr := resp.Value

	ld, err := ls.UpdateDataFromOnlineLicenseResponse(lr)
	if err != nil {
		return &objects.LicenseData{}, err
	}

	// Reaching this point means that the license was activated from the platform without error.
	// So, we can assume certian fields are at their default value.
	ld.SetDefaultValues()
	ld.SetProductCodeHardwareId(config.ProductCode, config.HardwareId)

	ls.DataStorage.SaveLicense(ld, config.HardwareId, config.SharedKey)

	return ld, nil

}

// DeactivateLicense sends a request to deactivate the license. If successful, it updates the active status in the license data,
// decrements the activation count in the local license file, and saves the changes.
// If the removeLocalData argument is set to true, it also removes the license data from local storage.
func (ls *LicenseService) DeactivateLicense(ctx context.Context, removeLocalData bool) error {
	config := ls.LicenseClient.LicenseClientConfiguration

	ld := ls.LicenseData
	authData := ld.AuthenticationData

	// create a request using config
	request := core_request.LicenseRequest{
		HardwareId: config.HardwareId,
		Product:    config.ProductCode,
		Auth:       authData,
	}

	err := ls.LicenseClient.DeactivateLicense(ctx, request)

	if err == nil {
		ld.UpdateActiveFlag(false)
		ld.DecrementTimesActivated()
		ls.DataStorage.SaveLicense(ld, config.HardwareId, config.SharedKey)
	}
	if removeLocalData {
		ls.DataStorage.ClearLocalStorage(config.ProductCode)
	}

	return err

}

// CheckLicense creates a request for the check_license endpoint of the LicenseSpring API.
// It first synchronizes consumptions with the LicenseSpring server, then sends the request to the check_license endpoint.
// Based on the response, it resets the grace period, updates the license status, updates the floating status,
// and finally saves the updated license data to the license file.
func (ls *LicenseService) CheckLicense(ctx context.Context) (*objects.LicenseData, error) {
	config := ls.LicenseClient.LicenseClientConfiguration
	ld := ls.LicenseData

	authData := ld.AuthenticationData

	ls.SyncConsumption(ctx, false, 0)

	// create a request using config
	request := core_request.ActivationRequest{
		LicenseRequest: core_request.LicenseRequest{
			HardwareId: config.HardwareId,
			Product:    config.ProductCode,
			Auth:       authData,
		},
	}

	resp := ls.LicenseClient.CheckLicense(ctx, request)

	if resp.Error != nil {
		if !ls.LicenseData.IsFloating ||
			(ls.LicenseData.IsFloatingCloud && ld.HoursRemaining(ld.FloatingPeriod) > 0) && ls.IsInGracePeriod(resp.Error) {
		} else {
			ld.UpdateStatusFromError(resp.Error)
		}
		return &objects.LicenseData{}, resp.Error
	}

	// reaching this point means it is licensed
	ld.IsUnlicensedCopy = false

	ld.ResetGracePeriodStartDate()

	lr := resp.Value

	ld, err := ls.UpdateDataFromOnlineCheckResponse(lr)
	if err != nil {
		return &objects.LicenseData{}, err
	}
	if ld.IsFloatingorFloatingCloud() {
		ld.UpdateFloatingPeriod()
	}

	ls.DataStorage.SaveLicense(ld, config.HardwareId, config.SharedKey)

	return ld, nil

}

func (ls *LicenseService) IsInGracePeriod(err error) bool {

	gracePeriod := ls.LicenseClient.LicenseClientConfiguration.GracePeriod
	if gracePeriod > 0 && isInternetErrorString(err) {
		ls.LicenseData.UpdateGracePeriodStartDate()
		return time.Now().UTC().Before(ls.LicenseData.GracePeriodEnd(gracePeriod))
	}
	return false
}

func isInternetErrorString(err error) bool {
	if err == nil {
		return false
	}
	errMsg := err.Error()
	return containsAny(errMsg, []string{
		"no such host",
		"network is unreachable",
		"connection refused",
		"i/o timeout",
		"dial tcp",
	})
}

func containsAny(s string, substrings []string) bool {
	for _, sub := range substrings {
		if contains := strings.Contains(s, sub); contains {
			return true
		}
	}
	return false
}

// UpdateDataFromOnlineLicenseResponse updates the license data using the license check response from the server.
// This function is not applicable in offline or air-gapped modes and does not modify fields related to isActivatedOffline or isAirGapped.
func (ls *LicenseService) UpdateDataFromOnlineLicenseResponse(licenseResponse core_response.LicenseResponse) (*objects.LicenseData, error) {
	ld := ls.LicenseData

	ld.ID = licenseResponse.Id
	ld.IsActive = licenseResponse.Active
	ld.IsEnabled = licenseResponse.LicenseEnabled
	ld.LicenseType = licenseResponse.LicenseType

	ld.IsTrial = licenseResponse.IsTrial
	ld.TrialPeriod = licenseResponse.TrialPeriod
	ld.ValidityPeriod = licenseResponse.ValidityPeriod
	ld.MaintenancePeriod = licenseResponse.MaintenancePeriod
	ld.IsFloating = licenseResponse.IsFloating
	ld.IsFloatingCloud = licenseResponse.IsFloatingCloud
	ld.FloatingTimeout = licenseResponse.FloatingTimeout
	ld.MaxFloatingUsers = licenseResponse.MaxFloatingUsers
	ld.MaxBorrowTime = licenseResponse.MaxBorrowTime
	ld.PreventVm = licenseResponse.PreventVm
	ld.IsAirGapped = licenseResponse.IsAirGapped
	ld.Signature = licenseResponse.LicenseSignature
	ld.StartDate = licenseResponse.StartDate
	ld.TimesActivated = licenseResponse.TimesActivated
	ld.MaxActivations = licenseResponse.MaxActivations
	ld.TransferCount = licenseResponse.TransferCount
	ld.TransferLimit = licenseResponse.MaxTransfers
	ld.IsBorrowed = licenseResponse.IsBorrowed
	ld.SubscriptionGracePeriod = licenseResponse.GracePeriod
	ld.IsOfflineActivated = licenseResponse.IsOfflineActivated
	ld.Metadata = licenseResponse.Metadata
	// ld.FloatingInUse = licenseResponse.FloatingInUse

	ld.SubscriptionGracePeriod = licenseResponse.GracePeriod

	if licenseResponse.LicenseType == objects.LicenseTypeConsumption {

		ld.TotalConsumptions = licenseResponse.TotalConsumptions
		ld.MaxConsumptions = licenseResponse.MaxConsumptions
		ld.MaxOverages = licenseResponse.MaxOverages
		ld.AllowOverages = licenseResponse.AllowOverages
		ld.AllowUnlimitedConsumptions = licenseResponse.AllowUnlimitedConsumptions
		ld.ResetConsumption = licenseResponse.ResetConsumption
		ld.ConsumptionPeriod = licenseResponse.ConsumptionPeriod
		ld.AllowNegativeConsumptions = licenseResponse.AllowNegativeConsumptions
	}

	ld.Customer = objects.Customer(licenseResponse.Customer)
	ld.User = objects.User(licenseResponse.User)

	if licenseResponse.IsAirGapped {
		ld.PolicyID = licenseResponse.Id
	}

	ld.IsDirty = true
	return ld, nil
}

func (ls *LicenseService) UpdateDataFromOnlineCheckResponse(licenseResponse core_response.CheckResponse) (*objects.LicenseData, error) {
	ld := ls.LicenseData
	ld.ID = licenseResponse.Id
	ld.IsActive = licenseResponse.LicenseActive
	ld.IsEnabled = licenseResponse.LicenseEnabled
	ld.IsExpired = licenseResponse.IsExpired
	ld.LicenseType = licenseResponse.LicenseType

	ld.IsTrial = licenseResponse.IsTrial
	ld.TrialPeriod = licenseResponse.TrialPeriod
	ld.ValidityPeriod = licenseResponse.ValidityPeriod
	ld.MaintenancePeriod = licenseResponse.MaintenancePeriod
	ld.IsFloating = licenseResponse.IsFloating
	ld.IsFloatingCloud = licenseResponse.IsFloatingCloud
	ld.FloatingTimeout = licenseResponse.FloatingTimeout
	ld.MaxFloatingUsers = licenseResponse.MaxFloatingUsers
	ld.MaxBorrowTime = licenseResponse.MaxBorrowTime
	ld.PreventVm = licenseResponse.PreventVm
	ld.IsAirGapped = licenseResponse.IsAirGapped
	ld.Signature = licenseResponse.LicenseSignature
	ld.StartDate = licenseResponse.StartDate
	ld.TimesActivated = licenseResponse.TimesActivated
	ld.MaxActivations = licenseResponse.MaxActivations
	ld.TransferCount = licenseResponse.TransferCount
	ld.TransferLimit = licenseResponse.MaxTransfers
	ld.IsBorrowed = licenseResponse.IsBorrowed
	ld.SubscriptionGracePeriod = licenseResponse.GracePeriod
	ld.IsOfflineActivated = licenseResponse.IsOfflineActivated
	ld.Metadata = licenseResponse.Metadata
	ld.FloatingInUseDevices = licenseResponse.FloatingInUseDevices

	ld.SubscriptionGracePeriod = licenseResponse.GracePeriod

	if licenseResponse.LicenseType == objects.LicenseTypeConsumption {

		ld.TotalConsumptions = licenseResponse.TotalConsumptions
		ld.MaxConsumptions = licenseResponse.MaxConsumptions
		ld.MaxOverages = licenseResponse.MaxOverages
		ld.AllowOverages = licenseResponse.AllowOverages
		ld.AllowUnlimitedConsumptions = licenseResponse.AllowUnlimitedConsumptions
		ld.ResetConsumption = licenseResponse.ResetConsumption
		ld.ConsumptionPeriod = licenseResponse.ConsumptionPeriod
		ld.AllowNegativeConsumptions = licenseResponse.AllowNegativeConsumptions
	}

	ld.Customer = objects.Customer(licenseResponse.Customer)
	ld.User = objects.User(licenseResponse.User)

	if licenseResponse.IsAirGapped {
		ld.PolicyID = licenseResponse.Id
	}

	ld.IsDirty = true
	return ld, nil
}

// SyncConsumption creates an AddConsumption request and sends it to the corresponding endpoint on the LicenseSpring API.
// It uses the value of license_data.LocalConsumption to update the consumption state on the server.
// If the requestOverage argument is true, the maxOverages value is also sent, allowing the server to increase the number of overages.
// The response is then used to update the local license file with the new consumption data.
func (ls *LicenseService) SyncConsumption(ctx context.Context, requestOverage bool, maxOverages int) (*objects.LicenseData, error) {

	if ls.LicenseData.LocalConsumptions == 0 && !requestOverage {
		return &objects.LicenseData{}, nil
	}

	config := ls.LicenseClient.LicenseClientConfiguration

	ld := ls.LicenseData
	authData := ld.AuthenticationData

	request := core_request.ConsumptionRequest{
		LicenseRequest: core_request.LicenseRequest{
			HardwareId: config.HardwareId,
			Product:    config.ProductCode,
			Auth:       authData,
		},
		Consumptions:  ld.LocalConsumptions,
		MaxOverages:   maxOverages,
		AllowOverages: requestOverage,
	}

	resp := ls.LicenseClient.AddConsumption(ctx, request)

	if resp.Error != nil {
		return &objects.LicenseData{}, resp.Error
	}

	cr := resp.Value
	ld.SetConsumption(cr.TotalConsumptions, cr.MaxConsumptions, cr.AllowOverages, cr.MaxOverages, cr.AllowUnlimitedConsumptions)
	ls.DataStorage.SaveLicense(ld, config.HardwareId, config.SharedKey)

	return ld, nil

}

// ReleaseFloatingLicense creates a request to release a floating license and sends it to the LicenseSpring API's floating release endpoint.
// If the release is successful, it revokes the floating license locally and updates the license file with the new state.
func (ls *LicenseService) ReleaseFloatingLicense(ctx context.Context) error {

	ld := ls.LicenseData

	if !ld.IsFloatingorFloatingCloud() {
		return fmt.Errorf("license is not floating or floating cloud")
	}

	config := ls.LicenseClient.LicenseClientConfiguration

	authData := ld.AuthenticationData

	request := core_request.LicenseRequest{
		HardwareId: config.HardwareId,
		Product:    config.ProductCode,
		Auth:       authData,
	}

	err := ls.LicenseClient.FloatingRelease(ctx, request)
	if err == nil {
		ld.RevokeFloatingLicense()
		ls.DataStorage.SaveLicense(ld, config.HardwareId, config.SharedKey)

	}

	return err

}

// Borrow creates a borrow request using the borrowed_until argument and sends it to the LicenseSpring API.
// Based on the API response, it updates the local license file. Borrowing extends the floating period of a floating license,
// provided it is allowed and the borrowed_until value does not exceed the maximum allowable borrow period.
// If the borrowed_until argument is nil, the borrow time is set to the maximum allowed borrow duration.
func (ls *LicenseService) Borrow(ctx context.Context, borrowed_untill *time.Time) error {

	ld := ls.LicenseData

	if !ld.IsFloatingorFloatingCloud() {
		return fmt.Errorf("license is not floating or floating cloud")
	}

	config := ls.LicenseClient.LicenseClientConfiguration

	authData := ld.AuthenticationData

	var borrowed_untill_value time.Time
	if borrowed_untill == nil {
		extended_time := ld.FloatingPeriod.Add(time.Duration(ld.MaxBorrowTime) * time.Hour).UTC()
		borrowed_untill_value = extended_time
	} else {
		borrowed_untill_value = *borrowed_untill
	}

	request := license_client.FloatingBorrowRequest{
		LicenseRequest: license_client.LicenseRequest{
			HardwareId: config.HardwareId,
			Product:    config.ProductCode,
			Auth:       authData,
		},
		BorrowedUntil: borrowed_untill_value.Format("2006-01-02T15:04:05Z"),
	}

	borrowResp := ls.LicenseClient.FloatingBorrow(ctx, request)

	if borrowResp.Error == nil {
		borrowed_time := borrowResp.Value.BorrowedUntil
		ld.UpdateFloatingPeriodBorrowed(borrowed_time)
		ld.SetBorrowed(true)

		ls.DataStorage.SaveLicense(ld, config.HardwareId, config.SharedKey)

	}

	return borrowResp.Error
}

// BorrowHoursAndDays gets two integers, hours and days and converts them into a valid time type and calls the Borrow() function
func (ls *LicenseService) BorrowHoursAndDays(ctx context.Context, hours, days int) error {
	if hours <= 0 && days <= 0 {
		return fmt.Errorf("either hours or days have negative values")
	}

	borrowed_until := time.Now().Add(time.Duration(hours+24*days) * time.Hour)
	return ls.Borrow(ctx, &borrowed_until)

}

// LocalCheck validates various criteria in the current license data and returns a struct
// containing the results of each check as individual fields.
func (ls *LicenseService) LocalCheck(verifySignature bool) core_response.LocalCheckResponse {

	config := ls.LicenseClient.LicenseClientConfiguration
	ld := ls.LicenseData

	var local_check_response core_response.LocalCheckResponse

	local_check_response.ProductMismatch = (ld.ProductCode != config.ProductCode)
	device_licensed := (ld.HardwareID != config.HardwareId)
	local_check_response.DeviceLicensed = device_licensed
	ld.IsUnlicensedCopy = !device_licensed
	local_check_response.LicenseActive = ld.IsActive
	local_check_response.IsExpired = ld.IsExpired
	local_check_response.LicenseEnabled = ld.IsEnabled
	local_check_response.FloatingExpired = ls.IsFloatingPeriodExpired()
	local_check_response.IsClockTampered = time.Now().After(ld.LastUsageData)

	return local_check_response

}

func (ls *LicenseService) IsFloatingPeriodExpired() bool {
	ld := ls.LicenseData
	return time.Now().After(*ld.FloatingPeriod)
}

func (ls *LicenseService) GetOfflineActivateData() (objects.OfflineActivationData, error) {
	conf := ls.LicenseClient.LicenseClientConfiguration
	hardwareId := conf.HardwareId
	currentDate := time.Now().UTC()
	authData := ls.LicenseData.AuthenticationData
	apiKey := conf.ApiKey

	productCode := conf.ProductCode

	activationReq := core_request.ActivationRequest{
		LicenseRequest: core_request.LicenseRequest{
			HardwareId: hardwareId,
			Product:    productCode,
			Auth:       authData,
		},
	}

	signingKey := authData.Key
	if authData.Username != "" {
		signingKey = authData.Username
	}

	generatedRequest := license_client.OfflineRequest{
		ApiKey:            apiKey,
		Date:              currentDate.Format(time.RFC1123),
		Request:           "activation",
		Signature:         ls.LicenseClient.OfflineLicenseSignature(currentDate, signingKey),
		RequestId:         uuid.New().String(),
		ActivationRequest: activationReq,
	}

	dataJSON, err := json.Marshal(generatedRequest)
	if err != nil {
		return objects.OfflineActivationData{}, err
	}

	dataStr := base64.StdEncoding.EncodeToString(dataJSON)

	var ret objects.OfflineActivationData
	ret.Data = dataStr
	ret.IsActivation = true
	ret.OfflineActivationGuard = ls.CreateActivationGuard(generatedRequest.RequestId)
	return ret, nil

}

func (ls *LicenseService) CreateActivationGuard(id string) objects.OfflineActivationGuard {
	hardwareId := ls.LicenseClient.LicenseClientConfiguration.HardwareId
	return objects.OfflineActivationGuard{
		Id:          id,
		DeviceId:    hardwareId,
		DateCreated: time.Now().UTC(),
	}
}

func (ls *LicenseService) CreateOfflineActivationFile(customFilePath string) (string, error) {
	offlineActivationData, err := ls.GetOfflineActivateData()
	if err != nil {
		return "", err
	}
	ds := ls.DataStorage
	conf := ls.LicenseClient.LicenseClientConfiguration
	path, err := ds.SaveOfflineRequest(offlineActivationData, customFilePath, offlineActivationData.IsActivation, conf.SharedKey)
	if err != nil {
		fmt.Printf("created offline activation request file, id %s at address %s\n", offlineActivationData.OfflineActivationGuard.Id, path)
	}
	return path, err
}

func (ls *LicenseService) ActivateLicenseOffline(offlineLicenseFilePath string) error {

	conf := ls.LicenseClient.LicenseClientConfiguration
	activationData, err := ls.DataStorage.LoadOfflineResponse(offlineLicenseFilePath, conf.EnableGuardFile, conf.SharedKey)
	if err != nil {
		return err
	}

	dataJSON, err := base64.StdEncoding.DecodeString(activationData.Data)
	if err != nil {
		return err
	}

	var license_response core_response.OfflineLicenseResponse
	err = json.Unmarshal(dataJSON, &license_response)
	if err != nil {
		return err
	}

	// auto response = dto::ActivateLicenseOfflineResponseDto::fromJsonString( decodedData );
	if activationData.UseGuard {
		err := ls.CheckActivationGuard(activationData.OfflineActivationGuard, license_response.RequestId)
		if err != nil {
			return err
		}
	}

	ld, err := ls.UpdateDataFromOnlineLicenseResponse(license_response.LicenseResponse)
	if err != nil {
		return err
	}

	config := ls.LicenseClient.LicenseClientConfiguration

	// Reaching this point means that the license was activated from the platform without error.
	// So, we can assume certian fields are at their default value.
	ld.SetDefaultValues()
	ld.SetProductCodeHardwareId(config.ProductCode, config.HardwareId)

	ls.DataStorage.SaveLicense(ld, config.HardwareId, config.SharedKey)
	ls.DataStorage.RemoveOfflineActivationData(offlineLicenseFilePath)
	return nil

}

func (ls *LicenseService) CheckActivationGuard(activationGuard objects.OfflineActivationGuard, id string) error {
	var guard objects.OfflineActivationGuard
	if (ls.OfflineActivationGuard == objects.OfflineActivationGuard{}) {
		guard = activationGuard
	} else {
		guard = ls.OfflineActivationGuard
	}
	if !guard.IsValid() {
		return fmt.Errorf("activation data is not valid, please restart activation process")
	} else if guard.Id != id {
		return fmt.Errorf("response file ID mismatch, please restart activation process")
	} else if guard.DeviceId != ls.LicenseClient.LicenseClientConfiguration.HardwareId {
		return fmt.Errorf("license does not belong to this device")
	} else {
		return nil
	}
}
