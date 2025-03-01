package license_service

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"gitlab.com/l3178/sdk-go/core/auth"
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
// To use the LicenseService module on any licenses, you first need to call the Configure function to initiate the
// LicenseService, LicenseData, LicenseClient, and LicenseStorage.
// If not using OAuth, input API key and shared key along with other arguments. You can use DefaultCryptoProvider and
// DefaultDataLocation.
// If using OAuth, set the isOauth to true, input the clientId and clientSecret, and cryptoKey along with other arguments.
// CryptoKey is used in the CryptoProvider as a password for encryption and decryption. In case of not using OAuth,
// shared key is used as the password. That is why in case of using OAuth, inputing the crypto key is required.

type ConfigurationOption func(*LicenseService)

func WithGracePeriod(gracePeriod int) ConfigurationOption {
	return func(s *LicenseService) {
		s.LicenseClient.GracePeriod = gracePeriod
	}
}

func WithCryptoProvider(cryptoProvider license_file.CryptoProvider) ConfigurationOption {
	return func(s *LicenseService) {
		s.LicenseClient.CryptoProvider = cryptoProvider
	}
}

func WithDataLocaion(dl license_file.DataLocation) ConfigurationOption {
	return func(s *LicenseService) {
		s.LicenseClient.DataLocation = dl
	}
}

func WithSyncPeriod(syncPeriod int) ConfigurationOption {
	return func(s *LicenseService) {
		s.LicenseClient.SyncPeriod = syncPeriod
	}
}

func WithVerbose(verbose bool) ConfigurationOption {
	return func(s *LicenseService) {
		s.LicenseClient.Verbose = verbose
	}
}

func WithVerifySignature(verifySig bool) ConfigurationOption {
	return func(s *LicenseService) {
		s.LicenseClient.VerifySignature = verifySig
	}
}

func WithEnableGuardFile(enableGuardFile bool) ConfigurationOption {
	return func(s *LicenseService) {
		s.LicenseClient.EnableGuardFile = enableGuardFile
	}
}

func WithAPIKey(apiKey string) ConfigurationOption {
	return func(s *LicenseService) {
		s.LicenseClient.ApiKey = apiKey
	}
}

func WithSharedKey(sharedKey string) ConfigurationOption {
	return func(s *LicenseService) {
		s.LicenseClient.SharedKey = sharedKey
	}
}

func WithProductCode(productCode string) ConfigurationOption {
	return func(s *LicenseService) {
		s.LicenseClient.ProductCode = productCode
	}
}

func WithAuthData(authData auth.Auth) ConfigurationOption {

	return func(s *LicenseService) {
		if s.LicenseData == nil {
			license_data := &objects.LicenseData{
				AuthenticationData: authData,
			}
			s.LicenseData = license_data
		} else {
			s.LicenseData.AuthenticationData = authData
		}
	}
}

func WithClientID(cliendId string) ConfigurationOption {
	return func(s *LicenseService) {
		s.LicenseClient.OauthClientID = cliendId
	}
}

func WithClientSecret(clientSecret string) ConfigurationOption {
	return func(s *LicenseService) {
		s.LicenseClient.OauthClientSecret = clientSecret
	}
}

func NewLicenseService(apiKey, sharedKey, productCode string, authData auth.Auth, opts ...ConfigurationOption) *LicenseService {
	// default
	ls := LicenseService{}
	license_data := &objects.LicenseData{
		AuthenticationData: authData,
	}
	ls.LicenseData = license_data
	config := license_client.NewLicenseClientConfiguration(apiKey, sharedKey, productCode)
	ls.LicenseClient = license_client.NewLicenseClient(config)
	ls.DataStorage = license_file.DataStorage{
		CryptoProvider: ls.LicenseClient.CryptoProvider,
		DataLocation:   ls.LicenseClient.DataLocation,
	}

	// Apply provided options
	for _, option := range opts {
		option(&ls)
	}
	return &ls

}

