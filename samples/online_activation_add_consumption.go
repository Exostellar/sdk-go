package samples

import (
	"context"
	"fmt"

	"gitlab.com/l3178/sdk-go/core/models/objects"
)

func ExampleOnlineActivationAddConsumption(useOAuth bool, productCode string) error {
	ls, _, err := SetupClient(useOAuth, productCode)
	if err != nil {
		return fmt.Errorf("unexpected error: %v", err) // Logs the error and stops the test if err is not nil
	}

	ctx := context.Background()
	var ld *objects.LicenseData
	ld, err = ls.ActivateLicense(ctx)
	if err != nil {
		return err
	}
	fmt.Println("License Data obtained from Activation: ")
	PrintlnModule(ld)

	ds := ls.DataStorage

	ls.UpdateConsumption(1)

	licenseFile, _ := ds.LoadLicense(productCode)

	t := ld.TotalConsumptions
	l := ld.LocalConsumptions
	fmt.Printf("License Data in Memory before Sync: Total Consumptions: %d, Local Consumptions: %d \n", t, l)

	t = licenseFile.LicenseData.TotalConsumptions
	l = licenseFile.LicenseData.LocalConsumptions
	fmt.Printf("License Data in Storage Before Sync: Total Consumptions: %d, Local Consumptions: %d \n", t, l)

	ls.SyncConsumption(ctx, false, 0)

	licenseFile2, _ := ds.LoadLicense(productCode)

	t = licenseFile2.LicenseData.TotalConsumptions
	l = licenseFile2.LicenseData.LocalConsumptions
	fmt.Printf("License Data in Memory After Sync: Total Consumptions: %d, Local Consumptions: %d \n", t, l)

	return nil

}
