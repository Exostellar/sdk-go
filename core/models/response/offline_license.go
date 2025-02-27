package core_response

import (
	"fmt"
	"time"
)

type OfflineLicenseResponse struct {
	LicenseResponse
	LicenseKey         string     `json:"license_key"`
	LicenseUser        string     `json:"user_name"`
	RequestId          string     `json:"request_id"`
	Request            string     `json:"request"`
	LicenseSignatureV2 string     `json:"license_signature_v2"`
	OfflineSignature   string     `json:"offline_signature"`
	HardwareID         string     `json:"hardware_id"`
	Date               CustomTime `json:"date"`
}

// Custom type to handle time parsing
type CustomTime struct {
	time.Time
}

// UnmarshalJSON defines how to parse a custom time format
func (ct *CustomTime) UnmarshalJSON(b []byte) error {
	// Remove quotes from the JSON string
	s := string(b)
	s = s[1 : len(s)-1] // Trim surrounding quotes

	layout := "Mon Jan 02 2006 15:04:05 GMT-0700"

	t, err := time.Parse(layout, s)
	if err != nil {
		return fmt.Errorf("failed to parse time: %v", err)
	}

	ct.Time = t
	return nil
}