func NewLicenseServiceOAuth(clientId, clientSecret, CryptoKey string, productCode string, authData auth.Auth, opts ...ConfigurationOption) *LicenseService {
	// default
	ls := LicenseService{}
	license_data := &objects.LicenseData{
		AuthenticationData: authData,
	}
	ls.LicenseData = license_data
	config := license_client.NewLicenseClientConfigurationOAuth(clientId, clientSecret, CryptoKey, productCode)
	ls.LicenseClient = license_client.NewLicenseClient(config)
	ls.DataStorage = license_file.DataStorage{
		CryptoProvider: ls.LicenseClient.CryptoProvider,
		DataLocation:   ls.LicenseClient.DataLocation,
	}

	// Apply provided options
	for _, option := range opts {
		option(&ls)
	}
	return &ls

}

func (ls *LicenseService) UpdateConfiguration(opts ...ConfigurationOption) error {
	err := ls.validate()
	if err != nil {
		return err
	}
	for _, option := range opts {
		option(ls)
	}
	return nil
}

func (ls *LicenseService) validate() error {
	if (ls.LicenseClient == license_client.LicenseClient{}) {
		return errors.New("LicenseService.LicenseClient is empty. Please call the Configure function before using it")
	}
	if (ls.DataStorage == license_file.DataStorage{}) {
		return errors.New("LicenseService.DataStorage is empty. Please call the Configure function before using it")
	}
	if ls.LicenseData == nil {
		return errors.New("LicenseService.LicenseData is empty. Please call the Configure function before using it")
	}
	return nil
}

// ActivateLicense activates a license using the credentials provided in the configuration module inside the
// LicenseService. These credentials must have been set up using the Configure function.
// This function creates the license activation request, retrieves the license data from the server,
// updates the local license data, sets default values,
// and saves the updated license information to the license file.
func (ls *LicenseService) ActivateLicense(ctx context.Context) (*objects.LicenseData, error) {

	if err := ls.validate(); err != nil {
		return nil, err
	}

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
		return nil, fmt.Errorf("failed to activate license: %w", resp.Error)
	}

	lr := resp.Value

	ld, err := ls.CreateLicense(lr, authData, true)
	if err != nil {
		return nil, fmt.Errorf("failed to create a license data module: %w", err)
	}

	err = ls.DataStorage.SaveLicense(ld, config.HardwareId)
	if err != nil {
		return nil, fmt.Errorf("failed to store license: %w", err)
	}

	return ld, nil

}

// DeactivateLicense sends a request to license API to deactivate the license. If successful, it updates the active status
// in the license data, decrements the activation count in the local license file, and saves the changes.
// If the removeLocalData argument is set to true, it also removes the license data from local storage.
func (ls *LicenseService) DeactivateLicense(ctx context.Context, removeLocalData bool) error {

	if err := ls.validate(); err != nil {
		return err
	}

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
	if err != nil {
		return fmt.Errorf("failed to deactivate license: %w", err)
	}

	ld.UpdateActiveFlag(false)
	ld.DecrementTimesActivated()
	err = ls.DataStorage.SaveLicense(ld, config.HardwareId)
	if err != nil {
		return fmt.Errorf("failed to store license: %w", err)
	}

	if removeLocalData {
		err = ls.DataStorage.ClearLocalStorage(config.ProductCode)
		if err != nil {
			return fmt.Errorf("failed to clear local storage: %w", err)
		}
	}

	return nil

}

// CheckLicense creates a request for the check_license endpoint of the LicenseSpring's license API.
// It first synchronizes consumptions with the LicenseSpring server, then sends the request to the check_license endpoint.
// Based on the response, it resets the grace period, updates the license status, updates the floating status,
// and finally saves the updated license data to the license file.
func (ls *LicenseService) CheckLicense(ctx context.Context) (*objects.LicenseData, error) {

	if err := ls.validate(); err != nil {
		return nil, err
	}

	config := ls.LicenseClient.LicenseClientConfiguration
	ld := ls.LicenseData

	authData := ld.AuthenticationData

	ld, err := ls.SyncConsumption(ctx, false, 0)
	if err != nil {
		return nil, fmt.Errorf("failed to sync consumption: %w", err)
	}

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
		return nil, fmt.Errorf("failed to check license: %w", resp.Error)
	}

	ld.ResetGracePeriodStartDate()
	lr := resp.Value

	ld, err = ls.UpdateDataFromCheckResponse(lr)
	if err != nil {
		return nil, fmt.Errorf("failed to update license data from check response: %w", err)
	}
	if ld.IsFloatingorFloatingCloud() {
		ld.UpdateFloatingPeriod()
	}
	err = ls.DataStorage.SaveLicense(ld, config.HardwareId)
	if err != nil {
		return nil, fmt.Errorf("failed to store license: %w", err)
	}
	return ld, nil

}

