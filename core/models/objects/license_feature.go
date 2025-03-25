package objects

import (
	"time"
)

const (
	FeatureTypeNone        = ""
	FeatureTypeActivation  = "activation"
	FeatureTypeConsumption = "consumption"
)

type LicenseFeature struct {
	Code        string `json:"code,omitempty"`
	Name        string `json:"name,omitempty"`
	FeatureType string `json:"feature_type,omitempty"`
	ExpiryDate  string `json:"expiry_date,omitempty"`

	MaxConsumption             int    `json:"max_consumption,omitempty"`
	TotalConsumptions          int    `json:"total_consumptions,omitempty"`
	LocalConsumptions          int    `json:"local_consumptions,omitempty"`
	AllowOverages              bool   `json:"allow_overages,omitempty"`
	MaxOverages                int    `json:"max_overages,omitempty"`
	AllowUnlimitedConsumptions bool   `json:"allow_unlimited_consumptions,omitempty"`
	AllowNegativeConsumptions  bool   `json:"allow_negative_consumptions,omitempty"`
	ResetConsumption           bool   `json:"reset_consumption"`
	ConsumptionPeriod          string `json:"consumption_period"`

	IsFloating            bool `json:"is_floating,omitempty"`
	IsOfflineFloating     bool `json:"is_offline_floating,omitempty"`
	FloatingTimeout       int  `json:"floating_timeout,omitempty"`
	FloatingUsers         int  `json:"floating_users,omitempty"`
	FloatingInUseCount    int  `json:"floating_in_use_devices,omitempty"`
	FloatingStartDateTime *time.Time
	FloatingEndDateTime   *time.Time
}

func (feature *LicenseFeature) MaxPossibleConsumption() int {
	if feature.AllowOverages {
		return feature.MaxOverages + feature.MaxConsumption
	}
	return feature.MaxConsumption
}
