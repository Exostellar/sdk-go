package license_manager

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"gitlab.com/l3178/sdk-go/core/auth"
	core_client "gitlab.com/l3178/sdk-go/core/client"
	core_request "gitlab.com/l3178/sdk-go/core/models/request"
	core_response "gitlab.com/l3178/sdk-go/core/models/response"
	"gitlab.com/l3178/sdk-go/core/models/types"
	"gitlab.com/l3178/sdk-go/crypto_provider"
	"gitlab.com/l3178/sdk-go/data_handler"
	"gitlab.com/l3178/sdk-go/data_location"
	"gitlab.com/l3178/sdk-go/license_client"
)

// LicenseManager provides various methods to manage licenses and interact with LicenseSpring.
type LicenseManager struct {
	LicenseClient license_client.LicenseClient
	LicenseData   *types.LicenseData
	DataHandler   data_handler.DataHandler
	types.OfflineActivationGuard
}

// NewLicenseManager initializes a LicenseManager instance with the provided API key, shared key,
// and product code. It also sets up authentication data and allows additional optional configuration.
//
// Parameters:
// - apiKey: The API key for authentication.
// - sharedKey: The shared key for secure communication.
// - productCode: The product code associated with the license.
// - authData: Authentication data for the license.
// - opts: Optional configuration options to customize the license service.
//
// Returns:
// - A pointer to the initialized LicenseManager instance.
//
// Notes:
// - The function automatically applies the default CryptoProvider and DataLocation.
// - If using OAuth, use NewLicenseManagerOAuth instead.
func NewLicenseManager(apiKey, sharedKey, productCode string, authData auth.Auth, opts ...ConfigurationOption) (*LicenseManager, error) {
	ls := LicenseManager{}
	license_data := &types.LicenseData{
		AuthenticationData: authData,
	}
	ls.LicenseData = license_data
	config, err := license_client.NewLicenseClientConfiguration(apiKey, sharedKey, productCode)
	if err != nil {
		return nil, fmt.Errorf("failed to initiate license client config: %w", err)
	}

	// Apply provided configuration options
	for _, option := range opts {
		option(&config)
	}
	ls.LicenseClient = license_client.NewLicenseClient(config)
	ls.DataHandler = data_handler.DataHandler{
		CryptoProvider: ls.LicenseClient.CryptoProvider,
		DataLocation:   ls.LicenseClient.DataLocation,
	}

	return &ls, nil
}

// NewLicenseManagerOAuth initializes a LicenseManager instance using OAuth authentication.
// This should be used when API key authentication is not required.
//
// Parameters:
// - clientId: The OAuth client ID.
// - clientSecret: The OAuth client secret.
// - cryptoKey: The encryption key used for the CryptoProvider.
// - productCode: The product code associated with the license.
// - authData: Authentication data for the license.
// - opts: Optional configuration options.
//
// Returns:
// - A pointer to the initialized LicenseManager instance.
func NewLicenseManagerOAuth(clientId, clientSecret, cryptoKey, productCode string, authData auth.Auth, opts ...ConfigurationOption) (*LicenseManager, error) {
	ls := LicenseManager{}
	license_data := &types.LicenseData{
		AuthenticationData: authData,
	}
	ls.LicenseData = license_data
	config, err := license_client.NewLicenseClientConfigurationOAuth(clientId, clientSecret, cryptoKey, productCode)
	if err != nil {
		return nil, fmt.Errorf("failed to initiate license client config: %w", err)
	}
	// Apply provided configuration options
	for _, option := range opts {
		option(&config)
	}
	ls.LicenseClient = license_client.NewLicenseClient(config)
	ls.DataHandler = data_handler.DataHandler{
		CryptoProvider: ls.LicenseClient.CryptoProvider,
		DataLocation:   ls.LicenseClient.DataLocation,
	}

	return &ls, nil
}

// UpdateConfiguration updates the LicenseManager instance with new configuration options.
// This function applies the provided options and validates the updated configuration.
//
// Parameters:
// - opts: Configuration options to update the LicenseManager instance.
//
// Returns:
// - An error if the validation fails; otherwise, nil.
func (ls *LicenseManager) UpdateConfiguration(opts ...ConfigurationOption) error {
	err := ls.validate()
	config := ls.LicenseClient.LicenseClientConfiguration
	if err != nil {
		return err
	}
	for _, option := range opts {
		option(&config)
	}
	ls.LicenseClient = license_client.NewLicenseClient(config)

	return nil
}

// ConfigurationOption represents a functional option for configuring the LicenseManager.
type ConfigurationOption func(*license_client.LicenseClientConfiguration)

// WithGracePeriod sets the grace period for license expiration.
func WithAirGapPublicKey(airgappublickey string) ConfigurationOption {
	return func(l *license_client.LicenseClientConfiguration) {
		l.AirGapPublicKey = airgappublickey
	}
}

// WithGracePeriod sets the grace period for license expiration.
func WithGracePeriod(gracePeriod int) ConfigurationOption {
	return func(l *license_client.LicenseClientConfiguration) {
		l.GracePeriod = gracePeriod
	}
}

// WithCryptoProvider sets a custom CryptoProvider for encryption and decryption.
func WithCryptoProvider(cryptoProvider crypto_provider.CryptoProvider) ConfigurationOption {
	return func(l *license_client.LicenseClientConfiguration) {
		l.CryptoProvider = cryptoProvider
	}
}

// WithDataLocation sets a custom DataLocation module for storing license files.
func WithDataLocation(dl data_location.DataLocation) ConfigurationOption {
	return func(l *license_client.LicenseClientConfiguration) {
		l.DataLocation = dl
	}
}

// WithSyncPeriod configures the synchronization period for license validation.
func WithSyncPeriod(syncPeriod int) ConfigurationOption {
	return func(l *license_client.LicenseClientConfiguration) {
		l.SyncPeriod = syncPeriod
	}
}

// WithVerbose enables or disables verbose logging for debugging purposes.
func WithVerbose(verbose bool) ConfigurationOption {
	return func(l *license_client.LicenseClientConfiguration) {
		l.Verbose = verbose
	}
}

// WithVerifySignature enables or disables signature verification for licenses.
func WithVerifySignature(verifySig bool) ConfigurationOption {
	return func(l *license_client.LicenseClientConfiguration) {
		l.VerifySignature = verifySig
	}
}

// WithEnableGuardFile enables or disables the use of a guard file for additional security.
func WithEnableGuardFile(enableGuardFile bool) ConfigurationOption {
	return func(l *license_client.LicenseClientConfiguration) {
		l.EnableGuardFile = enableGuardFile
	}
}

// WithAPIKey sets the API key for license authentication.
func WithAPIKey(apiKey string) ConfigurationOption {
	return func(l *license_client.LicenseClientConfiguration) {
		l.ApiKey = apiKey
	}
}

// WithSharedKey sets the shared key for secure license validation.
func WithSharedKey(sharedKey string) ConfigurationOption {
	return func(l *license_client.LicenseClientConfiguration) {
		l.SharedKey = sharedKey
	}
}

// WithProductCode sets the product code for license validation.
func WithProductCode(productCode string) ConfigurationOption {
	return func(l *license_client.LicenseClientConfiguration) {
		l.ProductCode = productCode
	}
}

// WithClientID sets the OAuth client ID for authentication.
func WithClientID(clientId string) ConfigurationOption {
	return func(l *license_client.LicenseClientConfiguration) {
		l.OauthClientID = clientId
	}
}

// WithClientSecret sets the OAuth client secret for authentication.
func WithClientSecret(clientSecret string) ConfigurationOption {
	return func(l *license_client.LicenseClientConfiguration) {
		l.OauthClientSecret = clientSecret
	}
}

// WithHardwareId sets the hardware id of the client config
func WithHardwareId(hardwareId string) ConfigurationOption {
	return func(l *license_client.LicenseClientConfiguration) {
		l.HardwareId = hardwareId
	}
}

// validate ensures that all required fields in `LicenseManager` are properly initialized.
//
// This function checks whether:
// 1. `LicenseClient` is initialized.
// 2. `DataHandler` is initialized.
// 3. `LicenseData` is set.
//
// If any of these fields are uninitialized, it returns an error instructing the user to configure `LicenseManager`.
//
// Returns:
// - error: An error if `LicenseClient`, `DataHandler`, or `LicenseData` is missing; otherwise, nil.
func (ls *LicenseManager) validate() error {
	if (ls.LicenseClient == license_client.LicenseClient{}) {
		return errors.New("LicenseManager.LicenseClient is empty. Please call the Configure function before using it")
	}
	if (ls.DataHandler == data_handler.DataHandler{}) {
		return errors.New("LicenseManager.DataHandler is empty. Please call the Configure function before using it")
	}
	if ls.LicenseData == nil {
		return errors.New("LicenseManager.LicenseData is empty. Please call the Configure function before using it")
	}
	return nil
}

