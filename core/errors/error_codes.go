package errors

var (
	NotFound                     = "license_not_found"
	NotEnabled                   = "license_not_enabled"
	NotActive                    = "license_not_active"
	TrialExpired                 = "trial_expired"
	Expired                      = "license_expired"
	DeviceNotFound               = "device_not_found"
	BlockListed                  = "blacklisted"
	NotFloating                  = "license_not_floating"
	ReleaseFailed                = "floating_release_failed"
	ConsumptionUpdateFailed      = "consumption_update_failed"
	ConsumptionSyncFailed        = "consumption_sync_failed"
	DataUpdateFailed             = "license_data_update_failed"
	ActivationFailed             = "license_activation_failed"
	DeActivationFailed           = "license_deactivation_failed"
	CheckFailed                  = "license_check_failed"
	FeatureConsumptionSyncFailed = "feature_consumption_sync_failed"
	CreationFail                 = "license_data_creation_failed"
)
