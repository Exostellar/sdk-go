package samples

import (
	"context"
	"fmt"

	"gitlab.com/l3178/sdk-go/core/models/objects"
	"gitlab.com/l3178/sdk-go/license_service"
)

func ExampleOnlineActivation(productCode string) error {
	ls, _, err := SetupClient(productCode)
	if err != nil {
		return fmt.Errorf("unexpected error: %v", err) // Logs the error and stops the test if err is not nil
	}
	ls = &license_service.LicenseService{}
	ctx := context.Background()
	var ld *objects.LicenseData
	ld, err = ls.ActivateLicense(ctx)
	if err != nil {
		return err
	}
	fmt.Println("License Data obtained from Activation: ")
	PrintlnModule(ld)

	ds := ls.DataStorage

	licenseFile, _ := ds.LoadLicense(productCode)

	stored_ld := licenseFile.LicenseData

	fmt.Println("License Data stored in the license file: ")
	PrintlnModule(stored_ld)

	return nil

}
