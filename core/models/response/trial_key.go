package core_response

import "github.com/exostellar/sdk-go/v2/core/models/types"

type TrialKeyResponse struct {
	LicenseType     types.LicenseType `json:"license_type,omitempty"`
	IsTrial         bool              `json:"is_trial,omitempty"`
	LicenseKey      string            `json:"license,omitempty"`
	LicenseUser     string            `json:"license_user,omitempty"`
	InitialPassword string            `json:"initial_password,omitempty"`
}
