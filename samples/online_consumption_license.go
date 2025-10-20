package samples

import (
	"context"
	"fmt"

	"github.com/exostellar/sdk-go/v2/core/models/types"
)

func ExampleOnlineActivationAddConsumption(useOAuth bool, productCode string) error {
	// This example demonstrates how to add and sync consumptions for licenses of the "consumption" type.
	// Make sure the license you're using supports consumptions and has sufficient available balance.
	// If you're adding negative values (i.e., reducing consumption), ensure negative consumption is allowed
	// in the license configuration.

	// Step 1: Set up the license handler using the specified product code.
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

	// Step 3: Add a local consumption (e.g., simulate usage).
	// This updates the locally stored license data, but not the backend server yet.
	ld, err = lh.UpdateConsumption(1)

	t := ld.TotalConsumptions
	l := ld.LocalConsumptions
	fmt.Printf("License Data in Storage before Sync:\n  Total Consumptions: %d\n  Local Consumptions: %d\n", t, l)

	// Step 4: Sync local consumptions with the LicenseSpring server.
	// This will apply the local consumptions and reset the local count to zero.
	// After this step, the total consumption should increase, and changes will reflect on the platform.
	ld, err = lh.SyncConsumption(ctx, false, 0)

	t = ld.TotalConsumptions
	l = ld.LocalConsumptions
	fmt.Printf("License Data in Memory After Sync:\n  Total Consumptions: %d\n  Local Consumptions: %d\n", t, l)

	// Step 5: Reverse the consumption by passing a negative value.
	ld, err = lh.UpdateConsumption(-1)

	// Optionally, you can load the locally stored license to ensure the value has been stored in storage as well
	// as in memory.
	ld, err = lh.GetCurrentLicense()
	t = ld.TotalConsumptions
	l = ld.LocalConsumptions
	fmt.Printf("License Data in Storage before Sync (after rollback attempt):\n  Total Consumptions: %d\n  Local Consumptions: %d\n", t, l)

	// Step 6: Sync again to reflect the rollback
	ld, err = lh.SyncConsumption(ctx, false, 0)

	t = ld.TotalConsumptions
	l = ld.LocalConsumptions
	fmt.Printf("License Data in Memory After Final Sync:\n  Total Consumptions: %d\n  Local Consumptions: %d\n", t, l)

	return nil
}
