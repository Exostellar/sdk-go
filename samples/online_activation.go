package samples

import (
	"context"
	"fmt"

	"gitlab.com/l3178/sdk-go/core/models/types"
)

func ExampleOnlineActivation(useOAuth bool, productCode string) error {

	// Initialize the license handler for a specific product code.
	// In this example, the configuration is loaded from a file, but you can adjust
	// it based on your own setup or environment.
	// lh, err := SetupLicenseHandler(useOAuth, productCode)
	lh, err := SetupLicenseHandlerWithStorage(useOAuth, productCode)
	if err != nil {
		fmt.Println("license handler setup error:  \n", err)
		return err
	}

	ctx := context.Background()
	var ld *types.LicenseData

	// Activate the license online.
	ld, err = lh.ActivateLicense(ctx)
	if err != nil {
		fmt.Printf("license activation error: %v \n", err)
		return err
	}
	fmt.Println("License Data obtained from Activation:", PrintlnModule(ld))

	// Verify the current license state with the LicenseSpring API.
	ld, err = lh.CheckLicense(ctx)
	if err != nil {
		fmt.Printf("license check error: %v \n", err)
		return err
	}
	fmt.Println("License Data obtained from License Check:", PrintlnModule(ld))

	// If this is a floating license, you can inspect the number of active floating devices here.

	// Attempt to retrieve the license currently stored in local storage.
	// This is useful in scenarios where the application is restarted and you want to resume
	// from the last known license state without reactivation.
	ld, err = lh.GetCurrentLicense()
	if err != nil {
		fmt.Printf("get current license error: %v \n", err)
		return err
	}
	fmt.Println("License Data stored locally after LicenseCheck:", PrintlnModule(ld))

	// Perform a purely local license validation (no server communication).
	// The boolean input indicates whether to verify the license signature during the check.
	ld, check_resp, err := lh.LocalCheck(true)
	if err != nil {
		fmt.Printf("local license check error: %v \n", err)
		return err
	}
	fmt.Println("License Data after LocalCheck:", PrintlnModule(ld))
	fmt.Println("Local License Check Response:", PrintlnModule(check_resp))

	// Deactivate the license.
	// The second argument specifies whether to remove the local license file.
	// If true, you will no longer be able to retrieve the license using GetCurrentLicense().
	ld, err = lh.DeactivateLicense(ctx, false)
	if err != nil {
		fmt.Printf("license deactivation error: %v \n", err)
		return err
	}
	fmt.Println("License Data returned after Deactivation:", PrintlnModule(ld))

	return nil
}
