package license_handler

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"
	"time"

	"gitlab.com/l3178/sdk-go/core/auth"
	core_errors "gitlab.com/l3178/sdk-go/core/errors"
	core_request "gitlab.com/l3178/sdk-go/core/models/request"
	core_response "gitlab.com/l3178/sdk-go/core/models/response"
	"gitlab.com/l3178/sdk-go/core/models/types"
	"gitlab.com/l3178/sdk-go/crypto_provider"
	"gitlab.com/l3178/sdk-go/data_handler"
	"gitlab.com/l3178/sdk-go/license_client"
	"gitlab.com/l3178/sdk-go/license_manager"
	"gitlab.com/l3178/sdk-go/logger"
)

type LicenseHandlerConfig struct {
	OAuth             bool
	ClientId          string
	ClientSecret      string
	CryptoProviderKey string
	ApiKey            string
	SharedKey         string
	ProductCode       string
	AuthData          auth.Auth

	Manager *license_manager.LicenseManager // optional

	Storage data_handler.FileStorage // optional
}

type LicenseHandler struct {
	LicenseManager *license_manager.LicenseManager
	Storage        data_handler.FileStorage
}

func NewLicenseHandler(cfg LicenseHandlerConfig) (*LicenseHandler, error) {
	var lm *license_manager.LicenseManager
	var err error

	// If no LicenseManager was passed, create one using config values
	if cfg.Manager != nil {
		lm = cfg.Manager
	} else {
		if cfg.OAuth {
			lm, err = license_manager.NewLicenseManagerOAuth(
				cfg.ClientId,
				cfg.ClientSecret,
				cfg.ProductCode,
				cfg.AuthData,
			)
			if err != nil {
				return nil, fmt.Errorf("failed to create LicenseManager: %w", err)
			}
		} else {
			lm, err = license_manager.NewLicenseManager(
				cfg.ApiKey,
				cfg.SharedKey,
				cfg.ProductCode,
				cfg.AuthData,
			)
			if err != nil {
				return nil, fmt.Errorf("failed to create LicenseManager: %w", err)
			}
		}
	}

	// Use provided storage, or default to file storage using the manager’s crypto provider
	if cfg.Storage != nil {
		return &LicenseHandler{
			LicenseManager: lm,
			Storage:        cfg.Storage,
		}, nil
	} else {
		cryptoProvider := crypto_provider.DefaultCryptoProvider{}
		if cfg.OAuth {
			cryptoProvider.SetKey(cfg.CryptoProviderKey)
		} else {
			cryptoProvider.SetKey(cfg.SharedKey)
		}

		lh := &LicenseHandler{
			LicenseManager: lm,
		}
		lh.Storage = data_handler.DefaultFileStorage{
			CryptoProvider: &cryptoProvider,
		}

		return lh, nil

	}

}

// func NewLicenseHandler(apiKey, sharedKey, productCode string, authData auth.Auth, opts ...LicenseHandlerOption) (*LicenseHandler, error) {
// 	lh := LicenseHandler{}

// 	for _, option := range opts {
// 		option(&lh)
// 	}

// 	if lh.LicenseManager == nil {
// 		licenseManager, err := license_manager.NewLicenseManager(apiKey, sharedKey, productCode, authData)
// 		if err != nil {
// 			return nil, err
// 		}
// 		lh.LicenseManager = licenseManager
// 	}

// 	lh.LicenseManager.LicenseClient = license_client.NewLicenseClient(lh.LicenseManager.LicenseClient.LicenseClientConfiguration)

// 	if lh.Storage == nil {
// 		cryptoProvider := crypto_provider.DefaultCryptoProvider{}
// 		cryptoProvider.SetKey(sharedKey)

// 		lh.Storage = &data_handler.DefaultFileStorage{}
// 		lh.Storage.SetCryptoProvider(&cryptoProvider)
// 	}

// 	return &lh, nil
// }

type LicenseHandlerOption func(*LicenseHandler)

