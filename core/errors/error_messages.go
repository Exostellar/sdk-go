package errors

import (
	"fmt"
	"net/http"
)

func LicenseActivationFailed(inner error, stack ...string) *Error {
	e := &Error{
		Status:  http.StatusBadRequest,
		Code:    "license_activation_failed",
		Message: "failed to activate license",
		Inner:   inner,
	}
	if len(stack) > 0 {
		e.StackTrace = stack[0]
	}
	return e
}

func LicenseDataCreationFailed(inner error, stack ...string) *Error {
	e := &Error{
		Status:  http.StatusInternalServerError,
		Code:    "license_data_creation_failed",
		Message: "failed to create license data",
		Inner:   inner,
	}
	if len(stack) > 0 {
		e.StackTrace = stack[0]
	}
	return e
}

func LicenseDataUpdateFailed(inner error, stack ...string) *Error {
	e := &Error{
		Status:  http.StatusInternalServerError,
		Code:    "license_data_update_failed",
		Message: "failed to update license data",
		Inner:   inner,
	}
	if len(stack) > 0 {
		e.StackTrace = stack[0]
	}
	return e
}

func LicenseDataStorageFailed(inner error, stack ...string) *Error {
	e := &Error{
		Status:  http.StatusInternalServerError,
		Code:    "license_data_storage_failed",
		Message: "failed to save license data to storage",
		Inner:   inner,
	}
	if len(stack) > 0 {
		e.StackTrace = stack[0]
	}
	return e
}

func LicenseNotFloating(stack ...string) *Error {
	e := &Error{
		Status:  http.StatusBadRequest,
		Code:    "license_not_floating",
		Message: "the license is not a floating license",
	}
	if len(stack) > 0 {
		e.StackTrace = stack[0]
	}
	return e
}

func LicenseNotEnabled(stack ...string) *Error {
	e := &Error{
		Status:  http.StatusForbidden,
		Code:    "license_not_enabled",
		Message: "the license is not enabled",
	}
	if len(stack) > 0 {
		e.StackTrace = stack[0]
	}
	return e
}

func LicenseNotActive(stack ...string) *Error {
	e := &Error{
		Status:  http.StatusForbidden,
		Code:    "license_not_active",
		Message: "the license is not active",
	}
	if len(stack) > 0 {
		e.StackTrace = stack[0]
	}
	return e
}

func LicenseExpired(stack ...string) *Error {
	e := &Error{
		Status:  http.StatusForbidden,
		Code:    "license_expired",
		Message: "the license has expired",
	}
	if len(stack) > 0 {
		e.StackTrace = stack[0]
	}
	return e
}

func FloatingReleaseFailed(inner error, stack ...string) *Error {
	e := &Error{
		Status:  http.StatusInternalServerError,
		Code:    "floating_release_failed",
		Message: "failed to release floating license",
		Inner:   inner,
	}
	if len(stack) > 0 {
		e.StackTrace = stack[0]
	}
	return e
}

func LicenseFeatureNotConsumption(code string, stack ...string) *Error {
	e := &Error{
		Status:  http.StatusNotFound,
		Code:    "feature_not_consumption",
		Message: "feature with the provided code is not of consumption type",
		Details: map[string]interface{}{"code": code},
	}
	if len(stack) > 0 {
		e.StackTrace = stack[0]
	}
	return e
}

func LicenseNotConsumption(code string, stack ...string) *Error {
	e := &Error{
		Status:  http.StatusNotFound,
		Code:    "license_not_consumption",
		Message: "license with the provided code is not of consumption type",
		Details: map[string]interface{}{"code": code},
	}
	if len(stack) > 0 {
		e.StackTrace = stack[0]
	}
	return e
}

func LicenseFeatureNotFound(code string, stack ...string) *Error {
	e := &Error{
		Status:  http.StatusNotFound,
		Code:    "feature_not_found",
		Message: "feature with the provided code not found",
		Details: map[string]interface{}{"code": code},
	}
	if len(stack) > 0 {
		e.StackTrace = stack[0]
	}
	return e
}

func FeatureNegativeConsumptionsNotAllowed(code string, stack ...string) *Error {
	e := &Error{
		Status:  http.StatusForbidden,
		Code:    "negative_consumption_not_allowed",
		Message: "Negative consumptions are not allowed for this feature.",
		Details: map[string]interface{}{"feature_code": code},
	}
	if len(stack) > 0 {
		e.StackTrace = stack[0]
	}
	return e
}

