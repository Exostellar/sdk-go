package core_request

import (
	"github.com/exostellar/sdk-go/v2/core/auth"
)

type ChangePasswordRequest struct {
	auth.BasicAuth
	NewPassword string `json:"new_password,omitempty"`
}
