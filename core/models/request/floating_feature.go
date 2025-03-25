package core_request

type FloatingFeatureRequest struct {
	LicenseRequest

	Feature string `json:"feature,omitempty"`
}