// IsInGracePeriod is an internally used function that is called by the LicenseCheck function in case of an error,
// to check if the grace period has already started or should it start it.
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

// UpdateData updates the local license data based on the response from the license API activation or check endpoint,
// or the offline license activation file.
// resetConsumption must always be false, except in OfflineUpdate, which is a function used to update an offline license
// using its license refresh file.
// isEnabled, isExpired values are obtained from license check response, or set as default in activation function.
func (ls LicenseService) UpdateData(licenseResponse core_response.LicenseResponse, isEnabled, isExpired, resetConsumption bool) (*objects.LicenseData, error) {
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
	ld.MaxActivations = licenseResponse.MaxActivations
	ld.TransferCount = licenseResponse.TransferCount
	ld.TransferLimit = licenseResponse.MaxTransfers
	ld.IsBorrowed = licenseResponse.IsBorrowed
	ld.SubscriptionGracePeriod = licenseResponse.GracePeriod
	ld.IsOfflineActivated = licenseResponse.IsOfflineActivated
	ld.Metadata = licenseResponse.Metadata
	ld.FloatingInUseDevices = licenseResponse.FloatingInUseDevices

	ld.Customer = objects.Customer(licenseResponse.Customer)
	ld.User = objects.User(licenseResponse.User)

	if licenseResponse.IsAirGapped {
		ld.PolicyID = licenseResponse.Id
	}

	// after adding features, handle changes related to features

	if !ld.IsDirty {
		ld.TimesActivated = licenseResponse.TimesActivated

		ld.IsEnabled = isEnabled
		ld.IsExpired = isExpired

		if licenseResponse.LicenseType == objects.LicenseTypeConsumption {

			ld.LocalConsumptions = 0
			ld.TotalConsumptions = licenseResponse.TotalConsumptions
			ld.MaxConsumptions = licenseResponse.MaxConsumptions
			ld.MaxOverages = licenseResponse.MaxOverages
			ld.AllowOverages = licenseResponse.AllowOverages
			ld.AllowUnlimitedConsumptions = licenseResponse.AllowUnlimitedConsumptions
			ld.ResetConsumption = licenseResponse.ResetConsumption
			ld.ConsumptionPeriod = licenseResponse.ConsumptionPeriod
			ld.AllowNegativeConsumptions = licenseResponse.AllowNegativeConsumptions
		}
	}

	ld.UpdateLastCheckDate(time.Now().UTC())

	return ld, nil
}

// UpdateDataFromLicenseResponse is called when a license response is recieved from the license api.
// After updating the local license data, it sets the defualt values for flags, including isActive and isExpired.
// license api returning the license resposne without error, means the license is active and not expired.
// this is happening because the license response does not include all the license fields that the license check
// resposen does.
func (ls LicenseService) UpdateDataFromLicenseResponse(licenseResponse core_response.LicenseResponse) (*objects.LicenseData, error) {
	ld, err := ls.UpdateData(licenseResponse, true, false, false)
	if err != nil {
		return ld, fmt.Errorf("failed to update license data: %w", err)
	}
	ls.LicenseData = ld
	// Reaching this point means that the license was activated from the platform without error.
	// So, we can assume certian fields are at their default value.
	ld.SetDefaultValues()
	config := ls.LicenseClient.LicenseClientConfiguration
	ld.SetProductCodeHardwareId(config.ProductCode, config.HardwareId)

	return ld, nil
}

