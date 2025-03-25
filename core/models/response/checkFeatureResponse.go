package core_response

type CheckLicenseFeatureResponse struct {
	ID                   int64                  `json:"id"`
	Code                 string                 `json:"code"`
	Name                 string                 `json:"name"`
	FeatureType          string                 `json:"feature_type"`
	ExpiryDate           *string                `json:"expiry_date"` // Nullable field, using pointer
	Metadata             map[string]interface{} `json:"metadata"`
	IsFloating           bool                   `json:"is_floating"`
	IsFloatingCloud      bool                   `json:"is_floating_cloud"`
	FloatingTimeout      int                    `json:"floating_timeout"`
	FloatingUsers        int                    `json:"floating_users"`
	FloatingInUseDevices int                    `json:"floating_in_use_devices"`
	LicenseID            int64                  `json:"license_id"`
}
