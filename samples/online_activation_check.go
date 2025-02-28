package samples

import (
	"context"
	"fmt"

	"gitlab.com/l3178/sdk-go/core/models/objects"
)

func ExampleOnlineActivationCheck(useOAuth bool, productCode string) error {
	ls, _, err := SetupClient(useOAuth, productCode)
	if err != nil {
		return fmt.Errorf("unexpected error: %v", err)
	}

	ctx := context.Background()
	var ld *objects.LicenseData
	ld, err = ls.ActivateLicense(ctx)
	if err != nil {
		return err
	}
	fmt.Println("License Data obtained from Activation: ")
	PrintlnModule(ld)

	new_ld, err := ls.CheckLicense(ctx)

	if err != nil {
		fmt.Println("Error occurred while checking licnese: %w", err)
		return err
	}

	fmt.Println("License Data obtained from Activation: ")
	PrintlnModule(new_ld)

	ds := ls.DataStorage

	ls.UpdateConsumption(1)

	licenseFile, _ := ds.LoadLicense(productCode)

	// If Floating, check the number of floating devices
	fmt.Println("License Data stored in license file after LicenseCheck")
	PrintlnModule(licenseFile.LicenseData)

	return nil

}