func NegativeConsumptionsNotAllowed(code string, stack ...string) *Error {
	e := &Error{
		Status:  http.StatusForbidden,
		Code:    "negative_consumption_not_allowed",
		Message: "Negative consumptions are not allowed for this license.",
		Details: map[string]interface{}{"feature_code": code},
	}
	if len(stack) > 0 {
		e.StackTrace = stack[0]
	}
	return e
}

func FeatureConsumptionLimitExceeded(code string, stack ...string) *Error {
	e := &Error{
		Status:  http.StatusForbidden,
		Code:    "consumption_limit_exceeded",
		Message: "consumption limit exceeded for this feature",
		Details: map[string]interface{}{"feature_code": code},
	}
	if len(stack) > 0 {
		e.StackTrace = stack[0]
	}
	return e
}

func PolicyValidationFailed(stack ...string) *Error {
	e := &Error{
		Status:  http.StatusForbidden,
		Code:    "policy_validation_failed",
		Message: "failed to validate local policy file",
	}
	if len(stack) > 0 {
		e.StackTrace = stack[0]
	}
	return e
}

func ConsumptionLimitExceeded(stack ...string) *Error {
	e := &Error{
		Status:  http.StatusForbidden,
		Code:    "consumption_limit_exceeded",
		Message: "consumption limit exceeded for this license",
	}
	if len(stack) > 0 {
		e.StackTrace = stack[0]
	}
	return e
}

func ClockTampered(stack ...string) *Error {
	e := &Error{
		Status:  http.StatusForbidden,
		Code:    "clock_tampered",
		Message: "device clock manipulation detected",
	}
	if len(stack) > 0 {
		e.StackTrace = stack[0]
	}
	return e
}

func InvalidHardwareId(stack ...string) *Error {
	e := &Error{
		Status:  http.StatusUnauthorized,
		Code:    "invalid_hardware_id",
		Message: "hardware ID does not match the license",
	}
	if len(stack) > 0 {
		e.StackTrace = stack[0]
	}
	return e
}

func LicenseFileNotFound(stack ...string) *Error {
	e := &Error{
		Status:  http.StatusNotFound,
		Code:    "license_file_not_found",
		Message: "no license file found in local storage",
	}
	if len(stack) > 0 {
		e.StackTrace = stack[0]
	}
	return e
}

func LicenseAlreadyActive(stack ...string) *Error {
	e := &Error{
		Status:  http.StatusConflict,
		Code:    "license_already_active",
		Message: "license is already active",
	}
	if len(stack) > 0 {
		e.StackTrace = stack[0]
	}
	return e
}

func InvalidTimeRange(stack ...string) *Error {
	e := &Error{
		Status:  http.StatusBadRequest,
		Code:    "invalid_time_range",
		Message: "either hours or days must be greater than zero",
	}
	if len(stack) > 0 {
		e.StackTrace = stack[0]
	}
	return e
}

func EmptyClientIDInOAuth(stack ...string) *Error {
	e := &Error{
		Status:  http.StatusBadRequest,
		Code:    "empty_oauth_client_id",
		Message: "in OAuth mode, client ID cannot be empty. Please reconfigure",
	}
	if len(stack) > 0 {
		e.StackTrace = stack[0]
	}
	return e
}

func EmptyAPIKey(stack ...string) *Error {
	e := &Error{
		Status:  http.StatusBadRequest,
		Code:    "empty_api_key",
		Message: "API Key cannot be empty. Please reconfigure",
	}
	if len(stack) > 0 {
		e.StackTrace = stack[0]
	}
	return e
}

func OfflineRequestMarshalFailed(inner error, stack ...string) *Error {
	e := &Error{
		Status:  http.StatusInternalServerError,
		Code:    "offline_request_marshal_failed",
		Message: "failed to marshal offline license request",
		Inner:   inner,
	}
	if len(stack) > 0 {
		e.StackTrace = stack[0]
	}
	return e
}

func OfflineActivationDataFetchFailed(inner error, stack ...string) *Error {
	e := &Error{
		Status:  http.StatusInternalServerError,
		Code:    "offline_activation_data_fetch_failed",
		Message: "failed to get offline activation data",
		Inner:   inner,
	}
	if len(stack) > 0 {
		e.StackTrace = stack[0]
	}
	return e
}

