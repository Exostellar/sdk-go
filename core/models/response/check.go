package core_response

type CheckResponse struct {
	LicenseResponse
	InstallationFileResponse

	LicenseActive  bool `json:"license_active,omitempty"`
	LicenseEnabled bool `json:"license_enabled,omitempty"`
	IsExpired      bool `json:"is_expired,omitempty"`

	LicenseSignatureV2 string     `json:"license_signature_v2,omitempty"`
	OfflineSignature   string     `json:"offline_signature,omitempty"`
	HardwareID         string     `json:"hardware_id,omitempty"`
	Date               CustomTime `json:"date,omitempty"`
}

type LocalCheckResponse struct {
	LicenseResponse

	LicenseActive  bool `json:"license_active"`
	LicenseEnabled bool `json:"license_enabled"`
	IsExpired      bool `json:"is_expired"`

	DeviceLicensed  bool `json:"is_device_licensed"`
	IsClockTampered bool `json:"is_clock_tampered"`
	ProductMismatch bool `json:"product_mismatch"`
	FloatingExpired bool `json:"floating_expired"`
}