func WithStorage(storage data_handler.FileStorage, opts ...data_handler.FileStorageOption) LicenseHandlerOption {
	return func(lh *LicenseHandler) {
		lh.Storage = storage
		for _, opt := range opts {
			opt(lh.Storage)
		}
	}
}

func WithLicenseManager(lm *license_manager.LicenseManager, opts ...license_manager.ConfigurationOption) LicenseHandlerOption {
	return func(lh *LicenseHandler) {
		lh.LicenseManager = lm
		for _, opt := range opts {
			opt(lh.LicenseManager)
		}
	}
}

func (lh *LicenseHandler) SetLicenseManager(manager *license_manager.LicenseManager) {
	lh.LicenseManager = manager
}

// ActivateLicense activates a license using the credentials stored in the LicenseManager configuration.
// These credentials must be set up before calling this function.
//
// This function:
// 1. Calls ActivateLicense in LicenseManger and gets the response LicenseData
// 5. Saves the updated license information to the local license file.
//
// Parameters:
// - ctx: Context for managing request lifecycle.
//
// Returns:
// - *types.LicenseData: The activated license data if successful.
// - error: An error if activation fails.
func (lh *LicenseHandler) ActivateLicense(ctx context.Context) (*types.LicenseData, error) {
	ld, err := lh.LicenseManager.ActivateLicense(ctx)
	if err != nil {
		logger.Error(err, "license activation failed")
		return nil, SanitizeError(err)
	}
	s := lh.Storage
	err = s.SaveLicense(ld)
	if err != nil {
		logger.Error(err, "license storage failed")
		return nil, SanitizeError(err)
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
func (lh *LicenseHandler) DeactivateLicense(ctx context.Context, removeLocalData bool) (*types.LicenseData, error) {

	ld, err := lh.LicenseManager.DeactivateLicense(ctx, removeLocalData)
	if err != nil {
		logger.Error(err, "license deactivation failed")
		return nil, SanitizeError(err)
	}

	s := lh.Storage
	err = s.SaveLicense(ld)
	if err != nil {
		logger.Error(err, "license storage failed")
		return nil, SanitizeError(err)
	}

	// Remove local license data if requested
	if removeLocalData {
		err = s.ClearLocalLicenseData(lh.LicenseManager.LicenseClient.ProductCode)
		if err != nil {
			logger.Error(err, "failed to clear local storage")
			return nil, SanitizeError(err)
		}
	}

	return ld, nil
}

// CheckLicense verifies the validity of the license by communicating with the LicenseSpring API.
// It first synchronizes usage consumption with the server, then sends a license validation request.
//
// This function:
//  1. Calls the LicenseManger.CheckLicense which
//     a. Resets the grace period (if applicable).
//     b. Updates the license status.
//     c. Updates the floating license status.
//     d. Saves the updated license data to local storage.
//  2. Stores the new license data.
//
// Parameters:
// - ctx: Context for managing request lifecycle.
//
// Returns:
// - *types.LicenseData: Updated license data if successful.
// - error: An error if the check fails.
func (lh *LicenseHandler) CheckLicense(ctx context.Context) (*types.LicenseData, error) {
	ld, err := lh.LicenseManager.CheckLicense(ctx)
	if err != nil {
		logger.Error(err, "license check failed")
		return nil, SanitizeError(err)
	}
	s := lh.Storage
	err = s.SaveLicense(ld)
	if err != nil {
		logger.Error(err, "license storage failed")
		return nil, SanitizeError(err)
	}

	return ld, nil
}

func (lh *LicenseHandler) ActivateLicenseOffline(offlineLicenseFilePath string) (*types.LicenseData, error) {

	conf := lh.LicenseManager.LicenseClient.LicenseClientConfiguration

	// Load offline activation response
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

	s := lh.Storage
	err = s.SaveLicense(ld)
	if err != nil {
		logger.Error(err, "license storage failed")
		return nil, SanitizeError(err)
	}

	err = lh.removeGuardFile()
	if err != nil {
		logger.Error(err, "failed to remove guard file")
		return nil, SanitizeError(err)
	}

	return ld, nil
}

func (lh *LicenseHandler) loadGuardFile(enabledGuardFile bool, password string) (types.OfflineActivationData, error) {

	var data types.OfflineActivationData
	data.IsActivation = true

	data.UseGuard = enabledGuardFile

	if enabledGuardFile {
		s := lh.Storage
		guard_data, err := s.LoadGuardFile(password)
		if err != nil {
			return types.OfflineActivationData{}, err
		}

		data.OfflineActivationGuard = guard_data

	}
	return data, nil
}

func (lh *LicenseHandler) removeGuardFile() error {
	s := lh.Storage
	guard_path, err := s.OfflineGuardPath()
	if err != nil {
		return err
	}
	err = s.RemoveFile(guard_path)
	if err != nil {
		return err
	}

	return nil
}

func (lh *LicenseHandler) CreateOfflineActivationFile(customFilePath string) (types.OfflineActivationData, string, error) {

	data, path, err := lh.LicenseManager.CreateOfflineActivationFile(customFilePath)
	if err != nil {
		logger.Error(err, "offline license activation file creation failed")
		return data, path, SanitizeError(err)
	}
	data, path, err = lh.saveGuardFile(data, path)

	if err != nil {
		logger.Error(err, "failed to save guard file")
		return data, path, SanitizeError(err)
	}

	return data, path, nil

}

func (lh *LicenseHandler) saveGuardFile(requestData types.OfflineActivationData, path string) (types.OfflineActivationData, string, error) {

	if requestData.IsActivation {
		s := lh.Storage
		err := s.SaveGuardFile(requestData.OfflineActivationGuard)
		if err != nil {
			logger.Error(err, "failed to save guard file")
			return requestData, path, SanitizeError(err)
		}
	}
	return requestData, path, nil

}

func (lh *LicenseHandler) SyncConsumption(ctx context.Context, requestOverage bool, maxOverages int) (*types.LicenseData, error) {
	ld, err := lh.LicenseManager.SyncConsumption(ctx, requestOverage, maxOverages)
	if err != nil {
		logger.Error(err, "license consumption sync failed")
		return nil, SanitizeError(err)
	}
	s := lh.Storage
	err = s.SaveLicense(ld)
	if err != nil {
		logger.Error(err, "license storage failed")
		return nil, SanitizeError(err)
	}
	return ld, nil
}

func (lh *LicenseHandler) UpdateConsumption(consumption int) (*types.LicenseData, error) {
	ld, err := lh.LicenseManager.UpdateConsumption(consumption)
	if err != nil {
		logger.Error(err, "license consumption update failed")
		return nil, SanitizeError(err)
	}
	s := lh.Storage
	err = s.SaveLicense(ld)
	if err != nil {
		logger.Error(err, "license storage failed")
		return nil, SanitizeError(err)
	}
	return ld, nil
}

// ReleaseFloatingLicense is used to release a floating slot from a floating license.
// This function:
//  1. Calls the licenseManager's ReleaseFloatingLicense() which:
//     a. Sends a request to the LicenseSpring API's floating release endpoint.
//     b. If the release is successful, the function manually revokes the floating license locally by decrementing
//  2. Stores the license data
//
// Parameters:
// - ctx: Context for managing the request lifecycle.
//
// Returns:
// - error: An error if the release request or local license update fails.
func (lh *LicenseHandler) ReleaseFloatingLicense(ctx context.Context) (*types.LicenseData, error) {
	ld, err := lh.LicenseManager.ReleaseFloatingLicense(ctx)
	if err != nil {
		logger.Error(err, "license floating release failed")
		return ld, SanitizeError(err)
	}
	s := lh.Storage
	err = s.SaveLicense(ld)
	if err != nil {
		logger.Error(err, "license storage failed")
		return nil, SanitizeError(err)
	}
	return ld, nil
}

// Borrow requests an extension of a floating license's validity period and updates the local license file.
//
// This function:
//  1. Calls license Manager's Borrow which:
//     a. If `borrowed_until` is nil, sets the borrow time to the maximum allowed borrow duration.
//     b. Sends a borrow request to the LicenseSpring API with the specified `borrowed_until` time.
//     c. Updates the local license data with the new floating period and marks the license as borrowed.
//  2. Saves the updated license data.
//
// Parameters:
// - ctx: Context for managing the request lifecycle.
// - borrowed_until: The time until which the license should be borrowed. If nil, the maximum borrow duration is used.
//
// Returns:
// - error: An error if validation, API request, or saving the license fails.
func (lh *LicenseHandler) Borrow(ctx context.Context, borrowed_until *time.Time) (*types.LicenseData, error) {
	ld, err := lh.LicenseManager.Borrow(ctx, borrowed_until)
	if err != nil {
		logger.Error(err, "license floating borrow failed")
		return ld, SanitizeError(err)
	}
	s := lh.Storage
	err = s.SaveLicense(ld)
	if err != nil {
		logger.Error(err, "license storage failed")
		return nil, SanitizeError(err)
	}
	return ld, nil
}

// BorrowHoursAndDays calculates a borrow expiration time based on the provided hours and days, then calls `Borrow`.
//
// This function:
//  1. Calls license Manager's BorrowHoursAndDays which:
//     a. Converts the provided hours and days into a valid `time.Time` value representing the borrow expiration.
//     b. Calls the `Borrow` function with the calculated expiration time.
//  2. Saves the updated license data.
//
// Parameters:
// - ctx: Context for managing the request lifecycle.
// - hours: Number of hours to borrow the license.
// - days: Number of days to borrow the license.
//
// Returns:
// - error: An error if the input values are invalid or if the `Borrow` function fails.
func (lh *LicenseHandler) BorrowHoursAndDays(ctx context.Context, hours, days int) (*types.LicenseData, error) {
	ld, err := lh.LicenseManager.BorrowHoursAndDays(ctx, hours, days)
	if err != nil {
		logger.Error(err, "license floating borrow with hours and days failed")
		return ld, SanitizeError(err)
	}
	s := lh.Storage
	err = s.SaveLicense(ld)
	if err != nil {
		logger.Error(err, "license storage failed")
		return nil, SanitizeError(err)
	}
	return ld, nil
}

// LocalCheck validates various criteria in the current license data and returns a struct
// containing the results of each check as individual fields.
// it calls the licenseManger.LocalCheck and then stores the resutl into the storage.
func (lh *LicenseHandler) LocalCheck(verifySignature bool) (*types.LicenseData, core_response.LocalCheckResponse, error) {
	ld, resp := lh.LicenseManager.LocalCheck(verifySignature)
	s := lh.Storage
	err := s.SaveLicense(ld)
	if err != nil {
		logger.Error(err, "license storage failed")
		return nil, core_response.LocalCheckResponse{}, SanitizeError(err)
	}
	return ld, resp, nil
}

func (lh *LicenseHandler) SendDeviceVariables(ctx context.Context) (*types.LicenseData, error) {
	ld, err := lh.LicenseManager.SendDeviceVariables(ctx)
	if err != nil {
		logger.Error(err, "sending device variables failed")
		return nil, SanitizeError(err)
	}
	s := lh.Storage
	err = s.SaveLicense(ld)
	if err != nil {
		logger.Error(err, "license storage failed")
		return nil, SanitizeError(err)
	}
	return ld, nil
}

func (lh *LicenseHandler) DeactivateOffline(customFilePath string) (*types.LicenseData, *types.OfflineActivationData, string, error) {
	ld, req, path, err := lh.LicenseManager.DeactivateOffline(customFilePath)
	if err != nil {
		logger.Error(err, "offline license deactivation failed")
		return ld, req, path, SanitizeError(err)
	}
	s := lh.Storage
	err = s.SaveLicense(ld)
	if err != nil {
		logger.Error(err, "license storage failed")
		return nil, nil, "", SanitizeError(err)
	}
	return ld, req, path, nil
}

func (lh *LicenseHandler) OfflineUpdate(path string, resetConsumption bool) (*types.LicenseData, error) {
	ld, err := lh.LicenseManager.OfflineUpdate(path, resetConsumption)
	if err != nil {
		logger.Error(err, "offline license update failed")
		return ld, SanitizeError(err)
	}
	s := lh.Storage
	err = s.SaveLicense(ld)
	if err != nil {
		logger.Error(err, "license storage failed")
		return nil, SanitizeError(err)
	}
	return ld, nil
}

func (lh *LicenseHandler) SyncFeatureConsumption(ctx context.Context, featureCodes ...string) (*types.LicenseData, error) {
	ld, err := lh.LicenseManager.SyncFeatureConsumption(ctx, featureCodes...)
	if err != nil {
		logger.Error(err, "license feture consumption sync failed")
		return ld, SanitizeError(err)
	}
	s := lh.Storage
	err = s.SaveLicense(ld)
	if err != nil {
		logger.Error(err, "license storage failed")
		return nil, SanitizeError(err)
	}
	return ld, nil
}

func (lh *LicenseHandler) UpdateFeatureConsumption(featureCode string, value int, saveLicense bool) (*types.LicenseData, error) {
	ld, err := lh.LicenseManager.UpdateFeatureConsumption(featureCode, value, saveLicense)
	if err != nil {
		logger.Error(err, "license feture consumption update failed")
		return ld, SanitizeError(err)
	}
	if saveLicense {
		s := lh.Storage
		err = s.SaveLicense(ld)
		if err != nil {
			logger.Error(err, "license storage failed")
			return nil, SanitizeError(err)
		}
	}
	return ld, nil
}

func (lh *LicenseHandler) CheckLicenseFeature(ctx context.Context, featureCode string) (*types.LicenseData, error) {
	ld, err := lh.LicenseManager.CheckLicenseFeature(ctx, featureCode)
	if err != nil {
		logger.Error(err, "license floating feature check failed")
		return ld, SanitizeError(err)
	}
	s := lh.Storage
	err = s.SaveLicense(ld)
	if err != nil {
		logger.Error(err, "license storage failed")
		return nil, SanitizeError(err)
	}
	return ld, nil

}

func (lh *LicenseHandler) ReleaseFloatingLicenseFeature(ctx context.Context, featureCode string) (*types.LicenseData, error) {
	ld, err := lh.LicenseManager.ReleaseFloatingLicenseFeature(ctx, featureCode)
	if err != nil {
		logger.Error(err, "license floating feature release failed")
		return ld, SanitizeError(err)
	}
	s := lh.Storage
	err = s.SaveLicense(ld)
	if err != nil {
		logger.Error(err, "license storage failed")
		return nil, SanitizeError(err)
	}
	return ld, nil
}

// GetCurrentLicense uses the storage object in licenseHandler to load the license whose product code is inside
// licenseManger's configuration data, and is stored in the storage. So, in this function, we get the location
// associated to that license and then, load it into the memory and licenseHandler and continue working.
// this funciton can be used to load the license into the memory upon restarting the application.
func (lh *LicenseHandler) GetCurrentLicense() (*types.LicenseData, error) {
	productCode := lh.LicenseManager.LicenseClient.LicenseClientConfiguration.ProductCode

	s := lh.Storage
	lcs_file, err := s.LoadLicense(productCode)
	if err != nil {
		logger.Error(err, "failed to load license")
		return nil, SanitizeError(err)
	}
	lh.LicenseManager.LicenseData = lcs_file.LicenseData

	return lh.LicenseManager.LicenseData, nil
}

// --- air gap --- //

// GetAirGapActivationCode
func (lh *LicenseHandler) GetAirGapActivationCode(initializationCode, licenseKey string) (string, error) {
	activation_code, guard, err := lh.LicenseManager.GetAirGapActivationCode(initializationCode, licenseKey)
	if err != nil {
		logger.Error(err, "failed to get airgap activation code")
		return "", SanitizeError(err)
	}
	s := lh.Storage
	err = s.SaveGuardFile(guard)
	if err != nil {
		logger.Error(err, "license storage failed")
		return "", SanitizeError(err)
	}
	return activation_code, nil
}

// ActivateAirGapLicense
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

	err = lh.removeGuardFile()
	if err != nil {
		logger.Error(err, "failed to remove guard file")
		return nil, SanitizeError(err)
	}
	return ld, nil
}

func (lh *LicenseHandler) GetLicenseUsers(ctx context.Context, customer types.Customer) (*license_client.CustomerLicenseUsersResponse, error) {
	ur, err := lh.LicenseManager.GetLicenseUsers(ctx, customer)
	if err != nil {
		logger.Error(err, "get license users failed")
		return nil, SanitizeError(err)
	}
	return ur, nil
}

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

func (lh *LicenseHandler) GetProductDetails(ctx context.Context, includeLatestVersion, veryfSignature bool) (*core_response.ProductDetails, error) {
	d, err := lh.LicenseManager.GetProductDetails(ctx, includeLatestVersion, veryfSignature)
	if err != nil {
		logger.Error(err, "failed to get product tetails")
		return nil, SanitizeError(err)
	}
	return d, nil
}

func (lh *LicenseHandler) GetInstallationFile(ctx context.Context, version string, filter core_request.InstallationFileFilter) (*core_response.InstallationFileResponse, error) {
	d, err := lh.LicenseManager.GetInstallationFile(ctx, version, filter)
	if err != nil {
		logger.Error(err, "failed to get installation file")
		return nil, SanitizeError(err)
	}
	return d, nil
}

func (lh *LicenseHandler) GetSSOUrl(ctx context.Context, customerAccount string, useAuthCode bool) (*license_client.SSOUrlResponse, error) {
	s, err := lh.LicenseManager.GetSSOUrl(ctx, customerAccount, useAuthCode)
	if err != nil {
		logger.Error(err, "failed to get SSO URL")
		return nil, SanitizeError(err)
	}
	return s, nil
}

func (lh *LicenseHandler) GetTrialKey(customer types.Customer, licensePolicy string) (*auth.Auth, error) {
	auth, err := lh.LicenseManager.GetTrialKey(customer, licensePolicy)
	if err != nil {
		logger.Error(err, "failed to get trial key")
		return nil, SanitizeError(err)
	}
	return auth, nil
}

func (lh *LicenseHandler) GetTrialKeyByEmail(email string, licensePolicy string) (*auth.Auth, error) {
	auth, err := lh.LicenseManager.GetTrialKeyByEmail(email, licensePolicy)
	if err != nil {
		logger.Error(err, "failed to get trial key by email")
		return nil, SanitizeError(err)
	}
	return auth, nil
}

func (lh *LicenseHandler) GetVersionList(ctx context.Context, filter core_request.InstallationFileFilter) (*[]core_response.Version, error) {
	v, err := lh.LicenseManager.GetVersionList(ctx, filter)
	if err != nil {
		logger.Error(err, "failed to get versions list")
		return nil, SanitizeError(err)
	}
	return v, nil
}

func (lh *LicenseHandler) ChangePassword(ctx context.Context, newPassword string) error {
	err := lh.LicenseManager.ChangePassword(ctx, newPassword)
	if err != nil {
		logger.Error(err, "failed to change password")
		return SanitizeError(err)
	}
	return nil

}

func SanitizeError(e error) error {
	if err, ok := e.(*core_errors.Error); ok {
		e_sanitizer := core_errors.Error{
			Status:  err.Status,
			Code:    err.Code,
			Message: err.Message,
		}
		return &e_sanitizer
	} else {
		return e
	}

}
