package license_handler

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"
	"time"

	"github.com/exostellar/sdk-go/v2/core/auth"
	core_errors "github.com/exostellar/sdk-go/v2/core/errors"
	core_request "github.com/exostellar/sdk-go/v2/core/models/request"
	core_response "github.com/exostellar/sdk-go/v2/core/models/response"
	"github.com/exostellar/sdk-go/v2/core/models/types"
	"github.com/exostellar/sdk-go/v2/crypto_provider"
	"github.com/exostellar/sdk-go/v2/data_handler"
	"github.com/exostellar/sdk-go/v2/license_client"
	"github.com/exostellar/sdk-go/v2/license_manager"
	"github.com/exostellar/sdk-go/v2/logger"
)

// LicenseHandlerConfig holds the configuration required to create a new LicenseHandler instance.
type LicenseHandlerConfig struct {
	OAuth             bool
	ClientId          string
	ClientSecret      string
	CryptoProviderKey string
	ApiKey            string
	SharedKey         string
	ProductCode       string
	AuthData          auth.Auth
	Verbose           logger.VerboseLevel

	Manager *license_manager.LicenseManager // Optional custom LicenseManager instance.

	Storage data_handler.FileStorage // Optional custom storage backend.
}

// LicenseHandler wraps LicenseManager and Storage to provide high-level license management functionality.
type LicenseHandler struct {
	LicenseManager *license_manager.LicenseManager
	Storage        data_handler.FileStorage
}

// NewLicenseHandler creates a new LicenseHandler instance based on the provided configuration.
//
// If LicenseManager or Storage are not supplied, defaults will be initialized.
// Also sets up the logging system according to verbosity level.
//
// Returns:
// - *LicenseHandler: Configured handler instance.
// - error: If logger setup or LicenseManager creation fails.
func NewLicenseHandler(cfg LicenseHandlerConfig) (*LicenseHandler, error) {
	var lm *license_manager.LicenseManager
	var fs data_handler.FileStorage
	var err error

	var logVerbosity logger.VerboseLevel
	if cfg.Verbose == "" {
		logVerbosity = logger.NORMAL
	} else {
		logVerbosity = cfg.Verbose
	}
	err = logger.Setup(logVerbosity)
	if err != nil {
		return nil, core_errors.LoggerSetupFailed(string(debug.Stack()))
	}

	// Create or reuse LicenseManager
	if cfg.Manager != nil {
		lm = cfg.Manager
	} else {
		lm, err = license_manager.NewLicenseManager(
			license_manager.LicenseManagerBasicConfiguration{
				OAuth:        cfg.OAuth,
				ClientId:     cfg.ClientId,
				ClientSecret: cfg.ClientSecret,
				ApiKey:       cfg.ApiKey,
				SharedKey:    cfg.SharedKey,
				ProductCode:  cfg.ProductCode,
				AuthData:     cfg.AuthData,
			},
		)
		if err != nil {
			logger.Error(err, "initializing new license manager")
			return nil, err
		}
	}

	// Create or reuse Storage
	if cfg.Storage != nil {
		fs = cfg.Storage
	} else {
		cryptoProvider := crypto_provider.DefaultCryptoProvider{}
		if cfg.OAuth {
			cryptoProvider.SetKey(cfg.CryptoProviderKey)
		} else {
			cryptoProvider.SetKey(cfg.SharedKey)
		}

		fs = &data_handler.DefaultFileStorage{
			CryptoProvider: &cryptoProvider,
		}
	}

	return &LicenseHandler{
		LicenseManager: lm,
		Storage:        fs,
	}, nil
}

// LicenseHandlerOption defines a function signature for setting optional parameters on LicenseHandler.
type LicenseHandlerOption func(*LicenseHandler)

// WithStorage configures the LicenseHandler with a custom Storage backend.
//
// Usage:
//
//	NewLicenseHandler(..., WithStorage(myStorage))
func WithStorage(storage data_handler.FileStorage, opts ...data_handler.FileStorageOption) LicenseHandlerOption {
	return func(lh *LicenseHandler) {
		lh.Storage = storage
		for _, opt := range opts {
			opt(lh.Storage)
		}
	}
}

// WithLicenseManager configures the LicenseHandler with a custom LicenseManager.
//
// Usage:
//
//	NewLicenseHandler(..., WithLicenseManager(myLicenseManager))
func WithLicenseManager(lm *license_manager.LicenseManager, opts ...license_manager.ConfigurationOption) LicenseHandlerOption {
	return func(lh *LicenseHandler) {
		lh.LicenseManager = lm
		for _, opt := range opts {
			opt(lh.LicenseManager)
		}
	}
}

