package samples

import (
	"context"
	"fmt"

	"github.com/exostellar/sdk-go/v2/core/models/types"
)

func ExampleOnlineFloating(useOAuth bool, productCode string) error {
	// This example demonstrates how to use a floating cloud license.
	// It covers acquiring a floating slot, optionally borrowing it for offline use,
	// and then releasing the slot. Make sure the license allows floating and borrowing.
	// You can remove the borrow section if not needed.

	// Step 1: Set up the license handler for a specific product code.
	// This example reads configuration from a file, but you can adapt it to your environment.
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
	fmt.Println("License Data obtained from Activation:", PrintlnModule(ld))

	// Step 3: Perform a license check. For floating licenses,
	// this assigns a floating slot to the current device.
	ld, err = lh.CheckLicense(ctx)
	if err != nil {
		fmt.Println("license check error: %w", err)
		return err
	}
	fmt.Printf("Floating slots in use after license check: %d\n", ld.FloatingInUseDevices)
	fmt.Println("License Data obtained from License Check:", PrintlnModule(ld))

	// Step 4: (Optional) Borrow the floating license to allow offline use.
	// Specify the borrow duration in hours and days.
	// Alternatively, use a custom timestamp like:
	//    t := time.Now().Add(3 * time.Hour).UTC()
	//    ld, err = lh.Borrow(ctx, &t)
	ld, err = lh.BorrowHoursAndDays(ctx, 3, 0)
	if err != nil {
		fmt.Println("license borrow error: %w", err)
		return err
	}
	fmt.Println("License Data obtained from License Borrow:", PrintlnModule(ld))

	// Step 5: Release the floating slot.
	// After this call, the number of active floating devices should decrease.
	ld, err = lh.ReleaseFloatingLicense(ctx)
	if err != nil {
		fmt.Println("error releasing floating license: %w", err)
		return err
	}
	fmt.Printf("Floating slots in use after release: %d\n", ld.FloatingInUseDevices)
	fmt.Println("License Data obtained from License Release:", PrintlnModule(ld))

	// Step 6: Deactivate the license.
	// The second argument determines whether to delete the local license file.
	// If true, GetCurrentLicense() will no longer work.
	ld, err = lh.DeactivateLicense(ctx, false)
	if err != nil {
		fmt.Println("license deactivation error: %w", err)
		return err
	}
	fmt.Println("License Data returned after Deactivation:", PrintlnModule(ld))

	return nil
}
