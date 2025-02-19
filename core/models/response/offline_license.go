package core_response

import "time"

type OfflineLicenseResponse struct {
	LicenseResponse
	RequestId          string     `json:"request_id"`
	Request            string     `json:"request"`
	LicenseSignature   string     `json:"license_signature"`
	LicenseSignatureV2 string     `json:"license_signature_v2"`
	OfflineSignature   string     `json:"offline_signature"`
	HardwareID         string     `json:"hardware_id"`
	Date               *time.Time `json:"date"`
}
