package license_file

import (
	"time"

	"gitlab.com/l3178/sdk-go/core/models/objects"
	core_response "gitlab.com/l3178/sdk-go/core/models/response"
)

type LicenseFile struct {
	LicenseData     *objects.LicenseData
	LastUpdatedTime time.Time `json:"last_updated,omitempty"` // LastUsageDate in C++
}

type LicenseFileOld struct {
	LicenseResponse core_response.LicenseResponse
	LastUpdatedTime time.Time `json:"last_updated,omitempty"`
	LicenseEnabled  bool      `json:"license_enabled"`
	FloatingInUse   bool      `json:"floating_in_use"`
}