// UpdateDataFromCheckResponse updates the local license data with the license check reponse recieved from
// the license api endpoint. this response includes all the fields in the license data.
func (ls LicenseService) UpdateDataFromCheckResponse(checkResp core_response.CheckResponse) (*objects.LicenseData, error) {
	ld, err := ls.UpdateData(checkResp.LicenseResponse, checkResp.LicenseEnabled, checkResp.IsExpired, false)
	if err != nil {
		return ld, fmt.Errorf("failed to update license data: %w", err)
	}
	ls.LicenseData = ld
	// reaching this point means it is licensed
	ld.IsUnlicensedCopy = false
	return ld, nil
}

// SyncConsumption creates an AddConsumption request and sends it to the corresponding endpoint on the LicenseSpring API.
// It uses the value of license_data.LocalConsumption to update the consumption number on the server.
// If the requestOverage argument is true, the maxOverages value is also sent in the request, allowing the server to
// increase the number of overages. The response is then used to update the local license file with the new consumption data.
// Additionally, the local consumption value is set to zero.
func (ls *LicenseService) SyncConsumption(ctx context.Context, requestOverage bool, maxOverages int) (*objects.LicenseData, error) {

	if err := ls.validate(); err != nil {
		return nil, err
	}

	if ls.LicenseData.LocalConsumptions == 0 && !requestOverage {
		return ls.LicenseData, nil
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
		return nil, fmt.Errorf("failed to add consumption to license: %w", resp.Error)
	}

	cr := resp.Value
	ld.SetConsumption(cr.TotalConsumptions, cr.MaxConsumptions, cr.AllowOverages, cr.MaxOverages, cr.AllowUnlimitedConsumptions)
	err := ls.DataStorage.SaveLicense(ld, config.HardwareId)
	if err != nil {
		return nil, fmt.Errorf("failed to store license: %w", err)
	}

	return ld, nil

}

// UpdateConsumption function calls the UpdateConsumption function in LicenseData and then stores the result to the license file.
// Note that LicenseData.UpdateConsumption only update the local value of consumption in memory but LiceseServic.UpdateConsumption
// stores the result to the storage.
func (ls *LicenseService) UpdateConsumption(consumptions int) error {
	err := ls.LicenseData.UpdateConsumption(consumptions)
	if err != nil {
		return fmt.Errorf("failed to update local consumptions: %w", err)
	}
	err = ls.DataStorage.SaveLicense(ls.LicenseData, ls.LicenseClient.LicenseClientConfiguration.HardwareId)
	if err != nil {
		return fmt.Errorf("failed to store license: %w", err)
	}
	return nil
}

// ReleaseFloatingLicense creates a request to release a floating license and sends it to the LicenseSpring API's floating release endpoint.
// If the release is successful, it revokes the floating license locally and updates the license file with the new state.
// revoking means the locally stored value of FloatingInUseDevices field of the license data will be decremented. We
// have to do it manually because the floating release api endpoint doesn't return any objects in the response.
func (ls *LicenseService) ReleaseFloatingLicense(ctx context.Context) error {
	if err := ls.validate(); err != nil {
		return err
	}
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
	if err != nil {
		return fmt.Errorf("failed to release floating license: %w", err)
	}

	ld.RevokeFloatingLicense()
	err = ls.DataStorage.SaveLicense(ld, config.HardwareId)
	if err != nil {
		return fmt.Errorf("failed to store license: %w", err)
	}

	return err

}