// SetLicenseManager sets or replaces the LicenseManager instance attached to the LicenseHandler.
func (lh *LicenseHandler) SetLicenseManager(manager *license_manager.LicenseManager) {
	lh.LicenseManager = manager
}

// ActivateLicense activates a license using credentials stored in the LicenseManager configuration.
// Also saves the updated license to local storage.
//
// Parameters:
// - ctx: Context for managing request lifecycle.
//
// Returns:
// - *types.LicenseData: Activated license information.
// - error: If activation or saving license fails.
func (lh *LicenseHandler) ActivateLicense(ctx context.Context) (*types.LicenseData, error) {
	ld, err := lh.LicenseManager.ActivateLicense(ctx)
	if err != nil {
		logger.Error(err, "license activation failed")
		return nil, SanitizeError(err)
	}

	err = lh.Storage.SaveLicense(ld)
	if err != nil {
		logger.Error(err, "license storage failed")
		return nil, SanitizeError(err)
	}

	return ld, nil
}

// DeactivateLicense deactivates the active license by calling LicenseManager.
// Optionally removes local license storage if removeLocalData is true.
//
// Parameters:
// - ctx: Context for managing request lifecycle.
// - removeLocalData: Whether to delete the stored license data after deactivation.
//
// Returns:
// - *types.LicenseData: Updated license data after deactivation.
// - error: If deactivation or local storage cleanup fails.
func (lh *LicenseHandler) DeactivateLicense(ctx context.Context, removeLocalData bool) (*types.LicenseData, error) {
	ld, err := lh.LicenseManager.DeactivateLicense(ctx, removeLocalData)
	if err != nil {
		logger.Error(err, "license deactivation failed")
		return nil, SanitizeError(err)
	}

	err = lh.Storage.SaveLicense(ld)
	if err != nil {
		logger.Error(err, "license storage failed")
		return nil, SanitizeError(err)
	}

	if removeLocalData {
		err = lh.Storage.ClearLocalLicenseData(lh.LicenseManager.LicenseClient.ProductCode)
		if err != nil {
			logger.Error(err, "failed to clear local storage")
			return nil, SanitizeError(err)
		}
	}

	return ld, nil
}

// CheckLicense verifies the validity of the license by communicating with the LicenseSpring API.
//
// This function:
//  1. Calls LicenseManager.CheckLicense, which:
//     a. Resets the grace period (if applicable).
//     b. Updates license status and floating information.
//     c. Saves the updated license data to local storage.
//  2. Saves the new license data via the configured Storage.
//
// Parameters:
// - ctx: Context for managing request lifecycle.
//
// Returns:
// - *types.LicenseData: Updated license data if successful.
// - error: An error if the check operation fails.
func (lh *LicenseHandler) CheckLicense(ctx context.Context) (*types.LicenseData, error) {
	ld, err := lh.LicenseManager.CheckLicense(ctx)
	if err != nil {
		logger.Error(err, "license check failed")
		return nil, SanitizeError(err)
	}

	err = lh.Storage.SaveLicense(ld)
	if err != nil {
		logger.Error(err, "license storage failed")
		return nil, SanitizeError(err)
	}

	return ld, nil
}

// ActivateLicenseOffline activates a license using an offline activation response file.
//
// It loads the guard file if configured, activates the license from the offline file, saves the new license,
// and removes the guard file after successful activation.
//
// Parameters:
// - offlineLicenseFilePath: Path to the offline license response file.
//
// Returns:
// - *types.LicenseData: Activated license data.
// - error: An error if activation fails.
func (lh *LicenseHandler) ActivateLicenseOffline(offlineLicenseFilePath string) (*types.LicenseData, error) {
	conf := lh.LicenseManager.LicenseClient.LicenseClientConfiguration

	// Load guard data if applicable
	activationData, err := lh.loadGuardFile(conf.EnableGuardFile, conf.SharedKey)
	if err != nil {
		logger.Error(err, "failed to load guard file")
		return nil, SanitizeError(err)
	}

	ld, err := lh.LicenseManager.ActivateLicenseOffline(offlineLicenseFilePath, activationData)
	if err != nil {
		logger.Error(err, "offline license activation failed")
		return nil, SanitizeError(err)
	}

	err = lh.Storage.SaveLicense(ld)
	if err != nil {
		logger.Error(err, "license storage failed")
		return nil, SanitizeError(err)
	}

	err = lh.removeGuardFile(lh.LicenseManager.LicenseData.ProductCode)
	if err != nil {
		logger.Error(err, "failed to remove guard file")
		return nil, SanitizeError(err)
	}

	return ld, nil
}

