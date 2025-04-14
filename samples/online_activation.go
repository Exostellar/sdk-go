package samples

import (
	"context"
	"fmt"

	"gitlab.com/l3178/sdk-go/core/models/types"
)

func ExampleOnlineActivation(useOAuth bool, productCode string) error {
	lh, _, err := SetupClient(useOAuth, productCode)
	if err != nil {
		return fmt.Errorf("unexpected error: %v", err) // Logs the error and stops the test if err is not nil
	}
	ctx := context.Background()
	var ld *types.LicenseData
	ld, err = lh.ActivateLicense(ctx)
	if err != nil {
		return err
	}
	fmt.Println("License Data obtained from Activation: ")
	PrintlnModule(ld)

	// err = ls.LicenseData.UpdateFeatureConsumption("c1", -1)
	// fmt.Println("error:")
	// fmt.Println(err)

	// err = ls.SyncFeatureConsumption(ctx)

	// fmt.Println("error:")
	// fmt.Println(err)

	// PrintlnModule(ld)

	// dh := ls.DataHandler

	// licenseFile, _ := dh.LoadLicense(productCode)

	// stored_ld := licenseFile.LicenseData

	// fmt.Println("License Data stored in the license file: ")
	// PrintlnModule(stored_ld)

	return nil

}
