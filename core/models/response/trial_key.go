package core_response

import "gitlab.com/l3178/sdk-go/core/models/objects"

type TrialKeyResponse struct {
	LicenseType objects.LicenseType `json:"license_type,omitempty"`
	IsTrial     bool                `json:"is_trial,omitempty"`
	License     string              `json:"license,omitempty"`
	LicenseUser string              `json:"license_user,omitempty"`
}
