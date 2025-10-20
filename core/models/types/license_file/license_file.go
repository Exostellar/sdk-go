package license_file

import (
	"time"

	core_response "github.com/exostellar/sdk-go/v2/core/models/response"
	"github.com/exostellar/sdk-go/v2/core/models/types"
)

type LicenseFile struct {
	LicenseData     *types.LicenseData
	LastUpdatedTime time.Time `json:"last_updated,omitempty"` // LastUsageDate in C++
}

type LicenseFileOld struct {
	LicenseResponse core_response.LicenseResponse
	LastUpdatedTime time.Time `json:"last_updated,omitempty"`
	LicenseEnabled  bool      `json:"license_enabled"`
	FloatingInUse   bool      `json:"floating_in_use"`
}