func OfflineRequestSaveFailed(inner error, stack ...string) *Error {
	e := &Error{
		Status:  http.StatusInternalServerError,
		Code:    "offline_request_save_failed",
		Message: "failed to save offline request",
		Inner:   inner,
	}
	if len(stack) > 0 {
		e.StackTrace = stack[0]
	}
	return e
}

func OfflineResponseLoadFailed(inner error, stack ...string) *Error {
	e := &Error{
		Status:  http.StatusInternalServerError,
		Code:    "offline_response_load_failed",
		Message: "failed to load the offline license response",
		Inner:   inner,
	}
	if len(stack) > 0 {
		e.StackTrace = stack[0]
	}
	return e
}

func OfflineResponseDecodeFailed(inner error, stack ...string) *Error {
	e := &Error{
		Status:  http.StatusBadRequest,
		Code:    "offline_response_decode_failed",
		Message: "failed to decode the offline license response",
		Inner:   inner,
	}
	if len(stack) > 0 {
		e.StackTrace = stack[0]
	}
	return e
}

func InvalidLicensePolicy(inner error, stack ...string) *Error {
	e := &Error{
		Status:  http.StatusBadRequest,
		Code:    "invalid_license_policy",
		Message: "failed to decode the airgap license policy",
		Inner:   inner,
	}
	if len(stack) > 0 {
		e.StackTrace = stack[0]
	}
	return e
}

func InvalidLicensePolicyID(stack ...string) *Error {
	e := &Error{
		Status:  http.StatusBadRequest,
		Code:    "invalid_license_policy_id",
		Message: "the policy id does not belong to this license policy",
	}
	if len(stack) > 0 {
		e.StackTrace = stack[0]
	}
	return e
}

func InvalidConfirmationCode(inner error, stack ...string) *Error {
	e := &Error{
		Status:  http.StatusBadRequest,
		Code:    "invalid_confirmation_code",
		Message: "failed to validate airgap confirmation code",
		Inner:   inner,
	}
	if len(stack) > 0 {
		e.StackTrace = stack[0]
	}
	return e
}

func InValidAirGapInitCode(inner error, stack ...string) *Error {
	e := &Error{
		Status:  http.StatusBadRequest,
		Code:    "invalid_initialization_code",
		Message: "failed to decode the initialization code",
		Inner:   inner,
	}
	if len(stack) > 0 {
		e.StackTrace = stack[0]
	}
	return e
}

func ActivationCodeFailed(inner error, stack ...string) *Error {
	e := &Error{
		Status:  http.StatusBadRequest,
		Code:    "activation_code_generation_failed",
		Message: "failed to generate airgap activation code",
		Inner:   inner,
	}
	if len(stack) > 0 {
		e.StackTrace = stack[0]
	}
	return e
}

func JSONUnmarshalFailed(inner error, stack ...string) *Error {
	e := &Error{
		Status:  http.StatusBadRequest,
		Code:    "json_unmarshal_failed",
		Message: "failed to unmarshal json data",
		Inner:   inner,
	}
	if len(stack) > 0 {
		e.StackTrace = stack[0]
	}
	return e
}

func ActivationGuardCheckFailed(inner error, stack ...string) *Error {
	e := &Error{
		Status:  http.StatusForbidden,
		Code:    "activation_guard_check_failed",
		Message: "failed to check the activation guard file",
		Inner:   inner,
	}
	if len(stack) > 0 {
		e.StackTrace = stack[0]
	}
	return e
}

func LicenseFromFileCreationFailed(inner error, stack ...string) *Error {
	e := &Error{
		Status:  http.StatusInternalServerError,
		Code:    "license_from_file_creation_failed",
		Message: "failed to create a license from file",
		Inner:   inner,
	}
	if len(stack) > 0 {
		e.StackTrace = stack[0]
	}
	return e
}

func OfflineActivationCleanupFailed(inner error, stack ...string) *Error {
	e := &Error{
		Status:  http.StatusInternalServerError,
		Code:    "offline_activation_cleanup_failed",
		Message: "failed to remove the offline activation data from storage",
		Inner:   inner,
	}
	if len(stack) > 0 {
		e.StackTrace = stack[0]
	}
	return e
}

func LicenseSignatureMissing(stack ...string) *Error {
	e := &Error{
		Status:  http.StatusBadRequest,
		Code:    "license_signature_missing",
		Message: "license signature not found",
	}
	if len(stack) > 0 {
		e.StackTrace = stack[0]
	}
	return e
}