// ActivateLicense activates a license using the credentials stored in the LicenseManager configuration.
// These credentials must be set up before calling this function.
//
// This function:
// 1. Validates the LicenseManager configuration.
// 2. Creates a license activation request using the stored credentials.
// 3. Sends the request to the LicenseSpring server and retrieves the license data.
// 4. Updates the local license data and sets default values.
// 5. Saves the updated license information to the local license file.
//
// Parameters:
// - ctx: Context for managing request lifecycle.
//
// Returns:
// - *types.LicenseData: The activated license data if successful.
// - error: An error if activation fails.
func (ls *LicenseManager) ActivateLicense(ctx context.Context) (*types.LicenseData, error) {
	if err := ls.validate(); err != nil {
		return nil, err
	}

	config := ls.LicenseClient.LicenseClientConfiguration
	authData := ls.LicenseData.AuthenticationData

	// Create a request using the configuration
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

	// Create and initialize the license data module
	ld, err := ls.CreateLicense(lr, authData, true)
	if err != nil {
		return nil, fmt.Errorf("failed to create a license data module: %w", err)
	}

	// Save the license data to storage
	err = ls.DataHandler.SaveLicense(ld, config.HardwareId)
	if err != nil {
		return nil, fmt.Errorf("failed to store license: %w", err)
	}

	return ld, nil
}

// DeactivateLicense sends a request to the LicenseSpring API to deactivate the license.
// If the deactivation is successful, it updates the license data, decrements the activation count,
// and saves the changes to the local license file.
//
// If `removeLocalData` is set to true, the function also removes the license data from local storage.
//
// Parameters:
// - ctx: Context for managing request lifecycle.
// - removeLocalData: If true, removes the license data from local storage.
//
// Returns:
// - error: An error if the deactivation or local data removal fails.
func (ls *LicenseManager) DeactivateLicense(ctx context.Context, removeLocalData bool) error {
	if err := ls.validate(); err != nil {
		return err
	}

	config := ls.LicenseClient.LicenseClientConfiguration
	ld := ls.LicenseData
	authData := ld.AuthenticationData

	// Create a request using the configuration
	request := core_request.LicenseRequest{
		HardwareId: config.HardwareId,
		Product:    config.ProductCode,
		Auth:       authData,
	}

	err := ls.LicenseClient.DeactivateLicense(ctx, request)
	if err != nil {
		return fmt.Errorf("failed to deactivate license: %w", err)
	}

	// Update local license data
	ld.UpdateActiveFlag(false)
	ld.DecrementTimesActivated()
	err = ls.DataHandler.SaveLicense(ld, config.HardwareId)
	if err != nil {
		return fmt.Errorf("failed to store license: %w", err)
	}

	// Remove local license data if requested
	if removeLocalData {
		err = ls.DataHandler.ClearLocalStorage(config.ProductCode)
		if err != nil {
			return fmt.Errorf("failed to clear local storage: %w", err)
		}
	}

	return nil
}

// CheckLicense verifies the validity of the license by communicating with the LicenseSpring API.
// It first synchronizes usage consumption with the server, then sends a license validation request.
//
// Based on the response, this function:
// 1. Resets the grace period (if applicable).
// 2. Updates the license status.
// 3. Updates the floating license status.
// 4. Saves the updated license data to local storage.
//
// Parameters:
// - ctx: Context for managing request lifecycle.
//
// Returns:
// - *types.LicenseData: Updated license data if successful.
// - error: An error if the check fails.
func (ls *LicenseManager) CheckLicense(ctx context.Context) (*types.LicenseData, error) {
	if err := ls.validate(); err != nil {
		return nil, err
	}

	config := ls.LicenseClient.LicenseClientConfiguration
	ld := ls.LicenseData
	authData := ld.AuthenticationData

	// Synchronize usage consumption before checking license
	ld, err := ls.SyncConsumption(ctx, false, 0)
	if err != nil {
		return nil, fmt.Errorf("failed to sync consumption: %w", err)
	}

	err = ls.SyncFeatureConsumption(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to sync feature consumption: %w", err)
	}

	// Create a license check request
	request := core_request.ActivationRequest{
		LicenseRequest: core_request.LicenseRequest{
			HardwareId: config.HardwareId,
			Product:    config.ProductCode,
			Auth:       authData,
		},
	}

	resp := ls.LicenseClient.CheckLicense(ctx, request)
	if resp.Error != nil {
		// Handle floating license grace period checks
		if !ls.LicenseData.IsFloating ||
			(ls.LicenseData.IsFloatingCloud && ld.HoursRemaining(ld.FloatingPeriod) > 0) && ls.IsInGracePeriod(resp.Error) {
		} else {
			ld.UpdateStatusFromError(resp.Error)
		}
		err = ls.DataHandler.SaveLicense(ld, config.HardwareId)
		if err != nil {
			return nil, fmt.Errorf("failed to store license: %w", err)
		}
		return nil, fmt.Errorf("failed to check license: %w", resp.Error)
	}

	// Reset grace period and update license data
	ld.ResetGracePeriodStartDate()
	lr := resp.Value

	ld, err = ls.UpdateDataFromCheckResponse(lr)
	if err != nil {
		return nil, fmt.Errorf("failed to update license data from check response: %w", err)
	}

	// after using the resposen to update the local license data, we can also check for the validity period to
	// see if the license is expired.
	ls.CheckLicenseStatus()

	// Update floating license details if applicable
	if ld.IsFloatingorFloatingCloud() {
		ld.UpdateFloatingPeriod()
	}

	// Save the updated license data
	err = ls.DataHandler.SaveLicense(ld, config.HardwareId)
	if err != nil {
		return nil, fmt.Errorf("failed to store license: %w", err)
	}

	return ld, nil
}

