package samples

import (
	"context"
	"fmt"

	"github.com/exostellar/sdk-go/v2/core/models/types"
)

// ExampleOnlineFloatingFeature demonstrates how to work with floating features in an online license.
//
// Similar to floating licenses, individual features can also be configured as floating. In such cases,
// calling CheckLicenseFeature will consume one floating slot for that feature, and ReleaseFloatingLicenseFeature
// will release it. This example walks through the process of checking and releasing a floating feature.
//
// Make sure the feature supports floating, and that the feature has available slots.
func ExampleOnlineFloatingFeature(useOAuth bool, productCode, featureCode string) error {

	// Step 1: Set up the license handler for the specified product code.
	// In this sample, configuration is read from a local file.
	lh, err := SetupLicenseHandler(useOAuth, productCode)
	if err != nil {
		fmt.Println("license handler setup error: %w", err)
		return err
	}

	ctx := context.Background()
	var ld *types.LicenseData

	// Step 2: Activate the license online.
	ld, err = lh.ActivateLicense(ctx)
	if err != nil {
		fmt.Println("license activation error: %w", err)
		return err
	}
	fmt.Println("License Data after Activation:", PrintlnModule(ld))

	// Step 3: Acquire a floating slot for the specified feature.
	// This step is required for any floating feature before it can be used.
	ld, err = lh.CheckLicenseFeature(ctx, featureCode)
	if err != nil {
		fmt.Println("feature check error: %w", err)
		return err
	}
	feature, err := ld.GetFeature(featureCode)
	if err != nil {
		fmt.Println("get feature error: %w", err)
		return err
	}

	fmt.Printf("Floating slots in use after feature check: %d\n", feature.FloatingInUseCount)
	fmt.Println("License Data after Feature Check:", PrintlnModule(ld))

	// Step 4: Release the floating feature slot.
	// This frees up the slot so it can be used by other machines.
	ld, err = lh.ReleaseFloatingLicenseFeature(ctx, featureCode)
	if err != nil {
		fmt.Println("error releasing floating feature: %w", err)
		return err
	}
	feature, err = ld.GetFeature(featureCode)
	if err != nil {
		fmt.Println("get feature error: %w", err)
		return err
	}
	fmt.Printf("Floating slots in use after feature release: %d\n", feature.FloatingInUseCount)
	fmt.Println("License Data after Feature Release:", PrintlnModule(ld))

	// Step 5: Deactivate the license.
	// If the second argument is true, the local license file will be removed.
	ld, err = lh.DeactivateLicense(ctx, false)
	if err != nil {
		fmt.Println("license deactivation error: %w", err)
		return err
	}
	fmt.Println("License Data after Deactivation:", PrintlnModule(ld))

	return nil
}
