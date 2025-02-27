package license_file

import (
	"time"

	"gitlab.com/l3178/sdk-go/core/models/objects"
)

func IsClockTampered(lcs_file objects.LicenseFileOld) bool {

	return time.Now().UTC().Before(lcs_file.LastUpdatedTime)
}

func IsLicenseExpired(lcs_file objects.LicenseFileOld) bool {

	license_expiry_date := lcs_file.LicenseResponse.ValidityPeriod

	if license_expiry_date == nil {
		return false
	}

	if license_expiry_date.IsZero() {
		return false
	}

	return time.Now().UTC().After(*lcs_file.LicenseResponse.ValidityPeriod)

}

func IsFloatingExpired(lcs_file objects.LicenseFileOld) bool {

	license_response := lcs_file.LicenseResponse
	lastUpdatedUTC := lcs_file.LastUpdatedTime.UTC()

	if !(license_response.IsFloating || license_response.IsFloatingCloud) {
		return false
	}

	if license_response.FloatingTimeout == 0 {
		return false
	}

	floating_expiry := lastUpdatedUTC.Add(time.Duration(license_response.FloatingTimeout) * time.Minute)

	return time.Now().UTC().After(floating_expiry)
}