// loadGuardFile loads the guard file from storage if enabled.
//
// Parameters:
// - enabledGuardFile: Whether guard file validation is enabled.
// - password: Password for decrypting the guard file.
//
// Returns:
// - types.OfflineActivationData: Loaded guard data ready for offline activation.
// - error: An error if loading fails.
func (lh *LicenseHandler) loadGuardFile(enabledGuardFile bool, password string) (types.OfflineActivationData, error) {
	var data types.OfflineActivationData
	data.IsActivation = true
	data.UseGuard = enabledGuardFile

	if enabledGuardFile {
		guardData, err := lh.Storage.LoadGuardFile(lh.LicenseManager.LicenseData.ProductCode, password)
		if err != nil {
			return types.OfflineActivationData{}, err
		}
		data.OfflineActivationGuard = guardData
	}
	return data, nil
}

// removeGuardFile deletes the guard file from storage after offline activation completes.
//
// Returns:
// - error: An error if file removal fails.
func (lh *LicenseHandler) removeGuardFile(productCode string) error {
	guardPath, err := lh.Storage.OfflineGuardPath(productCode)
	if err != nil {
		return err
	}
	err = lh.Storage.RemoveFile(guardPath)
	if err != nil {
		return err
	}
	return nil
}

// CreateOfflineActivationFile generates a new offline activation request file.
//
// It calls LicenseManager to create the request, then saves the corresponding guard file if applicable.
//
// Parameters:
// - customFilePath: Optional path to save the offline activation request file.
//
// Returns:
// - types.OfflineActivationData: Generated activation request data.
// - string: Full path where the file was saved.
// - error: An error if file generation or guard saving fails.
func (lh *LicenseHandler) CreateOfflineActivationFile(customFilePath string) (types.OfflineActivationData, string, error) {
	data, path, err := lh.LicenseManager.CreateOfflineActivationFile(customFilePath)
	if err != nil {
		logger.Error(err, "offline license activation file creation failed")
		return data, path, SanitizeError(err)
	}

	data, err = lh.saveGuardFile(data)
	if err != nil {
		logger.Error(err, "failed to save guard file")
		return data, path, SanitizeError(err)
	}

	return data, path, nil
}

// saveGuardFile saves the guard file to storage if offline activation requires it.
//
// Parameters:
// - requestData: Offline activation request containing the guard information.
// - path: Path where the activation file is stored.
//
// Returns:
// - types.OfflineActivationData: Possibly updated activation request.
// - string: Path where activation file is stored.
// - error: An error if guard saving fails.
func (lh *LicenseHandler) saveGuardFile(requestData types.OfflineActivationData) (types.OfflineActivationData, error) {

	if requestData.IsActivation {
		err := lh.Storage.SaveGuardFile(lh.LicenseManager.LicenseData.ProductCode, requestData.OfflineActivationGuard)
		if err != nil {
			logger.Error(err, "failed to save guard file")
			return requestData, SanitizeError(err)
		}
	}
	return requestData, nil
}

// SyncConsumption synchronizes license usage consumption with the LicenseSpring server.
//
// This function:
//  1. Calls LicenseManager.SyncConsumption to synchronize usage and handle overages if needed.
//  2. Saves the updated license data locally.
//
// Parameters:
// - ctx: Context for managing request lifecycle.
// - requestOverage: Whether to request overage if consumption limit is exceeded.
// - maxOverages: Maximum number of allowed overages (if applicable).
//
// Returns:
// - *types.LicenseData: Updated license data after synchronization.
// - error: An error if synchronization or saving fails.
func (lh *LicenseHandler) SyncConsumption(ctx context.Context, requestOverage bool, maxOverages int) (*types.LicenseData, error) {
	ld, err := lh.LicenseManager.SyncConsumption(ctx, requestOverage, maxOverages)
	if err != nil {
		logger.Error(err, "license consumption sync failed")
		return nil, SanitizeError(err)
	}

	err = lh.Storage.SaveLicense(ld)
	if err != nil {
		logger.Error(err, "license storage failed")
		return nil, SanitizeError(err)
	}

	return ld, nil
}

// UpdateConsumption manually updates the local consumption value for the license.
//
// This function:
//  1. Calls LicenseManager.UpdateConsumption to apply the local consumption change.
//  2. Saves the updated license data to local storage.
//
// Parameters:
// - consumption: The number of consumptions to add locally.
//
// Returns:
// - *types.LicenseData: Updated license data after the local update.
// - error: An error if update or saving fails.
func (lh *LicenseHandler) UpdateConsumption(consumption int) (*types.LicenseData, error) {
	ld, err := lh.LicenseManager.UpdateConsumption(consumption)
	if err != nil {
		logger.Error(err, "license consumption update failed")
		return nil, SanitizeError(err)
	}

	err = lh.Storage.SaveLicense(ld)
	if err != nil {
		logger.Error(err, "license storage failed")
		return nil, SanitizeError(err)
	}

	return ld, nil
}