func LicenseDeviceMismatch(stack ...string) *Error {
	e := &Error{
		Status:  http.StatusUnauthorized,
		Code:    "license_device_mismatch",
		Message: "the license does not belong to this device",
	}
	if len(stack) > 0 {
		e.StackTrace = stack[0]
	}
	return e
}

func LicenseProductMismatch(stack ...string) *Error {
	e := &Error{
		Status:  http.StatusUnauthorized,
		Code:    "license_product_mismatch",
		Message: "the license does not belong to this product",
	}
	if len(stack) > 0 {
		e.StackTrace = stack[0]
	}
	return e
}

func InvalidLicenseSignature(inner error, stack ...string) *Error {
	e := &Error{
		Status:  http.StatusForbidden,
		Code:    "invalid_license_signature",
		Message: "license signature is not valid",
		Inner:   inner,
	}
	if len(stack) > 0 {
		e.StackTrace = stack[0]
	}
	return e
}

func LicenseDateExtractionFailed(inner error, stack ...string) *Error {
	e := &Error{
		Status:  http.StatusInternalServerError,
		Code:    "license_date_extraction_failed",
		Message: "failed to extract date from JSON response",
		Inner:   inner,
	}
	if len(stack) > 0 {
		e.StackTrace = stack[0]
	}
	return e
}

func LicenseOfflineSignatureMismatch(stack ...string) *Error {
	e := &Error{
		Status:  http.StatusUnauthorized,
		Code:    "license_offline_signature_mismatch",
		Message: "offline signature does not match; the license may not belong to this product",
	}
	if len(stack) > 0 {
		e.StackTrace = stack[0]
	}
	return e
}

func LicenseCreationFromOfflineFailed(inner error, stack ...string) *Error {
	e := &Error{
		Status:  http.StatusInternalServerError,
		Code:    "license_creation_from_offline_failed",
		Message: "failed to create license from offline license response",
		Inner:   inner,
	}
	if len(stack) > 0 {
		e.StackTrace = stack[0]
	}
	return e
}

func InvalidActivationGuard(stack ...string) *Error {
	e := &Error{
		Status:  http.StatusBadRequest,
		Code:    "invalid_activation_guard",
		Message: "activation data is not valid, please restart the activation process",
	}
	if len(stack) > 0 {
		e.StackTrace = stack[0]
	}
	return e
}

func ActivationResponseIDMismatch(stack ...string) *Error {
	e := &Error{
		Status:  http.StatusBadRequest,
		Code:    "activation_id_mismatch",
		Message: "response file ID mismatch, please restart the activation process",
	}
	if len(stack) > 0 {
		e.StackTrace = stack[0]
	}
	return e
}

func ActivationDeviceMismatch(stack ...string) *Error {
	e := &Error{
		Status:  http.StatusUnauthorized,
		Code:    "activation_device_mismatch",
		Message: "license does not belong to this device",
	}
	if len(stack) > 0 {
		e.StackTrace = stack[0]
	}
	return e
}

// offline license file

// func SaveOfflineRequestFailed(inner error, stack ...string) *Error {
// 	e := &Error{
// 		Status:  http.StatusInternalServerError,
// 		Code:    "save_offline_request_failed",
// 		Message: "failed to save offline request",
// 		Inner:   inner,
// 	}
// 	if len(stack) > 0 {
// 		e.StackTrace = stack[0]
// 	}
// 	return e
// }

func StoreStringDataFailed(filePath string, inner error, stack ...string) *Error {
	e := &Error{
		Status:  http.StatusInternalServerError,
		Code:    "store_string_data_failed",
		Message: fmt.Sprintf("failed to store string data to file: %s", filePath),
		Inner:   inner,
		Details: map[string]interface{}{"file_path": filePath},
	}
	if len(stack) > 0 {
		e.StackTrace = stack[0]
	}
	return e
}

func ReadOfflineResponseFileFailed(filePath string, inner error, stack ...string) *Error {
	e := &Error{
		Status:  http.StatusInternalServerError,
		Code:    "read_offline_response_file_failed",
		Message: fmt.Sprintf("failed to read offline response file at: %s", filePath),
		Inner:   inner,
		Details: map[string]interface{}{"file_path": filePath},
	}
	if len(stack) > 0 {
		e.StackTrace = stack[0]
	}
	return e
}

