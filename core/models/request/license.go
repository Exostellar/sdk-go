package core_request

import (
	"github.com/exostellar/sdk-go/v2/core/auth"
)

type LicenseRequest struct {
	HardwareId string `json:"hardware_id,omitempty"`
	Product    string `json:"product,omitempty"`
	auth.Auth
}