// ReleaseFloatingLicense releases a floating slot from a floating license.
//
// This function:
//  1. Calls LicenseManager.ReleaseFloatingLicense(), which:
//     a. Sends a request to the LicenseSpring API to release the floating slot.
//     b. If successful, locally updates the license data by revoking the floating slot.
//  2. Saves the updated license data to storage.
//
// Parameters:
// - ctx: Context for managing the request lifecycle.
//
// Returns:
// - *types.LicenseData: Updated license data after releasing the floating license.
// - error: An error if the release or saving the license fails.
func (lh *LicenseHandler) ReleaseFloatingLicense(ctx context.Context) (*types.LicenseData, error) {
	ld, err := lh.LicenseManager.ReleaseFloatingLicense(ctx)
	if err != nil {
		logger.Error(err, "license floating release failed")
		return ld, SanitizeError(err)
	}
	err = lh.Storage.SaveLicense(ld)
	if err != nil {
		logger.Error(err, "license storage failed")
		return nil, SanitizeError(err)
	}
	return ld, nil
}

// Borrow extends the validity period of a floating license by borrowing it.
//
// This function:
//  1. Calls LicenseManager.Borrow(), which:
//     a. Uses the specified `borrowed_until` time, or the maximum borrow period if nil.
//     b. Sends a borrow request to LicenseSpring API.
//     c. Updates local license data to reflect the borrow.
//  2. Saves the updated license data.
//
// Parameters:
// - ctx: Context for managing the request lifecycle.
// - borrowed_until: Desired expiration time for the borrowed license. If nil, maximum borrow time is used.
//
// Returns:
// - *types.LicenseData: Updated license data after borrowing.
// - error: An error if borrowing or saving the license fails.
func (lh *LicenseHandler) Borrow(ctx context.Context, borrowed_until *time.Time) (*types.LicenseData, error) {
	ld, err := lh.LicenseManager.Borrow(ctx, borrowed_until)
	if err != nil {
		logger.Error(err, "license floating borrow failed")
		return ld, SanitizeError(err)
	}
	err = lh.Storage.SaveLicense(ld)
	if err != nil {
		logger.Error(err, "license storage failed")
		return nil, SanitizeError(err)
	}
	return ld, nil
}

// BorrowHoursAndDays calculates a borrow expiration time based on hours and days, then performs a borrow.
//
// This function:
//  1. Calls LicenseManager.BorrowHoursAndDays(), which:
//     a. Converts the provided hours and days into a `time.Time` expiration.
//     b. Sends the borrow request.
//  2. Saves the updated license data.
//
// Parameters:
// - ctx: Context for managing the request lifecycle.
// - hours: Number of hours to borrow the license.
// - days: Number of days to borrow the license.
//
// Returns:
// - *types.LicenseData: Updated license data after borrowing.
// - error: An error if input is invalid, borrow fails, or saving fails.
func (lh *LicenseHandler) BorrowHoursAndDays(ctx context.Context, hours, days int) (*types.LicenseData, error) {
	ld, err := lh.LicenseManager.BorrowHoursAndDays(ctx, hours, days)
	if err != nil {
		logger.Error(err, "license floating borrow with hours and days failed")
		return ld, SanitizeError(err)
	}
	err = lh.Storage.SaveLicense(ld)
	if err != nil {
		logger.Error(err, "license storage failed")
		return nil, SanitizeError(err)
	}
	return ld, nil
}

// LocalCheck performs a local validation of the license without contacting LicenseSpring API.
//
// This function:
//  1. Calls LicenseManager.LocalCheck() to validate license fields locally (such as expiration, clock tampering, etc.).
//  2. Saves any updates to the license data to local storage.
//
// Parameters:
// - verifySignature: Whether to verify the signature of the locally stored license file.
//
// Returns:
// - *types.LicenseData: Updated local license data.
// - core_response.LocalCheckResponse: Struct containing detailed local check results.
// - error: An error if saving the updated license data fails.
func (lh *LicenseHandler) LocalCheck(verifySignature bool) (*types.LicenseData, core_response.LocalCheckResponse, error) {
	ld, resp := lh.LicenseManager.LocalCheck(verifySignature)
	err := lh.Storage.SaveLicense(ld)
	if err != nil {
		logger.Error(err, "license storage failed")
		return nil, core_response.LocalCheckResponse{}, SanitizeError(err)
	}
	return ld, resp, nil
}

// SendDeviceVariables sends device-related variables to the LicenseSpring API
// and updates the local license data accordingly.
//
// Parameters:
// - ctx: Context for managing the request lifecycle.
//
// Returns:
// - *types.LicenseData: Updated license data after sending device variables.
// - error: An error if sending or saving fails.
func (lh *LicenseHandler) SendDeviceVariables(ctx context.Context) (*types.LicenseData, error) {
	ld, err := lh.LicenseManager.SendDeviceVariables(ctx)
	if err != nil {
		logger.Error(err, "sending device variables failed")
		return nil, SanitizeError(err)
	}
	err = lh.Storage.SaveLicense(ld)
	if err != nil {
		logger.Error(err, "license storage failed")
		return nil, SanitizeError(err)
	}
	return ld, nil
}

