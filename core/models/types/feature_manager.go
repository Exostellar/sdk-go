package types

import (
	"math"
	"runtime/debug"
	"time"

	core_errors "github.com/exostellar/sdk-go/v2/core/errors"
)

type FeatureManager struct {
	LicenseFeatures []*LicenseFeature `json:"product_features"`
}

func (fm *FeatureManager) UpdateFeatureConsumption(featureCode string, value int) error {
	feature, err := fm.GetFeature(featureCode)
	if err != nil {
		return err
	}

	if feature.FeatureType != FeatureTypeConsumption {
		return core_errors.LicenseFeatureNotConsumption(featureCode, string(debug.Stack()))
	}

	local := feature.LocalConsumptions

	// Check for integer overflow
	if local > 0 && value > math.MaxInt-local {
		local = math.MaxInt
	} else if local < 0 && value < math.MinInt-local {
		local = math.MinInt
	} else {
		local += value
	}

	if local < 0 && !feature.AllowNegativeConsumptions {
		return core_errors.FeatureNegativeConsumptionsNotAllowed(featureCode, string(debug.Stack()))
	}

	if feature.AllowUnlimitedConsumptions {
		feature.LocalConsumptions = local
	} else {
		total := feature.TotalConsumptions + local
		if total > feature.MaxPossibleConsumption() {
			return core_errors.FeatureConsumptionLimitExceeded(featureCode, string(debug.Stack()))
		}
		feature.LocalConsumptions = local
	}

	return nil

}

func (fm *FeatureManager) RegisterFloatingFeature(featureCode string, floating_in_use_count int) error {
	feature, err := fm.GetFeature(featureCode)
	if err != nil {
		return err
	}
	feature.FloatingInUseCount = floating_in_use_count
	time_now := time.Now().UTC()
	feature.FloatingStartDateTime = &time_now
	time_end := time.Now().Add(time.Duration(feature.FloatingTimeout) * time.Minute)
	feature.FloatingEndDateTime = &time_end
	return nil
}

func (fm *FeatureManager) ReleaseFloatingFeature(featureCode string) error {
	feature, err := fm.GetFeature(featureCode)
	if err != nil {
		return err
	}
	floating_in_use_count := feature.FloatingInUseCount
	feature.FloatingInUseCount = int(math.Max(float64(floating_in_use_count-1), float64(0)))
	feature.FloatingStartDateTime = nil
	time_now := time.Now().UTC()
	feature.FloatingEndDateTime = &time_now
	return nil
}

func (fm *FeatureManager) GetFeature(featureCode string) (*LicenseFeature, error) {
	for _, f := range fm.LicenseFeatures {
		if f.Code == featureCode {
			return f, nil
		}
	}
	return nil, core_errors.LicenseFeatureNotFound(featureCode, string(debug.Stack()))
}