// Borrow creates a borrow request using the borrowed_until argument and sends it to the LicenseSpring API.
// Based on the API response, it updates the local license file. Borrowing extends the floating period of a floating license,
// provided it is allowed and the borrowed_until value does not exceed the maximum allowable borrow period.
// If the borrowed_until argument is nil, the borrow time is set to the maximum allowed borrow duration.
func (ls *LicenseService) Borrow(ctx context.Context, borrowed_untill *time.Time) error {

	if err := ls.validate(); err != nil {
		return err
	}

	// todo: borrow time format must be fixed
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

	if borrowResp.Error != nil {
		return fmt.Errorf("failed to borrow license: %w", borrowResp.Error)
	}

	borrowed_time := borrowResp.Value.BorrowedUntil
	ld.UpdateFloatingPeriodBorrowed(borrowed_time)
	ld.SetBorrowed(true)

	err := ls.DataStorage.SaveLicense(ld, config.HardwareId)
	if err != nil {
		return fmt.Errorf("failed to store license: %w", err)
	}

	return nil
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
	// todo: incomplete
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

// GetOfflineActivateData uses the information in the license service's configuration object to create the
// offline license activation request. this request includes various data points including offline signature,
// license credentails, request id, etc. In OAuth case, we add cliend id and secret and in other cases the
// API key. The request will be encoded to a base64 string and returned as the Data field in the return object.
// This function also creates the offline activation guard object, embeds it in the return value. finally, it returns
// a OfflineActivationData object including the afformentioned fields. This data will be used in CreateOfflineActivationFile
// to store the offline activation request to a file.
func (ls *LicenseService) GetOfflineActivateData() (objects.OfflineActivationData, error) {

	if err := ls.validate(); err != nil {
		return objects.OfflineActivationData{}, err
	}

	conf := ls.LicenseClient.LicenseClientConfiguration
	hardwareId := conf.HardwareId
	currentDate := time.Now().UTC()
	authData := ls.LicenseData.AuthenticationData

	productCode := conf.ProductCode

	activationReq := core_request.ActivationRequest{
		LicenseRequest: core_request.LicenseRequest{
			HardwareId: hardwareId,
			Product:    productCode,
			Auth:       authData,
		},
	}

	currentDateStr := currentDate.Format(time.RFC1123)

	generatedRequest := license_client.OfflineRequest{
		Date:              currentDateStr,
		Request:           "activation",
		Signature:         ls.LicenseClient.OfflineLicenseSignature(currentDateStr, authData),
		RequestId:         uuid.New().String(),
		ActivationRequest: activationReq,
	}

	if conf.IsOauth {
		if conf.OauthClientID == "" {
			return objects.OfflineActivationData{}, fmt.Errorf("in OAuth mode, client ID cannot be empty. Please reconfigure")
		}
		generatedRequest.ClientId = conf.OauthClientID
	} else {
		if conf.ApiKey == "" {
			return objects.OfflineActivationData{}, fmt.Errorf("API Key cannot be empty. Please reconfigure")
		}
		generatedRequest.ApiKey = conf.ApiKey
	}

	dataJSON, err := json.Marshal(generatedRequest)
	if err != nil {
		return objects.OfflineActivationData{}, fmt.Errorf("failed to marshal offline licnse request: %w", err)
	}

	dataStr := base64.StdEncoding.EncodeToString(dataJSON)

	var ret objects.OfflineActivationData
	ret.Data = dataStr
	ret.IsActivation = true
	ret.OfflineActivationGuard = ls.CreateActivationGuard(generatedRequest.RequestId)
	return ret, nil

}

// CreateActivationGuard is called by GetOfflineActivateData function to create and return the activation guard file data.
// CreateActivationGuard recieves the offline request id, and embeds it along with hardware id and the current time of creation
// into the OfflineActivationGuard and returns it.
func (ls *LicenseService) CreateActivationGuard(id string) objects.OfflineActivationGuard {
	hardwareId := ls.LicenseClient.LicenseClientConfiguration.HardwareId
	return objects.OfflineActivationGuard{
		Id:          id,
		DeviceId:    hardwareId,
		DateCreated: time.Now().UTC(),
	}
}

// CreateOfflineActivationFile recieves a custom file path and stores the license activation file to this path.
// If the path is empty, the offline license activation request will be stored at Desktop.
// This function also stores the encrypted guard file to the default location.
// this function calls GetOfflineActivateData to get the needed data and then calls DataStorage.SaveOfflineRequest to
// store the license activation request and the guard file.
func (ls *LicenseService) CreateOfflineActivationFile(customFilePath string) (string, error) {

	if err := ls.validate(); err != nil {
		return "", err
	}

	offlineActivationData, err := ls.GetOfflineActivateData()
	if err != nil {
		return "", fmt.Errorf("failed to get offline activation data: %w", err)
	}
	ds := ls.DataStorage
	conf := ls.LicenseClient.LicenseClientConfiguration
	path, err := ds.SaveOfflineRequest(offlineActivationData, customFilePath, offlineActivationData.IsActivation, conf.SharedKey)
	if err != nil {
		return "", fmt.Errorf("failed to save offline request: %w", err)
	}

	fmt.Printf("created offline activation request file, id %s at address %s\n", offlineActivationData.OfflineActivationGuard.Id, path)

	return path, err
}

// ActivateLicenseOffline recieves the path to the license activation file provided by the offline portal.
// This functions reads the guard file to secure the activation of the correct license, and then removes
// the guard file and the license activation file, and updates the local license file.
func (ls *LicenseService) ActivateLicenseOffline(offlineLicenseFilePath string) error {

	if err := ls.validate(); err != nil {
		return err
	}

	conf := ls.LicenseClient.LicenseClientConfiguration
	activationData, err := ls.DataStorage.LoadOfflineResponse(offlineLicenseFilePath, conf.EnableGuardFile, conf.SharedKey)
	if err != nil {
		return fmt.Errorf("failed to load the offline licese response: %w", err)
	}

	dataJSON, err := base64.StdEncoding.DecodeString(activationData.Data)
	if err != nil {
		return fmt.Errorf("failed to decode the offline licese response: %w", err)
	}

	var license_response core_response.OfflineLicenseResponse
	err = json.Unmarshal(dataJSON, &license_response)
	if err != nil {
		return fmt.Errorf("failed to unmarshal offline license response: %w", err)
	}

	if activationData.UseGuard {
		err := ls.CheckActivationGuard(activationData.OfflineActivationGuard, license_response.RequestId)
		if err != nil {
			return fmt.Errorf("failed to check the activation guard file: %w", err)
		}
	}

	licenseData, err := ls.CreateLicenseFromFile(license_response, dataJSON)
	if err != nil {
		return fmt.Errorf("failed to create a license from file: %w", err)
	}
	ls.LicenseData = licenseData
	ld := ls.LicenseData

	config := ls.LicenseClient.LicenseClientConfiguration

	err = ls.DataStorage.SaveLicense(ld, config.HardwareId)
	if err != nil {
		return fmt.Errorf("failed to store license: %w", err)
	}
	err = ls.DataStorage.RemoveOfflineActivationData(offlineLicenseFilePath)
	if err != nil {
		return fmt.Errorf("failed to remove the offline activation data from storage: %w", err)
	}
	return nil

}

// CreateLicenseFromFile is called by ActivateLicenseOffline to use the data inside the offlice activation file to
// create the local license data and return it. After checking that the offline license data matches with the current
// license serivce configuations, it verifies the sginature v2 and the offline signature and calls CreateLicense to
// convert the offline license response to local license data.
func (ls *LicenseService) CreateLicenseFromFile(offline_license_response core_response.OfflineLicenseResponse, dataJSON []byte) (*objects.LicenseData, error) {
	if err := ls.validate(); err != nil {
		return nil, err
	}

	if offline_license_response.LicenseSignature == "" || offline_license_response.LicenseSignatureV2 == "" || offline_license_response.OfflineSignature == "" {
		return nil, fmt.Errorf("license signature not found")
	}

	if offline_license_response.HardwareID != ls.LicenseClient.LicenseClientConfiguration.HardwareId {
		return nil, fmt.Errorf("the license does not belong to this device")
	}

	if offline_license_response.ProductDetails.ShortCode != ls.LicenseClient.LicenseClientConfiguration.ProductCode {
		return nil, fmt.Errorf("the license does not belong to this product")
	}

	// jsonObj, err := json.Marshal(offline_license_response)
	// if err != nil {
	// 	return nil, fmt.Errorf("failed to marshal offline license response: %w", err)
	// }

	// Check license signature v2
	err := auth.VerifySignatureV2Offline(offline_license_response.LicenseSignatureV2, dataJSON)
	if err != nil {
		return nil, fmt.Errorf("license signature is not valid: %v", err)
	}

	dateValue, err := ExtractDate(dataJSON)
	if err != nil {
		return nil, fmt.Errorf("failed to extract date from json response: %w", err)
	}

	generatedSignature := ls.LicenseClient.LicenseClientConfiguration.OfflineLicenseSignature(dateValue, ls.LicenseData.AuthenticationData)

	if offline_license_response.OfflineSignature != generatedSignature {
		return nil, fmt.Errorf("the license does not belong to this product")
	}
	// Create local license with checking signature v1
	// We need to do signature v1 verification because we do not include device_id in offline activation file yet
	ld, err := ls.CreateLicense(offline_license_response.LicenseResponse, ls.LicenseData.AuthenticationData, true)
	if err != nil {
		return nil, fmt.Errorf("failed to crete license from offline license response: %w", err)
	}
	return ld, nil
}

func ExtractDate(jsonBytes []byte) (string, error) {
	var result struct {
		Date string `json:"date"`
	}
	err := json.Unmarshal(jsonBytes, &result)
	if err != nil {
		return "", fmt.Errorf("failed to parse JSON: %w", err)
	}

	return result.Date, nil
}

// CreateLicense is called by ActivateLicense (online) and CreateLicenseFromFile (offline) activation functions to
// create a LicenseData object using the license reponse provided by these functions.
func (ls *LicenseService) CreateLicense(license_response core_response.LicenseResponse, authData auth.Auth, verify bool) (*objects.LicenseData, error) {

	// skip signature v1 verification for now

	ls.OfflineActivationGuard.Reset()
	ld, err := ls.UpdateDataFromLicenseResponse(license_response)
	return ld, err
}

// CheckActivationGuard gets the OfflineActivationGuard object as an input and verifies its compatibility with
// the LiceseService configurations, matching request ids and a valid time of creation.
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

// GetOfflineDeactivateData generates the offline deactivation request that will be uploaded to the offline portal.
// todo: after adding feature and variable managers, ome back here and handle these values as well
func (ls *LicenseService) GetOfflineDeactivateData(localConsumptions int, features, customVariables interface{}) (objects.OfflineActivationData, error) {

	if err := ls.validate(); err != nil {
		return objects.OfflineActivationData{}, err
	}

	conf := ls.LicenseClient.LicenseClientConfiguration
	hardwareId := conf.HardwareId
	currentDate := time.Now().UTC()
	authData := ls.LicenseData.AuthenticationData

	productCode := conf.ProductCode

	activationReq := core_request.ActivationRequest{
		LicenseRequest: core_request.LicenseRequest{
			HardwareId: hardwareId,
			Product:    productCode,
			Auth:       authData,
		},
	}

	currentDateStr := currentDate.Format(time.RFC1123)

	generatedRequest := license_client.OfflineRequest{
		Date:              currentDateStr,
		Request:           "deactivation",
		Signature:         ls.LicenseClient.OfflineLicenseSignature(currentDateStr, authData),
		RequestId:         uuid.New().String(),
		ActivationRequest: activationReq,
		LocalConsumptions: localConsumptions,
		Features:          features,
		Variables:         customVariables,
	}

	if conf.IsOauth {
		if conf.OauthClientID == "" {
			return objects.OfflineActivationData{}, fmt.Errorf("in OAuth mode, client ID cannot be empty. Please reconfigure")
		}
		generatedRequest.ClientId = conf.OauthClientID
	} else {
		if conf.ApiKey == "" {
			return objects.OfflineActivationData{}, fmt.Errorf("API Key cannot be empty. Please reconfigure")
		}
		generatedRequest.ApiKey = conf.ApiKey
	}

	dataJSON, err := json.Marshal(generatedRequest)
	if err != nil {
		return objects.OfflineActivationData{}, fmt.Errorf("failed to marshal the offline activation request: %w", err)
	}

	dataStr := base64.StdEncoding.EncodeToString(dataJSON)

	var ret objects.OfflineActivationData
	ret.Data = dataStr
	ret.IsActivation = false
	return ret, nil
}

// DeactivateOffline generates the deactivation request file and stores it in custom or default
// path. This function also decrements TimeActivated and markes the license as inactive.
// Call DataStorage.ClrearLocalStorage to clear the storage after generating this file
func (ls *LicenseService) DeactivateOffline(customFilePath string) (string, error) {
	if err := ls.validate(); err != nil {
		return "", err
	}

	ld := ls.LicenseData
	if ls.LicenseData.IsActive {
		ld.IsActive = false
		ld.DecrementTimesActivated()
		config := ls.LicenseClient.LicenseClientConfiguration
		err := ls.DataStorage.SaveLicense(ld, config.HardwareId)
		if err != nil {
			return "", fmt.Errorf("failed to store license: %w", err)
		}
	}
	//todo: input proper features and variable data once they are added to the code base
	offlineDectivationData, err := ls.GetOfflineDeactivateData(ld.LocalConsumptions, nil, nil)
	if err != nil {
		return "", fmt.Errorf("failed to get offline deactivation data: %w", err)
	}
	conf := ls.LicenseClient.LicenseClientConfiguration
	ds := ls.DataStorage

	path, err := ds.SaveOfflineRequest(offlineDectivationData, customFilePath, offlineDectivationData.IsActivation, conf.SharedKey)
	if err != nil {
		return "", fmt.Errorf("failed to save the offline request: %w", err)
	}
	fmt.Printf("created offline deactivation request file at address %s\n", path)

	return path, err
}

func (ls *LicenseService) OfflineUpdate(path string, resetConsumption bool) error {
	// todo: to be implemented
	// should get the path to the offline license refresh file and update the local license file.
	// similar to CreateLicenseFromFile'

	if err := ls.validate(); err != nil {
		return err
	}

	dataStr, err := ls.DataStorage.LoadOfflineLicense(path)
	if err != nil {
		return fmt.Errorf("failed to load offline license: %w", err)
	}

	dataJSON, err := base64.StdEncoding.DecodeString(dataStr)
	if err != nil {
		return fmt.Errorf("failed to decode the offline licese response: %w", err)
	}

	var check_response core_response.CheckResponse
	err = json.Unmarshal(dataJSON, &check_response)
	if err != nil {
		return fmt.Errorf("failed to unmarshal offline license response: %w", err)
	}

	conf := ls.LicenseClient.LicenseClientConfiguration

	if check_response.LicenseSignature == "" || check_response.LicenseSignatureV2 == "" || check_response.OfflineSignature == "" {
		return fmt.Errorf("license signature not found")
	}

	if check_response.HardwareID != conf.HardwareId {
		return fmt.Errorf("the license does not belong to this device")
	}

	if check_response.ProductDetails.ShortCode != conf.ProductCode {
		return fmt.Errorf("the license does not belong to this product")
	}

	// Check license signature v2
	err = auth.VerifySignatureV2OfflineRefresh(check_response.LicenseSignatureV2, dataJSON)
	if err != nil {
		return fmt.Errorf("license signature is not valid: %v", err)
	}

	dateValue, err := ExtractDate(dataJSON)
	if err != nil {
		return fmt.Errorf("failed to extract date from json response: %w", err)
	}

	generatedSignature := conf.OfflineLicenseSignature(dateValue, ls.LicenseData.AuthenticationData)

	if check_response.OfflineSignature != generatedSignature {
		return fmt.Errorf("the license does not belong to this product")
	}

	ld := ls.LicenseData

	if !resetConsumption && ld.LicenseType == check_response.LicenseType.Consumption() {
		local_consumption := ld.LocalConsumptions
		ls.UpdateData(check_response.LicenseResponse, check_response.LicenseEnabled, check_response.IsExpired, resetConsumption)
		ld.UpdateConsumption(local_consumption)
		ls.UpdateData(check_response.LicenseResponse, check_response.LicenseEnabled, check_response.IsExpired, resetConsumption)
	} else {
		ls.UpdateData(check_response.LicenseResponse, check_response.LicenseEnabled, check_response.IsExpired, resetConsumption)
	}
	err = ls.DataStorage.SaveLicense(ld, conf.HardwareId)
	if err != nil {
		return fmt.Errorf("failed to store license: %w", err)
	}
	return nil

}