// DeactivateOffline creates an offline deactivation request and updates the local license state.
//
// This function:
//  1. Calls LicenseManager.DeactivateOffline to generate a deactivation request file.
//  2. Saves the updated license data locally.
//
// Parameters:
// - customFilePath: Custom path to store the offline deactivation request file.
//
// Returns:
// - *types.LicenseData: Updated license data.
// - *types.OfflineActivationData: Deactivation request payload.
// - string: Path where the deactivation request file was stored.
// - error: An error if deactivation or saving fails.
func (lh *LicenseHandler) DeactivateOffline(customFilePath string) (*types.LicenseData, *types.OfflineActivationData, string, error) {
	ld, req, path, err := lh.LicenseManager.DeactivateOffline(customFilePath)
	if err != nil {
		logger.Error(err, "offline license deactivation failed")
		return ld, req, path, SanitizeError(err)
	}
	err = lh.Storage.SaveLicense(ld)
	if err != nil {
		logger.Error(err, "license storage failed")
		return nil, nil, "", SanitizeError(err)
	}
	return ld, req, path, nil
}

// OfflineUpdate updates the local license state using a new offline license file.
//
// This function:
//  1. Reads an offline license response file from disk.
//  2. Updates the local license data accordingly.
//
// Parameters:
// - path: Path to the offline license update file.
// - resetConsumption: Whether to reset consumption counters during the update.
//
// Returns:
// - *types.LicenseData: Updated license data.
// - error: An error if the update or saving fails.
func (lh *LicenseHandler) OfflineUpdate(path string, resetConsumption bool) (*types.LicenseData, error) {
	ld, err := lh.LicenseManager.OfflineUpdate(path, resetConsumption)
	if err != nil {
		logger.Error(err, "offline license update failed")
		return ld, SanitizeError(err)
	}
	err = lh.Storage.SaveLicense(ld)
	if err != nil {
		logger.Error(err, "license storage failed")
		return nil, SanitizeError(err)
	}
	return ld, nil
}

// SyncFeatureConsumption synchronizes consumption data for specified features
// with the LicenseSpring API and updates local license data.
//
// Parameters:
// - ctx: Context for managing the request lifecycle.
// - featureCodes: (Optional) Specific feature codes to sync. If none provided, all features are synced.
//
// Returns:
// - *types.LicenseData: Updated license data.
// - error: An error if syncing or saving fails.
func (lh *LicenseHandler) SyncFeatureConsumption(ctx context.Context, featureCodes ...string) (*types.LicenseData, error) {
	ld, err := lh.LicenseManager.SyncFeatureConsumption(ctx, featureCodes...)
	if err != nil {
		logger.Error(err, "license feature consumption sync failed")
		return ld, SanitizeError(err)
	}
	err = lh.Storage.SaveLicense(ld)
	if err != nil {
		logger.Error(err, "license storage failed")
		return nil, SanitizeError(err)
	}
	return ld, nil
}

// UpdateFeatureConsumption updates the local consumption count of a specific feature.
//
// Parameters:
// - featureCode: Code identifying the feature.
// - value: New consumption value to apply.
// - saveLicense: Whether to save the license data after updating.
//
// Returns:
// - *types.LicenseData: Updated license data.
// - error: An error if updating or saving fails.
func (lh *LicenseHandler) UpdateFeatureConsumption(featureCode string, value int, saveLicense bool) (*types.LicenseData, error) {
	ld, err := lh.LicenseManager.UpdateFeatureConsumption(featureCode, value, saveLicense)
	if err != nil {
		logger.Error(err, "license feature consumption update failed")
		return ld, SanitizeError(err)
	}
	if saveLicense {
		err = lh.Storage.SaveLicense(ld)
		if err != nil {
			logger.Error(err, "license storage failed")
			return nil, SanitizeError(err)
		}
	}
	return ld, nil
}

// CheckLicenseFeature checks the availability and status of a specific feature
// in the current license by communicating with the LicenseSpring API.
//
// Parameters:
// - ctx: Context for managing the request lifecycle.
// - featureCode: Code of the feature to check.
//
// Returns:
// - *types.LicenseData: Updated license data after feature check.
// - error: An error if the feature check or saving fails.
func (lh *LicenseHandler) CheckLicenseFeature(ctx context.Context, featureCode string) (*types.LicenseData, error) {
	ld, err := lh.LicenseManager.CheckLicenseFeature(ctx, featureCode)
	if err != nil {
		logger.Error(err, "license floating feature check failed")
		return ld, SanitizeError(err)
	}
	err = lh.Storage.SaveLicense(ld)
	if err != nil {
		logger.Error(err, "license storage failed")
		return nil, SanitizeError(err)
	}
	return ld, nil
}