func RemoveOfflineActivationDataFailed(filePath string, inner error, stack ...string) *Error {
	e := &Error{
		Status:  http.StatusInternalServerError,
		Code:    "remove_offline_activation_data_failed",
		Message: fmt.Sprintf("failed to remove offline activation data at: %s", filePath),
		Inner:   inner,
		Details: map[string]interface{}{"file_path": filePath},
	}
	if len(stack) > 0 {
		e.StackTrace = stack[0]
	}
	return e
}

func RemoveFileFailed(filePath string, inner error, stack ...string) *Error {
	e := &Error{
		Status:  http.StatusInternalServerError,
		Code:    "remove_file_failed",
		Message: fmt.Sprintf("error removing file: %s", filePath),
		Inner:   inner,
		Details: map[string]interface{}{"file_path": filePath},
	}
	if len(stack) > 0 {
		e.StackTrace = stack[0]
	}
	return e
}

func OpenFileFailed(filePath string, inner error, stack ...string) *Error {
	e := &Error{
		Status:  http.StatusInternalServerError,
		Code:    "open_file_failed",
		Message: fmt.Sprintf("failed to open file: %s", filePath),
		Inner:   inner,
		Details: map[string]interface{}{"file_path": filePath},
	}
	if len(stack) > 0 {
		e.StackTrace = stack[0]
	}
	return e
}

func WriteStringToFileFailed(inner error, stack ...string) *Error {
	e := &Error{
		Status:  http.StatusInternalServerError,
		Code:    "write_string_to_file_failed",
		Message: "failed to write string to file",
		Inner:   inner,
	}
	if len(stack) > 0 {
		e.StackTrace = stack[0]
	}
	return e
}

func ReadStringFromFileFailed(filePath string, inner error, stack ...string) *Error {
	e := &Error{
		Status:  http.StatusInternalServerError,
		Code:    "read_string_from_file_failed",
		Message: fmt.Sprintf("failed to read string from file: %s", filePath),
		Inner:   inner,
		Details: map[string]interface{}{"file_path": filePath},
	}
	if len(stack) > 0 {
		e.StackTrace = stack[0]
	}
	return e
}

func GetDesktopFolderFailed(reason string, stack ...string) *Error {
	e := &Error{
		Status:  http.StatusInternalServerError,
		Code:    "get_desktop_folder_failed",
		Message: reason,
	}
	if len(stack) > 0 {
		e.StackTrace = stack[0]
	}
	return e
}

func UnsupportedOS(osName string, stack ...string) *Error {
	e := &Error{
		Status:  http.StatusNotImplemented,
		Code:    "unsupported_os",
		Message: fmt.Sprintf("unsupported operating system: %s", osName),
		Details: map[string]interface{}{"os": osName},
	}
	if len(stack) > 0 {
		e.StackTrace = stack[0]
	}
	return e
}

// license manager config
func MachineIdFailed(err error, stack ...string) *Error {
	e := &Error{
		Status:  http.StatusNotImplemented,
		Code:    "hardware_id_retrieval_failed",
		Message: "retrieving machine id failed",
		Inner:   err,
	}
	if len(stack) > 0 {
		e.StackTrace = stack[0]
	}
	return e
}

func HWModuleFailed(err error, stack ...string) *Error {
	e := &Error{
		Status:  http.StatusNotImplemented,
		Code:    "hardware_id_retrieval_failed",
		Message: "retrieving hardware id failed",
		Inner:   err,
	}
	if len(stack) > 0 {
		e.StackTrace = stack[0]
	}
	return e
}

func LMMisConfigured(msg string, stack ...string) *Error {
	e := &Error{
		Status:  http.StatusNotImplemented,
		Code:    "license_manager_configuration_error",
		Message: msg,
	}
	if len(stack) > 0 {
		e.StackTrace = stack[0]
	}
	return e
}

func LoggerSetupFailed(stack ...string) *Error {
	e := &Error{
		Status:  http.StatusNotImplemented,
		Code:    "logger_setup_error",
		Message: "logger setup failed",
	}
	if len(stack) > 0 {
		e.StackTrace = stack[0]
	}
	return e
}

// OAuth

func OAuthURLFailed(message string, err error, stack ...string) *Error {
	e := &Error{
		Status:  http.StatusNotImplemented,
		Code:    "oauth_error",
		Message: message,
		Inner:   err,
	}
	if len(stack) > 0 {
		e.StackTrace = stack[0]
	}
	return e
}
