package core_response

type OfflineLicenseResponse struct {
	LicenseResponse
	RequestId string `json:"request_id"`
}