// ReleaseFloatingLicenseFeature releases a floating slot for a specific feature
// associated with the current license.
//
// Parameters:
// - ctx: Context for managing the request lifecycle.
// - featureCode: Code of the feature to release.
//
// Returns:
// - *types.LicenseData: Updated license data after feature release.
// - error: An error if the feature release or saving fails.
func (lh *LicenseHandler) ReleaseFloatingLicenseFeature(ctx context.Context, featureCode string) (*types.LicenseData, error) {
	ld, err := lh.LicenseManager.ReleaseFloatingLicenseFeature(ctx, featureCode)
	if err != nil {
		logger.Error(err, "license floating feature release failed")
		return ld, SanitizeError(err)
	}
	err = lh.Storage.SaveLicense(ld)
	if err != nil {
		logger.Error(err, "license storage failed")
		return nil, SanitizeError(err)
	}
	return ld, nil
}

// GetCurrentLicense loads the currently stored license file associated with the
// product code configured inside LicenseManager, and sets it into memory.
//
// This function is useful for reloading the license into memory upon application restart
// or when local data recovery is needed.
//
// Returns:
// - *types.LicenseData: Loaded license data.
// - error: An error if loading the license file fails.
func (lh *LicenseHandler) GetCurrentLicense() (*types.LicenseData, error) {
	productCode := lh.LicenseManager.LicenseClient.LicenseClientConfiguration.ProductCode

	lcs_file, err := lh.Storage.LoadLicense(productCode)
	if err != nil {
		logger.Error(err, "failed to load license")
		return nil, SanitizeError(err)
	}
	lh.LicenseManager.LicenseData = lcs_file.LicenseData

	return lh.LicenseManager.LicenseData, nil
}

// --- Air Gap Activation ---

// GetAirGapActivationCode generates an activation code for air-gapped environments
// based on the provided initialization code and license key.
//
// This function also saves the activation guard file for later validation.
//
// Parameters:
// - initializationCode: Code obtained from an airgap initialization process.
// - licenseKey: License key used for activation.
//
// Returns:
// - string: Generated activation code.
// - error: An error if generating the code or saving the guard file fails.
func (lh *LicenseHandler) GetAirGapActivationCode(initializationCode, licenseKey string) (string, error) {
	activation_code, guard, err := lh.LicenseManager.GetAirGapActivationCode(initializationCode, licenseKey)
	if err != nil {
		logger.Error(err, "failed to get airgap activation code")
		return "", SanitizeError(err)
	}
	err = lh.Storage.SaveGuardFile(lh.LicenseManager.LicenseData.ProductCode, guard)
	if err != nil {
		logger.Error(err, "license storage failed")
		return "", SanitizeError(err)
	}
	return activation_code, nil
}

// ActivateAirGapLicense activates an air-gapped license using a confirmation code and a policy file or directory.
//
// This function:
//  1. Loads the offline activation guard file (if enabled).
//  2. If the policy path points to a file, it tries to activate the license using that file.
//  3. If the policy path points to a directory, it iterates over all files and tries to activate using each file until success.
//  4. On successful activation, it saves the updated license locally.
//  5. Removes the guard file after activation.
//
// Parameters:
// - confirmationCode: The confirmation code obtained from the LicenseSpring server.
// - policyPath: Path to a single policy file or a directory containing policy files.
// - licenseKey: License key associated with the license.
// - policyId: ID of the license policy.
//
// Returns:
// - *types.LicenseData: The activated license data if successful.
// - error: An error if activation or any related operation fails.
func (lh *LicenseHandler) ActivateAirGapLicense(confimationCode, policyPath, licenseKey, policyId string) (*types.LicenseData, error) {

	info, err := os.Stat(policyPath)
	if err != nil {
		wrapped_err := core_errors.LoadFileFailed(err, string(debug.Stack()))
		logger.Error(wrapped_err, "failed to load airgap policy file")
		return nil, SanitizeError(err)
	}
	s := lh.Storage

	conf := lh.LicenseManager.LicenseClient.LicenseClientConfiguration

	// Load offline activation response
	activationData, err := lh.loadGuardFile(conf.EnableGuardFile, conf.SharedKey)
	if err != nil {
		logger.Error(err, "failed to load guard file")
		return nil, SanitizeError(err)
	}

	var ld *types.LicenseData

	// If it's a file
	if !info.IsDir() {
		ld, err = lh.LicenseManager.ActivateAirGapLicense(confimationCode, policyPath, licenseKey, policyId, activationData)
		if err != nil {
			logger.Error(err, fmt.Sprintf("failed to activate airgap license using policy file %s", policyPath))
			return ld, SanitizeError(err)
		}
		err = s.SaveLicense(ld)
		if err != nil {
			logger.Error(err, "license storage failed")
			return nil, SanitizeError(err)
		}

		return ld, nil
	} else {
		entries, err := os.ReadDir(policyPath)
		if err != nil {
			logger.Error(err, "failed to read airgap directory")
			return nil, SanitizeError(err)
		}

		for _, entry := range entries {
			if entry.IsDir() {
				continue // skip subdirectories
			}
			filePath := filepath.Join(policyPath, entry.Name())
			ld, err = lh.LicenseManager.ActivateAirGapLicense(confimationCode, filePath, licenseKey, policyId, activationData)

			// successfully activated at least one license. Time to break the loop
			if err == nil {
				err = s.SaveLicense(ld)
				if err != nil {
					logger.Error(err, "license storage failed")
					return nil, SanitizeError(err)
				}
				break
			}

		}
		if err != nil {
			logger.Error(err, fmt.Sprintf("failed to activate an airgap license using any policy file in %s", policyPath))
			return nil, SanitizeError(err)
		}
	}

	err = lh.removeGuardFile(ld.ProductCode)
	if err != nil {
		logger.Error(err, "failed to remove guard file")
		return nil, SanitizeError(err)
	}
	return ld, nil
}