// IsInGracePeriod checks whether the license is still within its grace period in case of a network error.
//
// This function is used internally by `CheckLicense` to determine if the grace period should start
// or if it has already started. If a valid grace period exists and the error is due to internet issues,
// the function updates the grace period start date and verifies if the grace period is still valid.
//
// Parameters:
// - err: The error encountered while checking the license.
//
// Returns:
// - bool: True if the license is still within the grace period, false otherwise.
func (ls *LicenseManager) IsInGracePeriod(err error) bool {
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

// UpdateData updates the local license data based on the response received from the license API activation,
// license check endpoint, or offline activation file.
//
// This function:
// 1. Updates the license data fields based on the provided `LicenseResponse`.
// 2. Sets `isEnabled` and `isExpired` based on the license check response or defaults in activation.
// 3. Resets consumption-related fields if applicable (only for consumption-based licenses).
// 4. Updates the last check date.
//
// The `resetConsumption` parameter should **always** be false, except when called from `OfflineUpdate`
// (which is used to update an offline license with its license refresh file).
//
// Parameters:
// - licenseResponse: The license response data retrieved from the API.
// - isEnabled: Indicates if the license is enabled.
// - isExpired: Indicates if the license is expired.
// - resetConsumption: If true, resets the local consumption count (only used in OfflineUpdate).
//
// Returns:
// - *types.LicenseData: The updated license data.
// - error: An error if the update fails.
func (ls LicenseManager) UpdateData(licenseResponse core_response.LicenseResponse, isEnabled, isExpired, resetConsumption bool) (*types.LicenseData, error) {
	ld := ls.LicenseData
	ld.ID = licenseResponse.Id
	ld.IsActive = licenseResponse.Active
	ld.IsEnabled = licenseResponse.LicenseEnabled
	ld.LicenseType = licenseResponse.LicenseType

	// Update basic license fields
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

	// Assign customer and user details
	ld.Customer = types.Customer(licenseResponse.Customer)
	ld.User = types.User(licenseResponse.User)

	// Special case for air-gapped licenses
	if licenseResponse.IsAirGapped {
		ld.PolicyID = licenseResponse.Id
	}

	if resetConsumption {
		ld.FeatureManager.LicenseFeatures = licenseResponse.ProductFeatures
	} else {
		new_features := licenseResponse.ProductFeatures
		if len(new_features) > 0 {
			for _, new_feature := range new_features {
				old_feature, err := ld.FeatureManager.GetFeature(new_feature.Code)
				if err != nil {
					continue
				}
				new_feature.LocalConsumptions = old_feature.LocalConsumptions
			}
		}
		ld.FeatureManager.LicenseFeatures = new_features
	}

	// Handle consumption-based licenses
	if !ld.IsDirty {
		ld.TimesActivated = licenseResponse.TimesActivated
		ld.IsEnabled = isEnabled
		ld.IsExpired = isExpired

		if licenseResponse.LicenseType == types.LicenseTypeConsumption {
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

	// Update last check date
	ld.UpdateLastCheckDate(time.Now().UTC())

	return ld, nil
}

// UpdateDataFromLicenseResponse updates local license data using the response from the activation API.
//
// This function assumes that a valid license response indicates that the license is active and not expired.
// Since activation responses do not contain all the license fields that the license check response does,
// this function sets some fields to default values.
//
// Parameters:
// - licenseResponse: The license response data from activation.
//
// Returns:
// - *types.LicenseData: The updated license data.
// - error: An error if the update fails.
func (ls LicenseManager) UpdateDataFromLicenseResponse(licenseResponse core_response.LicenseResponse) (*types.LicenseData, error) {
	ld, err := ls.UpdateData(licenseResponse, true, false, false)
	if err != nil {
		return ld, fmt.Errorf("failed to update license data: %w", err)
	}
	ls.LicenseData = ld

	// If we reached this point, the license was successfully activated
	ld.SetDefaultValues()
	config := ls.LicenseClient.LicenseClientConfiguration
	ld.SetProductCodeHardwareId(config.ProductCode, config.HardwareId)

	return ld, nil
}

// UpdateDataFromCheckResponse updates local license data using the response from the license check API.
//
// The check response contains all license fields, unlike the activation response, so this function updates
// all relevant fields and ensures the license is properly validated.
//
// Parameters:
// - checkResp: The license check response received from the API.
//
// Returns:
// - *types.LicenseData: The updated license data.
// - error: An error if the update fails.
func (ls LicenseManager) UpdateDataFromCheckResponse(checkResp core_response.CheckResponse) (*types.LicenseData, error) {
	ld, err := ls.UpdateData(checkResp.LicenseResponse, checkResp.LicenseEnabled, checkResp.IsExpired, false)
	if err != nil {
		return ld, fmt.Errorf("failed to update license data: %w", err)
	}
	ls.LicenseData = ld

	// If we reached this point, the license is validated
	ld.IsUnlicensedCopy = false
	return ld, nil
}

// SyncConsumption updates the license's consumption data by sending an AddConsumption request to the LicenseSpring API.
//
// This function:
// 1. Validates the LicenseManager configuration.
// 2. Sends the value of `LocalConsumptions` to the API to update the server-side consumption count.
// 3. If `requestOverage` is true, includes `maxOverages` in the request to allow overages.
// 4. Updates the local license file with the new consumption data from the response.
// 5. Resets the local consumption count to zero after a successful sync.
//
// If `LocalConsumptions` is zero and `requestOverage` is false, the function returns the current license data without making a request.
//
// Parameters:
// - ctx: Context for managing request lifecycle.
// - requestOverage: If true, allows the server to increase the overages count.
// - maxOverages: The maximum overages allowed in the request.
//
// Returns:
// - *types.LicenseData: Updated license data if the request is successful.
// - error: An error if the request or local data update fails.
func (ls *LicenseManager) SyncConsumption(ctx context.Context, requestOverage bool, maxOverages int) (*types.LicenseData, error) {
	if err := ls.validate(); err != nil {
		return nil, err
	}

	// Skip syncing if there's no local consumption and no overage request
	if ls.LicenseData.LocalConsumptions == 0 && !requestOverage {
		return ls.LicenseData, nil
	}

	config := ls.LicenseClient.LicenseClientConfiguration
	ld := ls.LicenseData
	authData := ld.AuthenticationData

	// Create a request with consumption data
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

	// Send consumption request to the API
	resp := ls.LicenseClient.AddConsumption(ctx, request)
	if resp.Error != nil {
		return nil, fmt.Errorf("failed to add consumption to license: %w", resp.Error)
	}

	// Update license data with response values
	cr := resp.Value
	ld.SetConsumption(cr.TotalConsumptions, cr.MaxConsumptions, cr.AllowOverages, cr.MaxOverages, cr.AllowUnlimitedConsumptions)

	// Save updated license data
	err := ls.DataHandler.SaveLicense(ld, config.HardwareId)
	if err != nil {
		return nil, fmt.Errorf("failed to store license: %w", err)
	}

	return ld, nil
}

// UpdateConsumption updates the local consumption value and saves the updated license data to storage.
//
// This function first calls `LicenseData.UpdateConsumption`, which updates the consumption count in memory.
// Then, it persists the updated data to the license file.
//
// Parameters:
// - consumptions: The number of consumptions to update.
//
// Returns:
// - error: An error if updating the local value or saving to storage fails.
func (ls *LicenseManager) UpdateConsumption(consumptions int) error {
	err := ls.LicenseData.UpdateConsumption(consumptions)
	if err != nil {
		return fmt.Errorf("failed to update local consumptions: %w", err)
	}

	err = ls.DataHandler.SaveLicense(ls.LicenseData, ls.LicenseClient.LicenseClientConfiguration.HardwareId)
	if err != nil {
		return fmt.Errorf("failed to store license: %w", err)
	}

	return nil
}

// ReleaseFloatingLicense releases a floating license by sending a request to the LicenseSpring API's floating release endpoint.
//
// If the release is successful, the function manually revokes the floating license locally by decrementing
// the `FloatingInUseDevices` field in the license data, since the floating release API does not return updated license data.
//
// Parameters:
// - ctx: Context for managing the request lifecycle.
//
// Returns:
// - error: An error if the release request or local license update fails.
func (ls *LicenseManager) ReleaseFloatingLicense(ctx context.Context) error {
	if err := ls.validate(); err != nil {
		return err
	}
	ld := ls.LicenseData

	isActive, isEnabled, isExpired := ls.CheckLicenseStatus()
	if !isEnabled {
		return fmt.Errorf("license is not enabled")
	}
	if !isActive {
		return fmt.Errorf("license is not active")
	}
	if isExpired {
		return fmt.Errorf("license is expired")
	}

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

	// Manually revoke the floating license locally
	ld.RevokeFloatingLicense()
	err = ls.DataHandler.SaveLicense(ld, config.HardwareId)
	if err != nil {
		return fmt.Errorf("failed to store license: %w", err)
	}

	return err
}

// Borrow requests an extension of a floating license's validity period and updates the local license file.
//
// This function:
// 1. Validates the `LicenseManager` configuration.
// 2. Ensures that the license is a floating or floating cloud license.
// 3. If `borrowed_until` is nil, sets the borrow time to the maximum allowed borrow duration.
// 4. Sends a borrow request to the LicenseSpring API with the specified `borrowed_until` time.
// 5. Updates the local license data with the new floating period and marks the license as borrowed.
// 6. Saves the updated license data.
//
// Parameters:
// - ctx: Context for managing the request lifecycle.
// - borrowed_until: The time until which the license should be borrowed. If nil, the maximum borrow duration is used.
//
// Returns:
// - error: An error if validation, API request, or saving the license fails.
func (ls *LicenseManager) Borrow(ctx context.Context, borrowed_until *time.Time) error {
	if err := ls.validate(); err != nil {
		return err
	}

	ld := ls.LicenseData

	if !ld.IsFloatingorFloatingCloud() {
		return fmt.Errorf("license is not floating or floating cloud")
	}

	config := ls.LicenseClient.LicenseClientConfiguration
	authData := ld.AuthenticationData

	var borrowed_until_value time.Time
	if borrowed_until == nil {
		extended_time := ld.FloatingPeriod.Add(time.Duration(ld.MaxBorrowTime) * time.Hour).UTC()
		borrowed_until_value = extended_time
	} else {
		borrowed_until_value = *borrowed_until
	}

	// Create borrow request
	request := license_client.FloatingBorrowRequest{
		LicenseRequest: license_client.LicenseRequest{
			HardwareId: config.HardwareId,
			Product:    config.ProductCode,
			Auth:       authData,
		},
		BorrowedUntil: borrowed_until_value.Format("2006-01-02T15:04:05Z"),
	}

	// Send borrow request
	borrowResp := ls.LicenseClient.FloatingBorrow(ctx, request)
	if borrowResp.Error != nil {
		return fmt.Errorf("failed to borrow license: %w", borrowResp.Error)
	}

	// Update local license data
	borrowed_time := borrowResp.Value.BorrowedUntil
	ld.UpdateFloatingPeriodBorrowed(borrowed_time)
	ld.SetBorrowed(true)

	// Save updated license
	err := ls.DataHandler.SaveLicense(ld, config.HardwareId)
	if err != nil {
		return fmt.Errorf("failed to store license: %w", err)
	}

	return nil
}

// BorrowHoursAndDays calculates a borrow expiration time based on the provided hours and days, then calls `Borrow`.
//
// This function:
// 1. Validates that at least one of the `hours` or `days` values is positive.
// 2. Converts the provided hours and days into a valid `time.Time` value representing the borrow expiration.
// 3. Calls the `Borrow` function with the calculated expiration time.
//
// Parameters:
// - ctx: Context for managing the request lifecycle.
// - hours: Number of hours to borrow the license.
// - days: Number of days to borrow the license.
//
// Returns:
// - error: An error if the input values are invalid or if the `Borrow` function fails.
func (ls *LicenseManager) BorrowHoursAndDays(ctx context.Context, hours, days int) error {
	if hours <= 0 && days <= 0 {
		return fmt.Errorf("either hours or days have negative values")
	}

	borrowed_until := time.Now().Add(time.Duration(hours+24*days) * time.Hour).UTC()
	return ls.Borrow(ctx, &borrowed_until)
}

// LocalCheck validates various criteria in the current license data and returns a struct
// containing the results of each check as individual fields.
func (ls *LicenseManager) LocalCheck(verifySignature bool) core_response.LocalCheckResponse {
	// todo: incomplete
	config := ls.LicenseClient.LicenseClientConfiguration
	ld := ls.LicenseData

	var local_check_response core_response.LocalCheckResponse

	local_check_response.ProductMismatch = (ld.ProductCode != config.ProductCode)

	device_licensed := (ld.HardwareID == config.HardwareId)
	local_check_response.DeviceLicensed = device_licensed
	ld.IsUnlicensedCopy = !device_licensed

	ls.CheckLicenseStatus()

	local_check_response.LicenseActive = ld.IsActive
	local_check_response.IsExpired = ld.IsExpired
	local_check_response.LicenseEnabled = ld.IsEnabled
	local_check_response.FloatingExpired = ls.IsFloatingPeriodExpired()
	local_check_response.IsClockTampered = time.Now().UTC().After(ld.LastUsageData)

	return local_check_response

}

func (ls *LicenseManager) IsFloatingPeriodExpired() bool {
	ld := ls.LicenseData
	return time.Now().After(*ld.FloatingPeriod)
}

func (ls *LicenseManager) CheckLicenseStatus() (isActive, isEnabled, isExpired bool) {
	isActive = ls.LicenseData.IsActive
	isEnabled = ls.LicenseData.IsEnabled
	isExpired = ls.isValidityPeriodExpired()
	return isActive, isEnabled, isExpired
}

func (ls *LicenseManager) isValidityPeriodExpired() bool {
	if ls.LicenseData.IsExpired {
		return true
	}
	if time.Now().UTC().After(*ls.LicenseData.ValidityWithGracePeriod()) {
		ls.LicenseData.IsExpired = true
		ls.DataHandler.SaveLicense(ls.LicenseData, ls.LicenseClient.HardwareId)
		return true
	}
	return false
}

// GetOfflineActivateData generates an offline license activation request based on the current LicenseManager configuration.
//
// This function:
// 1. Creates an offline activation request containing hardware ID, product code, authentication data, and a request ID.
// 2. Signs the request and encodes it in base64 format.
// 3. Includes additional credentials based on the authentication method:
//   - OAuth: Uses client ID and secret.
//   - API Key: Uses the provided API key.
//
// 4. Creates an `OfflineActivationGuard` object and embeds it in the response.
// 5. Returns an `OfflineActivationData` object containing the encoded activation request.
//
// This data will be used in `CreateOfflineActivationFile` to store the offline activation request as a file.
//
// Returns:
// - types.OfflineActivationData: The offline activation request data.
// - error: An error if validation or request generation fails.
func (ls *LicenseManager) GetOfflineActivateData() (types.OfflineActivationData, error) {
	if err := ls.validate(); err != nil {
		return types.OfflineActivationData{}, err
	}

	conf := ls.LicenseClient.LicenseClientConfiguration
	hardwareId := conf.HardwareId
	currentDate := time.Now().UTC()
	authData := ls.LicenseData.AuthenticationData
	productCode := conf.ProductCode

	// Create activation request
	activationReq := core_request.ActivationRequest{
		LicenseRequest: core_request.LicenseRequest{
			HardwareId: hardwareId,
			Product:    productCode,
			Auth:       authData,
		},
	}

	currentDateStr := currentDate.Format(time.RFC1123)

	// Generate offline request
	generatedRequest := license_client.OfflineRequest{
		Date:              currentDateStr,
		Request:           "activation",
		Signature:         ls.LicenseClient.OfflineLicenseSignature(currentDateStr, authData),
		RequestId:         uuid.New().String(),
		ActivationRequest: activationReq,
	}

	// Include appropriate credentials based on authentication method
	if conf.IsOauth {
		if conf.OauthClientID == "" {
			return types.OfflineActivationData{}, fmt.Errorf("in OAuth mode, client ID cannot be empty. Please reconfigure")
		}
		generatedRequest.ClientId = conf.OauthClientID
	} else {
		if conf.ApiKey == "" {
			return types.OfflineActivationData{}, fmt.Errorf("API Key cannot be empty. Please reconfigure")
		}
		generatedRequest.ApiKey = conf.ApiKey
	}

	// Encode request to base64
	dataJSON, err := json.Marshal(generatedRequest)
	if err != nil {
		return types.OfflineActivationData{}, fmt.Errorf("failed to marshal offline license request: %w", err)
	}

	dataStr := base64.StdEncoding.EncodeToString(dataJSON)

	// Prepare response object
	var ret types.OfflineActivationData
	ret.Data = dataStr
	ret.IsActivation = true
	ret.OfflineActivationGuard = ls.CreateActivationGuard(generatedRequest.RequestId)

	return ret, nil
}

// CreateActivationGuard generates an `OfflineActivationGuard` object containing activation metadata.
//
// This function is called by `GetOfflineActivateData` to create an activation guard file entry.
// It embeds the provided offline request ID, the current device's hardware ID, and the creation timestamp.
//
// Parameters:
// - id: The offline request ID associated with the activation request.
//
// Returns:
// - types.OfflineActivationGuard: The activation guard data containing request metadata.
func (ls *LicenseManager) CreateActivationGuard(id string) types.OfflineActivationGuard {
	hardwareId := ls.LicenseClient.LicenseClientConfiguration.HardwareId
	return types.OfflineActivationGuard{
		Id:          id,
		DeviceId:    hardwareId,
		DateCreated: time.Now().UTC(),
	}
}

// CreateOfflineActivationFile generates and stores an offline license activation request file.
//
// This function:
// 1. Retrieves offline activation data using `GetOfflineActivateData`.
// 2. Saves the activation request and encrypted guard file using `DataHandler.SaveOfflineRequest`.
// 3. If `customFilePath` is empty, the activation request is stored on the Desktop.
// 4. Returns the file path where the activation request was saved.
//
// Parameters:
// - customFilePath: Custom path where the offline activation request should be stored. If empty, defaults to the Desktop.
//
// Returns:
// - string: The path where the activation request file was stored.
// - error: An error if the request generation or file storage fails.
func (ls *LicenseManager) CreateOfflineActivationFile(customFilePath string) (string, error) {
	if err := ls.validate(); err != nil {
		return "", err
	}

	offlineActivationData, err := ls.GetOfflineActivateData()
	if err != nil {
		return "", fmt.Errorf("failed to get offline activation data: %w", err)
	}

	ds := ls.DataHandler
	conf := ls.LicenseClient.LicenseClientConfiguration

	path, err := ds.SaveOfflineRequest(offlineActivationData, customFilePath, offlineActivationData.IsActivation, conf.SharedKey)
	if err != nil {
		return "", fmt.Errorf("failed to save offline request: %w", err)
	}

	fmt.Printf("Created offline activation request file, ID: %s at path: %s\n",
		offlineActivationData.OfflineActivationGuard.Id, path)

	return path, err
}

// ActivateLicenseOffline processes an offline license activation file and updates the local license data.
//
// This function:
// 1. Loads and decodes the offline activation response file.
// 2. Validates the activation guard file (if enabled) to ensure secure activation.
// 3. Creates a license object from the activation data and updates the local license storage.
// 4. Removes the offline activation file and guard file after a successful activation.
//
// Parameters:
// - offlineLicenseFilePath: The path to the offline license activation file provided by the offline portal.
//
// Returns:
// - error: An error if loading, validating, or storing the license fails.
func (ls *LicenseManager) ActivateLicenseOffline(offlineLicenseFilePath string) error {
	if err := ls.validate(); err != nil {
		return err
	}

	conf := ls.LicenseClient.LicenseClientConfiguration

	// Load offline activation response
	activationData, err := ls.DataHandler.LoadOfflineResponse(offlineLicenseFilePath, conf.EnableGuardFile, conf.SharedKey)
	if err != nil {
		return fmt.Errorf("failed to load the offline license response: %w", err)
	}

	// Decode the base64-encoded activation data
	dataJSON, err := base64.StdEncoding.DecodeString(activationData.Data)
	if err != nil {
		return fmt.Errorf("failed to decode the offline license response: %w", err)
	}

	var licenseResponse core_response.OfflineLicenseResponse
	err = json.Unmarshal(dataJSON, &licenseResponse)
	if err != nil {
		return fmt.Errorf("failed to unmarshal offline license response: %w", err)
	}

	// Validate the activation guard if required
	if activationData.UseGuard {
		err := ls.CheckActivationGuard(activationData.OfflineActivationGuard, licenseResponse.RequestId)
		if err != nil {
			return fmt.Errorf("failed to check the activation guard file: %w", err)
		}
	}

	// Create license object from activation file
	licenseData, err := ls.CreateLicenseFromFile(licenseResponse, dataJSON)
	if err != nil {
		return fmt.Errorf("failed to create a license from file: %w", err)
	}

	ls.LicenseData = licenseData
	ld := ls.LicenseData
	config := ls.LicenseClient.LicenseClientConfiguration

	// Save the updated license data
	err = ls.DataHandler.SaveLicense(ld, config.HardwareId)
	if err != nil {
		return fmt.Errorf("failed to store license: %w", err)
	}

	// Remove offline activation file after successful activation
	err = ls.DataHandler.RemoveOfflineActivationData(offlineLicenseFilePath)
	if err != nil {
		return fmt.Errorf("failed to remove the offline activation data from storage: %w", err)
	}

	return nil
}

// CreateLicenseFromFile processes an offline activation file and generates local license data.
//
// This function:
// 1. Validates the LicenseManager configuration.
// 2. Ensures that the offline license data matches the current device and product configuration.
// 3. Verifies the license signatures (`LicenseSignatureV2` and `OfflineSignature`).
// 4. Calls `CreateLicense` to convert the offline license response into local license data.
//
// Parameters:
// - offline_license_response: The offline license response data extracted from the activation file.
// - dataJSON: The raw JSON data of the offline activation file.
//
// Returns:
// - *types.LicenseData: The generated local license data.
// - error: An error if validation, signature verification, or license creation fails.
func (ls *LicenseManager) CreateLicenseFromFile(offline_license_response core_response.OfflineLicenseResponse, dataJSON []byte) (*types.LicenseData, error) {
	if err := ls.validate(); err != nil {
		return nil, err
	}

	// Ensure required signatures are present
	if offline_license_response.LicenseSignature == "" || offline_license_response.LicenseSignatureV2 == "" || offline_license_response.OfflineSignature == "" {
		return nil, fmt.Errorf("license signature not found")
	}

	// Verify that the license belongs to the current device
	if offline_license_response.HardwareID != ls.LicenseClient.LicenseClientConfiguration.HardwareId {
		return nil, fmt.Errorf("the license does not belong to this device")
	}

	// Verify that the license belongs to the correct product
	if offline_license_response.ProductDetails.ShortCode != ls.LicenseClient.LicenseClientConfiguration.ProductCode {
		return nil, fmt.Errorf("the license does not belong to this product")
	}

	// Validate license signature V2
	err := auth.VerifySignatureV2Offline(offline_license_response.LicenseSignatureV2, dataJSON)
	if err != nil {
		return nil, fmt.Errorf("license signature is not valid: %v", err)
	}

	// Extract date from JSON response
	dateValue, err := ExtractDate(dataJSON)
	if err != nil {
		return nil, fmt.Errorf("failed to extract date from JSON response: %w", err)
	}

	// Generate and verify the offline signature
	generatedSignature := ls.LicenseClient.LicenseClientConfiguration.OfflineLicenseSignature(dateValue, ls.LicenseData.AuthenticationData)
	if offline_license_response.OfflineSignature != generatedSignature {
		return nil, fmt.Errorf("the license does not belong to this product")
	}

	// Create local license and verify signature V1
	ld, err := ls.CreateLicense(offline_license_response.LicenseResponse, ls.LicenseData.AuthenticationData, true)
	if err != nil {
		return nil, fmt.Errorf("failed to create license from offline license response: %w", err)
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

// CreateLicense generates a `LicenseData` object using the provided license response.
//
// This function is called by both `ActivateLicense` (online activation) and `CreateLicenseFromFile` (offline activation)
// to process the license response and update the local license data.
//
// Parameters:
// - license_response: The license response data received from an online or offline activation request.
// - authData: Authentication data associated with the license.
// - verify: A flag indicating whether signature verification should be performed (currently skipped).
//
// Returns:
// - *types.LicenseData: The generated or updated license data.
// - error: An error if updating the license data fails.
func (ls *LicenseManager) CreateLicense(license_response core_response.LicenseResponse, authData auth.Auth, verify bool) (*types.LicenseData, error) {
	// Skip signature V1 verification for now
	ls.OfflineActivationGuard.Reset()

	ld, err := ls.UpdateDataFromLicenseResponse(license_response)
	return ld, err
}

// CheckActivationGuard verifies the validity of an `OfflineActivationGuard` object.
//
// This function ensures that the activation guard is compatible with the current `LicenseManager` configuration
// by checking the following conditions:
// 1. The activation guard is valid (i.e., has not expired).
// 2. The request ID matches the expected activation request ID.
// 3. The activation belongs to the correct device.
//
// Parameters:
// - activationGuard: The `OfflineActivationGuard` object to be validated.
// - id: The expected request ID for the activation.
//
// Returns:
// - error: An error if validation fails due to an invalid guard, ID mismatch, or incorrect device.
func (ls *LicenseManager) CheckActivationGuard(activationGuard types.OfflineActivationGuard, id string) error {
	var guard types.OfflineActivationGuard

	// Use the provided activation guard if no existing one is set
	if (ls.OfflineActivationGuard == types.OfflineActivationGuard{}) {
		guard = activationGuard
	} else {
		guard = ls.OfflineActivationGuard
	}

	// Validate the activation guard details
	if !guard.IsValid() {
		return fmt.Errorf("activation data is not valid, please restart the activation process")
	} else if guard.Id != id {
		return fmt.Errorf("response file ID mismatch, please restart the activation process")
	} else if guard.DeviceId != ls.LicenseClient.LicenseClientConfiguration.HardwareId {
		return fmt.Errorf("license does not belong to this device")
	}

	return nil
}

// GetOfflineDeactivateData generates an offline deactivation request to be uploaded to the offline portal.
//
// This function:
// 1. Creates a deactivation request containing hardware ID, product code, authentication data, and a request ID.
// 2. Includes the number of local consumptions, as well as optional feature and variable data (if applicable).
// 3. Uses OAuth credentials (client ID) or API key based on the authentication method.
// 4. Encodes the request in base64 format and returns it as an `OfflineActivationData` object.
//
// Parameters:
// - localConsumptions: The number of local consumptions associated with the license.
// - features: Additional feature-related data (to be integrated in the future).
// - customVariables: Custom variables for the deactivation request (to be integrated in the future).
//
// Returns:
// - types.OfflineActivationData: The generated offline deactivation request data.
// - error: An error if validation or request generation fails.
func (ls *LicenseManager) GetOfflineDeactivateData(localConsumptions int, customVariables interface{}) (types.OfflineActivationData, error) {
	if err := ls.validate(); err != nil {
		return types.OfflineActivationData{}, err
	}

	conf := ls.LicenseClient.LicenseClientConfiguration
	hardwareId := conf.HardwareId
	currentDate := time.Now().UTC()
	authData := ls.LicenseData.AuthenticationData
	productCode := conf.ProductCode

	// Create deactivation request
	activationReq := core_request.ActivationRequest{
		LicenseRequest: core_request.LicenseRequest{
			HardwareId: hardwareId,
			Product:    productCode,
			Auth:       authData,
		},
	}

	currentDateStr := currentDate.Format(time.RFC1123)

	// Generate offline deactivation request
	generatedRequest := license_client.OfflineRequest{
		Date:              currentDateStr,
		Request:           "deactivation",
		Signature:         ls.LicenseClient.OfflineLicenseSignature(currentDateStr, authData),
		RequestId:         uuid.New().String(),
		ActivationRequest: activationReq,
		LocalConsumptions: localConsumptions,
		Variables:         ls.LicenseData.VariablesManager.Variables,
	}

	generatedRequest.SetFeatures(ls.LicenseData.LicenseFeatures)

	// Include appropriate credentials based on authentication method
	if conf.IsOauth {
		if conf.OauthClientID == "" {
			return types.OfflineActivationData{}, fmt.Errorf("in OAuth mode, client ID cannot be empty. Please reconfigure")
		}
		generatedRequest.ClientId = conf.OauthClientID
	} else {
		if conf.ApiKey == "" {
			return types.OfflineActivationData{}, fmt.Errorf("API Key cannot be empty. Please reconfigure")
		}
		generatedRequest.ApiKey = conf.ApiKey
	}

	// Encode request to base64
	dataJSON, err := json.Marshal(generatedRequest)
	if err != nil {
		return types.OfflineActivationData{}, fmt.Errorf("failed to marshal the offline activation request: %w", err)
	}

	dataStr := base64.StdEncoding.EncodeToString(dataJSON)

	// Prepare response object
	var ret types.OfflineActivationData
	ret.Data = dataStr
	ret.IsActivation = false

	return ret, nil
}

// DeactivateOffline generates an offline deactivation request file and stores it at the specified location.
//
// This function:
// 1. Marks the license as inactive and decrements the activation count.
// 2. Saves the updated license data to local storage.
// 3. Generates an offline deactivation request file using `GetOfflineDeactivateData`.
// 4. Stores the request file at `customFilePath`, or defaults to a preconfigured location if empty.
// 5. The caller should use `DataHandler.ClearLocalStorage` to remove license data after deactivation.
//
// Parameters:
// - customFilePath: Custom path where the offline deactivation request file should be stored.
//
// Returns:
// - string: The file path where the deactivation request was stored.
// - error: An error if validation, license update, or file storage fails.
func (ls *LicenseManager) DeactivateOffline(customFilePath string) (string, error) {
	if err := ls.validate(); err != nil {
		return "", err
	}

	ld := ls.LicenseData

	// Mark the license as inactive and decrement activation count if it's currently active
	if ls.LicenseData.IsActive {
		ld.IsActive = false
		ld.DecrementTimesActivated()
		config := ls.LicenseClient.LicenseClientConfiguration

		err := ls.DataHandler.SaveLicense(ld, config.HardwareId)
		if err != nil {
			return "", fmt.Errorf("failed to store license: %w", err)
		}
	}

	offlineDeactivationData, err := ls.GetOfflineDeactivateData(ld.LocalConsumptions, nil)
	if err != nil {
		return "", fmt.Errorf("failed to get offline deactivation data: %w", err)
	}

	conf := ls.LicenseClient.LicenseClientConfiguration
	ds := ls.DataHandler

	// Store the offline deactivation request
	path, err := ds.SaveOfflineRequest(offlineDeactivationData, customFilePath, offlineDeactivationData.IsActivation, conf.SharedKey)
	if err != nil {
		return "", fmt.Errorf("failed to save the offline request: %w", err)
	}

	fmt.Printf("Created offline deactivation request file at path: %s\n", path)

	return path, err
}

// OfflineUpdate processes an offline refresh file to update the local license data.
//
// This function:
// 1. Loads and decodes the offline license refresh file.
// 2. Validates the license response, including checking the hardware ID, product code, and digital signatures.
// 3. If `resetConsumption` is false, it updates the license data but retains local consumption values.
// 4. If `resetConsumption` is true, it updates the license data and resets local consumption counts.
// 5. Saves the updated license data to the license file.
//
// Parameters:
// - path: The file path to the offline license refresh file.
// - resetConsumption: If true, resets local consumption values; otherwise, retains them.
//
// Returns:
// - error: An error if loading, validation, or updating the license fails.
func (ls *LicenseManager) OfflineUpdate(path string, resetConsumption bool) error {
	if err := ls.validate(); err != nil {
		return err
	}

	// Load offline license file
	dataStr, err := ls.DataHandler.LoadOfflineLicense(path)
	if err != nil {
		return fmt.Errorf("failed to load offline license: %w", err)
	}

	// Decode base64-encoded license response
	dataJSON, err := base64.StdEncoding.DecodeString(dataStr)
	if err != nil {
		return fmt.Errorf("failed to decode the offline license response: %w", err)
	}

	// Unmarshal JSON data
	var check_response core_response.CheckResponse
	err = json.Unmarshal(dataJSON, &check_response)
	if err != nil {
		return fmt.Errorf("failed to unmarshal offline license response: %w", err)
	}

	conf := ls.LicenseClient.LicenseClientConfiguration

	// Validate license signatures and hardware ID
	if check_response.LicenseSignature == "" || check_response.LicenseSignatureV2 == "" || check_response.OfflineSignature == "" {
		return fmt.Errorf("license signature not found")
	}

	if check_response.HardwareID != conf.HardwareId {
		return fmt.Errorf("the license does not belong to this device")
	}

	if check_response.ProductDetails.ShortCode != conf.ProductCode {
		return fmt.Errorf("the license does not belong to this product")
	}

	// Verify license signature V2
	err = auth.VerifySignatureV2OfflineRefresh(check_response.LicenseSignatureV2, dataJSON)
	if err != nil {
		return fmt.Errorf("license signature is not valid: %v", err)
	}

	// Extract and verify offline signature
	dateValue, err := ExtractDate(dataJSON)
	if err != nil {
		return fmt.Errorf("failed to extract date from JSON response: %w", err)
	}

	generatedSignature := conf.OfflineLicenseSignature(dateValue, ls.LicenseData.AuthenticationData)
	if check_response.OfflineSignature != generatedSignature {
		return fmt.Errorf("the license does not belong to this product")
	}

	ld := ls.LicenseData

	// Handle consumption-based licenses
	if !resetConsumption && ld.LicenseType == check_response.LicenseType.Consumption() {
		local_consumption := ld.LocalConsumptions
		ls.UpdateData(check_response.LicenseResponse, check_response.LicenseEnabled, check_response.IsExpired, resetConsumption)
		ld.UpdateConsumption(local_consumption)
	} else {
		ls.UpdateData(check_response.LicenseResponse, check_response.LicenseEnabled, check_response.IsExpired, resetConsumption)
	}

	// Save the updated license data
	err = ls.DataHandler.SaveLicense(ld, conf.HardwareId)
	if err != nil {
		return fmt.Errorf("failed to store license: %w", err)
	}

	return nil
}

// --- features --- //

func (ls *LicenseManager) SetFeatureConsumption(consumptionResponse core_response.FeatureConsumptionResponse) types.LicenseFeature {
	f := types.LicenseFeature{}
	f.LocalConsumptions = 0
	f.TotalConsumptions = consumptionResponse.TotalConsumptions
	f.MaxConsumption = consumptionResponse.MaxConsumptions
	f.AllowOverages = consumptionResponse.AllowOverages
	f.MaxOverages = consumptionResponse.MaxOverages
	f.AllowUnlimitedConsumptions = consumptionResponse.AllowUnlimitedConsumptions
	f.AllowNegativeConsumptions = consumptionResponse.AllowNegativeConsumptions
	f.ResetConsumption = consumptionResponse.ResetConsumption
	f.ConsumptionPeriod = consumptionResponse.ConsumptionPeriod

	return f
}

func (ls *LicenseManager) syncFeatureConsumption(ctx context.Context, featureCodes ...string) error {
	if err := ls.validate(); err != nil {
		return err
	}

	updateFeature := func(feature *types.LicenseFeature) error {

		if feature.FeatureType != types.FeatureTypeConsumption || feature.LocalConsumptions == 0 {
			return nil
		}

		config := ls.LicenseClient.LicenseClientConfiguration
		ld := ls.LicenseData
		authData := ld.AuthenticationData

		request := core_request.FeatureConsumptionRequest{
			LicenseRequest: core_request.LicenseRequest{
				HardwareId: config.HardwareId,
				Product:    config.ProductCode,
				Auth:       authData,
			},
			Feature:      feature.Code,
			Consumptions: feature.LocalConsumptions,
		}

		resp := ls.LicenseClient.AddFeatureConsumption(ctx, request)
		if resp.Error != nil {
			return fmt.Errorf("failed to add consumption to license: %w", resp.Error)
		}

		cr := resp.Value
		*feature = ls.SetFeatureConsumption(cr)

		return nil
	}

	if len(featureCodes) == 0 {
		for _, feature := range ls.LicenseData.LicenseFeatures {
			err := updateFeature(feature)
			if err != nil {
				// log.Error(err)
			}
		}
	} else {
		for _, featureCode := range featureCodes {
			feature, err := ls.LicenseData.FeatureManager.GetFeature(featureCode)
			if err != nil {
				return fmt.Errorf("failed to get feature %s: %w", featureCode, err)
			}
			err = updateFeature(feature)
			if err != nil {
				// log.Error(err)
			}
		}
	}
	return nil

}

func (ls *LicenseManager) SyncFeatureConsumption(ctx context.Context, featureCodes ...string) error {

	err := ls.syncFeatureConsumption(ctx, featureCodes...)
	if err != nil {
		return fmt.Errorf("failed to sync feature consumption: %w", err)
	}
	ls.LicenseData.ResetGracePeriodStartDate()
	err = ls.DataHandler.SaveLicense(ls.LicenseData, ls.LicenseClient.LicenseClientConfiguration.HardwareId)
	if err != nil {
		return fmt.Errorf("failed to store license: %w", err)
	}
	return nil
}

func (ls *LicenseManager) UdapteFeatureConsumption(featureCode string, value int, saveLicense bool) error {
	if value == 0 {
		return nil
	}
	err := ls.LicenseData.UpdateFeatureConsumption(featureCode, value)
	if err != nil {
		return err
	}
	if saveLicense {
		err = ls.DataHandler.SaveLicense(ls.LicenseData, ls.LicenseClient.LicenseClientConfiguration.HardwareId)
		if err != nil {
			return fmt.Errorf("failed to store license: %w", err)
		}
	}
	return nil
}

func (ls *LicenseManager) CheckLicenseFeature(ctx context.Context, featureCode string) error {

	queryParams := map[string]string{
		"hardware_id": ls.LicenseClient.HardwareId,
		"product":     ls.LicenseClient.ProductCode,
		"feature":     featureCode,
	}

	authData := ls.LicenseData.AuthenticationData
	if authData.Key != "" {
		queryParams["license_key"] = authData.Key
	} else {
		queryParams["username"] = authData.Username
	}

	resp := ls.LicenseClient.CheckLicenseFeature(ctx, featureCode, queryParams)
	if resp.Error != nil {
		return fmt.Errorf("failed to check license feature: %w", resp.Error)
	}
	floating_in_use := resp.Value.FloatingInUseDevices
	err := ls.LicenseData.RegisterFloatingFeature(featureCode, floating_in_use)
	if err != nil {
		return fmt.Errorf("failed to register floating feature: %w", err)
	}
	err = ls.DataHandler.SaveLicense(ls.LicenseData, ls.LicenseClient.LicenseClientConfiguration.HardwareId)
	if err != nil {
		return fmt.Errorf("failed to store license: %w", err)
	}
	return nil
}

func (ls *LicenseManager) ReleaseFloatingLicenseFeature(ctx context.Context, featureCode string) error {

	config := ls.LicenseClient.LicenseClientConfiguration
	ld := ls.LicenseData
	authData := ld.AuthenticationData

	request := core_request.FloatingFeatureRequest{
		LicenseRequest: core_request.LicenseRequest{
			HardwareId: config.HardwareId,
			Product:    config.ProductCode,
			Auth:       authData,
		},
		Feature: featureCode,
	}

	err := ls.LicenseClient.ReleaseFloatingLicenseFeature(ctx, request)
	if err != nil {
		return fmt.Errorf("failed to check license feature: %w", err)
	}
	err = ls.LicenseData.ReleaseFloatingFeature(featureCode)
	if err != nil {
		return fmt.Errorf("failed to check license feature: %w", err)
	}
	err = ls.DataHandler.SaveLicense(ls.LicenseData, ls.LicenseClient.LicenseClientConfiguration.HardwareId)
	if err != nil {
		return fmt.Errorf("failed to store license: %w", err)
	}
	return nil
}

// --- load current license --- //

// GetCurrentLicense
func (ls *LicenseManager) GetCurrentLicense() (*types.LicenseData, error) {
	productCode := ls.LicenseClient.LicenseClientConfiguration.ProductCode

	lcs_file, err := ls.DataHandler.LoadLicense(productCode)
	if err != nil {
		return nil, fmt.Errorf("failed to load license: %w", err)
	}
	ls.LicenseData = lcs_file.LicenseData

	return ls.LicenseData, nil
}

// --- air gap --- //

// GetAirGapActivationCode
func (ls *LicenseManager) GetAirGapActivationCode(initializationCode, licenseKey string) (string, error) {
	ret, err := ls.LicenseClient.AirgapInitialization(initializationCode, licenseKey)
	if err != nil {
		return "", fmt.Errorf("failed to initialize the air-gap process: %w", err)
	}
	guard := ls.CreateActivationGuard(licenseKey)
	err = ls.DataHandler.SaveGuardFile(guard)
	if err != nil {
		return "", fmt.Errorf("failed to save the guard file: %w", err)
	}
	return ret, nil
}

// ActivateAirGapLicense
func (ls *LicenseManager) ActivateAirGapLicense(confimationCode, policyPath, licenseKey, policyId string) error {
	if !ls.LicenseClient.VerifyConfirmationCode(confimationCode, licenseKey, policyId) {
		return fmt.Errorf("confimation code is invalid")
	}

	activateAirGap := func(path string) error {

		conf := ls.LicenseClient.LicenseClientConfiguration

		// Load offline activation response
		activationData, err := ls.DataHandler.LoadOfflineResponse(path, conf.EnableGuardFile, conf.SharedKey)
		if err != nil {
			return fmt.Errorf("failed to load the offline license response: %w", err)
		}

		// Decode the base64-encoded activation data
		dataJSON, err := base64.StdEncoding.DecodeString(activationData.Data)
		if err != nil {
			return fmt.Errorf("failed to decode the offline license response: %w", err)
		}

		var licenseResponse core_response.OfflineLicenseResponse
		err = json.Unmarshal(dataJSON, &licenseResponse)
		if err != nil {
			return fmt.Errorf("failed to unmarshal offline license response: %w", err)
		}

		if strconv.FormatInt(licenseResponse.Id, 10) != policyId {
			return fmt.Errorf("policy file ID mismatch, please use another file")
		}

		// Validate the activation guard if required
		if activationData.UseGuard {
			err := ls.CheckActivationGuard(activationData.OfflineActivationGuard, licenseResponse.RequestId)
			if err != nil {
				return fmt.Errorf("failed to check the activation guard file: %w", err)
			}
		}

		// Create license object from activation file
		licenseData, err := ls.CreateLicense(licenseResponse.LicenseResponse, ls.LicenseData.AuthenticationData, true)
		if err != nil {
			return fmt.Errorf("failed to create a license from air-gap policy file: %w", err)
		}

		ls.LicenseData = licenseData
		ld := ls.LicenseData
		config := ls.LicenseClient.LicenseClientConfiguration

		// Save the updated license data
		err = ls.DataHandler.SaveLicense(ld, config.HardwareId)
		if err != nil {
			return fmt.Errorf("failed to store license: %w", err)
		}

		return nil
	}

	info, err := os.Stat(policyPath)
	if err != nil {
		return fmt.Errorf("error accessing path: %w", err)
	}

	// If it's a file
	if !info.IsDir() {
		err := activateAirGap(policyPath)
		if err != nil {
			return fmt.Errorf("failed to activate airgap license using policy file %s: %w", policyPath, err)
		}
		return nil
	} else {
		entries, err := os.ReadDir(policyPath)
		if err != nil {
			return fmt.Errorf("error reading directory: %w", err)
		}

		for _, entry := range entries {
			if entry.IsDir() {
				continue // skip subdirectories
			}
			filePath := filepath.Join(policyPath, entry.Name())
			err = activateAirGap(filePath)
			if err == nil {
				break
			}
		}
		if err != nil {
			return fmt.Errorf("failed to activate an airgap license using any policy file in %s: %w", policyPath, err)
		}
	}
	return nil

}

// --- license customer users --- //
func (ls *LicenseManager) GetLicenseUsers(ctx context.Context, customer types.Customer) (*license_client.CustomerLicenseUsersResponse, error) {
	request := license_client.CustomerLicenseUsersRequest{
		Customer: customer,
	}

	resp := ls.LicenseClient.CustomerLicenseUsers(ctx, request)
	if resp.Error != nil {
		return nil, fmt.Errorf("failed to get users: %w", resp.Error)
	}
	return &resp.Value, nil

}

func (ls *LicenseManager) GetDeviceVariables(ctx context.Context, getFromBackend bool) ([]types.DeviceVariable, error) {
	if err := ls.validate(); err != nil {
		return nil, err
	}

	if !getFromBackend {
		return ls.LicenseData.VariablesManager.Variables, nil
	}

	config := ls.LicenseClient.LicenseClientConfiguration
	authData := ls.LicenseData.AuthenticationData

	// Create a request using the configuration
	request := core_request.LicenseRequest{
		HardwareId: config.HardwareId,
		Product:    config.ProductCode,
		Auth:       authData,
	}

	resp := ls.LicenseClient.GetDeviceVariables(ctx, request)
	if resp.Error != nil {
		return nil, fmt.Errorf("failed to activate license: %w", resp.Error)
	}

	variables := resp.Value
	ls.LicenseData.VariablesManager.UpdateVariables(variables)
	err := ls.DataHandler.SaveLicense(ls.LicenseData, config.HardwareId)
	if err != nil {
		return nil, fmt.Errorf("failed to get device variables: %w", err)
	}

	return variables, nil
}

func (ls *LicenseManager) SendDeviceVariables(ctx context.Context) error {

	data := ls.LicenseData.GetVariablesForSending()
	if len(data) == 0 {
		return fmt.Errorf("no variables found")
	}
	ls.CheckLicenseStatus()

	authData := ls.LicenseData.AuthenticationData
	config := ls.LicenseClient.LicenseClientConfiguration
	request := core_request.DeviceVariablesRequest{
		LicenseRequest: core_request.LicenseRequest{
			HardwareId: config.HardwareId,
			Product:    config.ProductCode,
			Auth:       authData,
		},
		Variables: data,
	}
	err := ls.LicenseClient.TrackDeviceVariables(ctx, request)
	if err != nil {
		return fmt.Errorf("failed to send device variables to LS: %w", err)
	}
	ls.LicenseData.ResetGracePeriodStartDate()
	return nil
}

func (ls *LicenseManager) SendDeviceData(ctx context.Context, customFields []core_request.CustomFields) error {
	for _, customField := range customFields {
		ls.LicenseData.AddDeviceVariable(types.DeviceVariable{Name: customField.Name, Value: customField.Value})
	}
	err := ls.SendDeviceVariables(ctx)
	if err != nil {
		return fmt.Errorf("failed to send device variables: %w", err)
	}
	return nil
}

// if self hosted, set veryfSignature to false
func (ls *LicenseManager) GetProductDetails(ctx context.Context, includeLatestVersion, veryfSignature bool) (*core_response.ProductDetails, error) {
	var resp core_client.Response[core_response.ProductDetails]
	if includeLatestVersion {
		resp = ls.LicenseClient.ProductDetails(ctx, veryfSignature, map[string]string{"include_latest_version": "true"})
	} else {
		resp = ls.LicenseClient.ProductDetails(ctx, veryfSignature)
	}
	if resp.Error != nil {
		return nil, fmt.Errorf("failed to get product details: %w", resp.Error)
	}
	return &resp.Value, nil
}

func (ls *LicenseManager) GetInstallationFile(ctx context.Context, version string, filter core_request.InstallationFileFilter) (*core_response.InstallationFileResponse, error) {
	authData := ls.LicenseData.AuthenticationData
	config := ls.LicenseClient.LicenseClientConfiguration
	request := core_request.LicenseRequest{
		HardwareId: config.HardwareId,
		Product:    config.ProductCode,
		Auth:       authData,
	}
	params := map[string]string{}
	if version != "" {
		params["version"] = version
	}
	if filter.Channel != "" {
		params["channel"] = filter.Channel
	}
	if filter.Environment != "" {
		params["env"] = filter.Environment
	}
	var resp core_client.Response[core_response.InstallationFileResponse]
	if len(params) > 0 {
		resp = ls.LicenseClient.InstallationFile(ctx, request, params)
	} else {
		resp = ls.LicenseClient.InstallationFile(ctx, request)
	}
	if resp.Error != nil {
		return nil, fmt.Errorf("failed to get installation file: %w", resp.Error)
	}
	return &resp.Value, nil

}

func (ls *LicenseManager) GetSSOUrl(ctx context.Context, customerAccount string, useAuthCode bool) (*license_client.SSOUrlResponse, error) {

	params := map[string]string{
		"customer_account_code": customerAccount,
	}
	if useAuthCode {
		params["response_type"] = "code"
	}
	resp := ls.LicenseClient.SSOUrl(ctx, params)
	if resp.Error != nil {
		return nil, fmt.Errorf("failed to get sso url: %w", resp.Error)
	}
	return &resp.Value, nil
}

// GetTrialKey gets the policy id and a customer that can be empty and sends the request to api that
// in turn creates a new trial license and sends the info of that license back to the SDK. and then, in this function
// we extract the auth data of that trial license and return it. if customer is not empty, the license is created with
// customer whose data we send in this function.
func (ls *LicenseManager) GetTrialKey(customer types.Customer, licensePolicy string) (*auth.Auth, error) {
	config := ls.LicenseClient.LicenseClientConfiguration

	request := core_request.TrialLicenseRequest{
		LicenseRequest: core_request.LicenseRequest{
			Product: config.ProductCode,
		},
		Email:       customer.Email,
		FirstName:   customer.FirstName,
		LastName:    customer.LastName,
		CompanyName: customer.CompanyName,
		Phone:       customer.Phone,
		Address:     customer.Address,
		PostCode:    customer.Postcode,
		State:       customer.State,
		Country:     customer.Country,
		City:        customer.City,
		Reference:   customer.Reference,
	}

	resp := ls.LicenseClient.TrialKey(context.Background(), request)

	if resp.Error != nil {
		return nil, fmt.Errorf("failed to get trial key: %w", resp.Error)
	}
	trialKeyResp := &resp.Value
	if trialKeyResp.LicenseKey != "" {
		authData := auth.FromKey(trialKeyResp.LicenseKey)
		return &authData, nil
	} else if trialKeyResp.LicenseUser != "" {
		authData := auth.FromUsername(trialKeyResp.LicenseUser, trialKeyResp.InitialPassword)
		return &authData, nil
	}

	return nil, nil
}

// GetTrialKeyByEmail gets and email and creates a costumer using that email. So, in the platfomr, you can see
// the new customer creted with email.
func (ls *LicenseManager) GetTrialKeyByEmail(email string, licensePolicy string) (*core_response.TrialKeyResponse, error) {

	authData := ls.LicenseData.AuthenticationData
	config := ls.LicenseClient.LicenseClientConfiguration
	request := core_request.TrialLicenseRequest{
		LicenseRequest: core_request.LicenseRequest{
			HardwareId: config.HardwareId,
			Product:    config.ProductCode,
			Auth:       authData,
		},
		Email: email,
	}

	resp := ls.LicenseClient.TrialKey(context.Background(), request)

	if resp.Error != nil {
		return nil, fmt.Errorf("failed to get trial key: %w", resp.Error)
	}

	return &resp.Value, nil
}

// GetVersionList returns a list of versions of a product. the license authenticaiton data and hardware id are
// needed in this request. Also, note that the license associated to this product whose credentials are being
// used here must have been activated. the product must have a file with versions.
func (ls *LicenseManager) GetVersionList(ctx context.Context, filter core_request.InstallationFileFilter) (*[]core_response.Version, error) {

	authData := ls.LicenseData.AuthenticationData
	config := ls.LicenseClient.LicenseClientConfiguration

	request := core_request.Version{
		LicenseRequest: core_request.LicenseRequest{
			HardwareId: config.HardwareId,
			Product:    config.ProductCode,
			Auth:       authData,
		},
		Environment: filter.Environment,
		Channel:     filter.Channel,
	}

	resp := ls.LicenseClient.Versions(context.Background(), request)

	if resp.Error != nil {
		return nil, fmt.Errorf("failed to get version list: %w", resp.Error)
	}

	return &resp.Value, nil
}

func (ls *LicenseManager) ChangePassword(ctx context.Context, newPassword string) error {

	authData := ls.LicenseData.AuthenticationData

	request := license_client.ChangePasswordRequest{
		BasicAuth:   authData.BasicAuth,
		NewPassword: newPassword,
	}

	resp := ls.LicenseClient.ChangePassword(ctx, request)

	if resp.Error != nil {
		return fmt.Errorf("failed to get version list: %w", resp.Error)
	}

	return nil
}
