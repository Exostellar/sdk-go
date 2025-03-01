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

// UnmarshalJSON attempts to parse time in two different formats
func (ct *CustomTime) UnmarshalJSON(b []byte) error {
	// Remove surrounding quotes
	s := string(b)
	s = s[1 : len(s)-1]

	// Define both possible formats
	formats := []string{
		"Mon Jan 02 2006 15:04:05 GMT-0700", // Zero-padded day (02)
		"Mon Jan 2 2006 15:04:05 GMT-0700",  // Non-zero-padded day (2)
	}

	var parsedTime time.Time
	var err error

	// Try parsing with each format
	for _, layout := range formats {
		parsedTime, err = time.Parse(layout, s)
		if err == nil {
			ct.Time = parsedTime
			return nil
		}
	}

	return fmt.Errorf("failed to parse time: %v", err)
}