// GetLicenseUsers retrieves the list of license users associated with a specific customer account.
//
// This function:
//  1. Calls the LicenseManager's GetLicenseUsers method to fetch the users from the LicenseSpring server.
//  2. Returns the retrieved user list.
//
// Parameters:
// - ctx: Context for managing the request lifecycle.
// - customer: The customer information used to query associated license users.
//
// Returns:
// - *license_client.CustomerLicenseUsersResponse: List of license users if successful.
// - error: An error if the operation fails.
func (lh *LicenseHandler) GetLicenseUsers(ctx context.Context, customer types.Customer) (*license_client.CustomerLicenseUsersResponse, error) {
	ur, err := lh.LicenseManager.GetLicenseUsers(ctx, customer)
	if err != nil {
		logger.Error(err, "get license users failed")
		return nil, SanitizeError(err)
	}
	return ur, nil
}

// GetDeviceVariables retrieves device variables associated with the active license.
//
// This function:
//  1. Calls the LicenseManager's GetDeviceVariables method, optionally fetching the latest values from the LicenseSpring API.
//  2. Updates and saves the license data to local storage.
//
// Parameters:
// - ctx: Context for managing the request lifecycle.
// - getFromBackend: If true, fetches the latest device variables from the server; if false, uses local data.
//
// Returns:
// - []types.DeviceVariable: A slice containing the device variables.
// - error: An error if retrieval or storage fails.
func (lh *LicenseHandler) GetDeviceVariables(ctx context.Context, getFromBackend bool) ([]types.DeviceVariable, error) {
	vars, ld, err := lh.LicenseManager.GetDeviceVariables(ctx, getFromBackend)
	if err != nil {
		logger.Error(err, "getting device variables failed")
		return nil, SanitizeError(err)
	}
	s := lh.Storage
	err = s.SaveLicense(ld)
	if err != nil {
		logger.Error(err, "license storage failed")
		return nil, SanitizeError(err)
	}
	return vars, nil
}

// SendDeviceData uploads custom device variables to the LicenseSpring server.
//
// This function:
//  1. Calls the LicenseManager's SendDeviceData method to send the provided custom fields to the backend.
//  2. Updates and saves the license data to local storage.
//
// Parameters:
// - ctx: Context for managing the request lifecycle.
// - customFields: A slice of custom fields to be sent along with the license.
//
// Returns:
// - error: An error if sending the data or saving the license fails.
func (lh *LicenseHandler) SendDeviceData(ctx context.Context, customFields []core_request.CustomFields) error {
	ld, err := lh.LicenseManager.SendDeviceData(ctx, customFields)
	if err != nil {
		logger.Error(err, "sending device variables failed")
		return SanitizeError(err)
	}
	s := lh.Storage
	err = s.SaveLicense(ld)
	if err != nil {
		logger.Error(err, "license storage failed")
		return SanitizeError(err)
	}
	return nil
}

