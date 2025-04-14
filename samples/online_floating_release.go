package samples

import (
	"context"
	"fmt"

	"gitlab.com/l3178/sdk-go/core/models/types"
)

func ExampleFloatingRelease(useOAuth bool, productCode string) error {
	ls, _, err := SetupClient(useOAuth, productCode)
	if err != nil {
		return fmt.Errorf("unexpected error: %v", err)
	}

	ctx := context.Background()
	var ld *types.LicenseData

	ld, err = ls.ActivateLicense(ctx)
	if err != nil {
		return fmt.Errorf("error in license activation: %v", err)
	}

	fmt.Println("License Data obtained from Activation: ")
	PrintlnModule(ld)

	ld, err = ls.CheckLicense(ctx)
	if err != nil {
		return fmt.Errorf("error in license check: %v", err)
	}
	f := ld.FloatingInUseDevices
	fmt.Printf("License Data floating in use devices after license check: %d \n", f)

	ld, err = ls.ReleaseFloatingLicense(ctx)
	if err != nil {
		return fmt.Errorf("error in release floating: %v", err)
	}
	f = ld.FloatingInUseDevices
	fmt.Printf("License Data floating in use devices after floating release: %d \n", f)

	dh := ls.Storage
	licenseFile, _ := dh.LoadLicense("test")
	f = licenseFile.LicenseData.FloatingInUseDevices
	fmt.Printf("Stored License Data floating in use devices after floating release: %d \n", f)

	ld, err = ls.DeactivateLicense(ctx, false)
	return err
}
