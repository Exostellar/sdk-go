package samples

import (
	"context"
	"fmt"

	"github.com/exostellar/sdk-go/v2/core/models/types"
)

// ExampleOnlineConsumptionFeature demonstrates how to use consumption-based features.
// It shows how to:
//   - Add local consumption to a feature
//   - Sync consumption with the LicenseSpring server
//   - Reverse the consumption
//
// Make sure the target feature supports consumption and has enough available balance.
// If you're planning to have negative values for consumption, ensure that negative values are allowed
// in the feature configuration on the LicenseSpring platform.
func ExampleOnlineConsumptionFeature(useOAuth bool, productCode, featureCode string) error {
	// Step 1: Initialize the license handler for the given product.
	lh, err := SetupLicenseHandler(useOAuth, productCode)
	if err != nil {
		return fmt.Errorf("license handler setup error: %v", err)
	}

	ctx := context.Background()
	var ld *types.LicenseData

	// Step 2: Activate the license.
	ld, err = lh.ActivateLicense(ctx)
	if err != nil {
		return err
	}
	fmt.Println("License Data obtained from Activation:")
	PrintlnModule(ld)

	// Step 3: Add local consumption to the feature (e.g., simulate usage).
	// This updates only the local copy of the license data — it’s not yet synced with the server.
	ld, err = lh.UpdateFeatureConsumption(featureCode, 1, true)
	if err != nil {
		return err
	}

	feature, err := ld.GetFeature(featureCode)
	if err != nil {
		fmt.Println("get feature error: %w", err)
		return err
	}
	t := feature.TotalConsumptions
	l := feature.LocalConsumptions
	fmt.Printf("Before Sync:\n  Total Consumptions: %d\n  Local Consumptions: %d\n", t, l)

	// Step 4: Sync the local consumptions with the LicenseSpring server.
	// This updates the platform and resets local consumption to zero.
	// The feature code input in optional.
	// If you pass no feature code, all consumption features will be synced.
	// Otherwise, you can input as many string as needed.
	ld, err = lh.SyncFeatureConsumption(ctx, featureCode)
	if err != nil {
		fmt.Println("feature sync error: %w", err)
		return err
	}
	feature, err = ld.GetFeature(featureCode)
	if err != nil {
		fmt.Println("get feature error: %w", err)
		return err
	}
	t = feature.TotalConsumptions
	l = feature.LocalConsumptions
	fmt.Printf("After Sync:\n  Total Consumptions: %d\n  Local Consumptions: %d\n", t, l)

	// Step 5: Reverse the consumption by applying a negative value locally.
	ld, err = lh.UpdateFeatureConsumption(featureCode, -1, true)
	if err != nil {
		fmt.Println("update feature error: %w", err)
		return err
	}

	feature, err = ld.GetFeature(featureCode)
	if err != nil {
		fmt.Println("get feature error: %w", err)
		return err
	}
	t = feature.TotalConsumptions
	l = feature.LocalConsumptions
	fmt.Printf("Before Final Sync (After Rollback Attempt):\n  Total Consumptions: %d\n  Local Consumptions: %d\n", t, l)

	// Step 6: Sync again to apply the rollback to the cloud.
	ld, err = lh.SyncFeatureConsumption(ctx, featureCode)
	if err != nil {
		fmt.Println("feature sync error: %v", err)
		return err
	}
	feature, err = ld.GetFeature(featureCode)
	if err != nil {
		fmt.Println("get feature error: %v", err)
		return err
	}
	t = feature.TotalConsumptions
	l = feature.LocalConsumptions
	fmt.Printf("After Final Sync:\n  Total Consumptions: %d\n  Local Consumptions: %d\n", t, l)

	return nil
}