// GetProductDetails retrieves the product details associated with the license.
// It supports including the latest version info and verifying the license signature.
//
// Parameters:
// - ctx: Context for managing request lifecycle.
// - includeLatestVersion: Whether to include the latest available version info.
// - veryfSignature: Whether to verify the signature of the product details.
//
// Returns:
// - *core_response.ProductDetails: Product details object.
// - error: An error if the request fails.
func (lh *LicenseHandler) GetProductDetails(ctx context.Context, includeLatestVersion, veryfSignature bool) (*core_response.ProductDetails, error) {
	d, err := lh.LicenseManager.GetProductDetails(ctx, includeLatestVersion, veryfSignature)
	if err != nil {
		logger.Error(err, "failed to get product details")
		return nil, SanitizeError(err)
	}
	return d, nil
}

// GetInstallationFile retrieves an installation file based on version and optional filters.
//
// Parameters:
// - ctx: Context for managing request lifecycle.
// - version: Specific version of the installation file to retrieve.
// - filter: Additional filtering options.
//
// Returns:
// - *core_response.InstallationFileResponse: Installation file details.
// - error: An error if retrieval fails.
func (lh *LicenseHandler) GetInstallationFile(ctx context.Context, version string, filter core_request.InstallationFileFilter) (*core_response.InstallationFileResponse, error) {
	d, err := lh.LicenseManager.GetInstallationFile(ctx, version, filter)
	if err != nil {
		logger.Error(err, "failed to get installation file")
		return nil, SanitizeError(err)
	}
	return d, nil
}

// GetSSOUrl generates a Single Sign-On (SSO) URL for the given customer account.
//
// Parameters:
// - ctx: Context for managing request lifecycle.
// - customerAccount: Customer account identifier.
// - useAuthCode: Whether to use authorization code flow.
//
// Returns:
// - *license_client.SSOUrlResponse: SSO URL details.
// - error: An error if generation fails.
func (lh *LicenseHandler) GetSSOUrl(ctx context.Context, customerAccount string, useAuthCode bool) (*license_client.SSOUrlResponse, error) {
	s, err := lh.LicenseManager.GetSSOUrl(ctx, customerAccount, useAuthCode)
	if err != nil {
		logger.Error(err, "failed to get SSO URL")
		return nil, SanitizeError(err)
	}
	return s, nil
}

// GetTrialKey requests a trial license key for a given customer and license policy.
//
// Parameters:
// - customer: Customer object containing customer details.
// - licensePolicy: License policy ID or name.
//
// Returns:
// - *auth.Auth: Authorization data containing trial key credentials.
// - error: An error if the request fails.
func (lh *LicenseHandler) GetTrialKey(customer types.Customer, licensePolicy string) (*auth.Auth, error) {
	auth, err := lh.LicenseManager.GetTrialKey(customer, licensePolicy)
	if err != nil {
		logger.Error(err, "failed to get trial key")
		return nil, SanitizeError(err)
	}
	return auth, nil
}

// GetTrialKeyByEmail requests a trial license key for a user based on email and license policy.
//
// Parameters:
// - email: User's email address.
// - licensePolicy: License policy ID or name.
//
// Returns:
// - *auth.Auth: Authorization data containing trial key credentials.
// - error: An error if the request fails.
func (lh *LicenseHandler) GetTrialKeyByEmail(email string, licensePolicy string) (*auth.Auth, error) {
	auth, err := lh.LicenseManager.GetTrialKeyByEmail(email, licensePolicy)
	if err != nil {
		logger.Error(err, "failed to get trial key by email")
		return nil, SanitizeError(err)
	}
	return auth, nil
}

// GetVersionList retrieves a list of available product versions.
//
// Parameters:
// - ctx: Context for managing request lifecycle.
// - filter: Optional filters to apply to the version list.
//
// Returns:
// - *[]core_response.Version: Slice of product versions.
// - error: An error if the request fails.
func (lh *LicenseHandler) GetVersionList(ctx context.Context, filter core_request.InstallationFileFilter) (*[]core_response.Version, error) {
	v, err := lh.LicenseManager.GetVersionList(ctx, filter)
	if err != nil {
		logger.Error(err, "failed to get versions list")
		return nil, SanitizeError(err)
	}
	return v, nil
}

// ChangePassword updates the password for the current license user.
//
// Parameters:
// - ctx: Context for managing request lifecycle.
// - newPassword: New password string.
//
// Returns:
// - error: An error if the password change fails.
func (lh *LicenseHandler) ChangePassword(ctx context.Context, newPassword string) error {
	err := lh.LicenseManager.ChangePassword(ctx, newPassword)
	if err != nil {
		logger.Error(err, "failed to change password")
		return SanitizeError(err)
	}
	return nil
}

// SanitizeError trims internal error information before returning errors to external callers.
// It preserves only safe fields like Status, Code, and Message.
func SanitizeError(e error) error {
	if err, ok := e.(*core_errors.Error); ok {
		e_sanitizer := core_errors.Error{
			Status:  err.Status,
			Code:    err.Code,
			Message: err.Message,
		}
		return &e_sanitizer
	}
	return e
}
