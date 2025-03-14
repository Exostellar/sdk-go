package objects

import (
	"errors"
	"fmt"
	"math"
	"time"
)

type FeatureManager struct {
	LicenseFeatures []*LicenseFeature `json:"product_features"`
}

func (fm *FeatureManager) UpdateFeatureConsumption(featureCode string, value int) error {
	feature, err := fm.GetFeature(featureCode)
	if err != nil {
		return fmt.Errorf("failed to update feature consumption: %w", err)
	}

	if feature.FeatureType != FeatureTypeConsumption {
		return errors.New("license feature is not of type consumption")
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
		return errors.New("negative consumption is not allowed")
	}

	if feature.AllowUnlimitedConsumptions {
		feature.LocalConsumptions = local
	} else {
		total := feature.TotalConsumptions + local
		if total > feature.MaxPossibleConsumption() {
			return errors.New("not enough consumption left")
		}
		feature.LocalConsumptions = local
	}

	return nil

}

func (fm *FeatureManager) RegisterFloatingFeature(featureCode string, floating_in_use_count int) error {
	feature, err := fm.GetFeature(featureCode)
	if err != nil {
		return fmt.Errorf("failed to retrieve license feature: %w", err)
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
		return fmt.Errorf("failed to update feature consumption: %w", err)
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
	return nil, fmt.Errorf("license feature with code %s not found", featureCode)
}
