package samples

import (
	"context"
	"fmt"

	"gitlab.com/l3178/sdk-go/core/models/objects"
)

func ExampleOnlineFeatureConsumption(useOAuth bool, productCode, feature string, value int) error {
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

	err = ls.LicenseData.UpdateFeatureConsumption(feature, value)
	fmt.Println("error:")
	fmt.Println(err)

	err = ls.SyncFeatureConsumption(ctx)

	fmt.Println("error:")
	fmt.Println(err)

	fmt.Println("License Data After Feature Consumption Sync: ")
	PrintlnModule(ld)

	ds := ls.DataStorage

	licenseFile, _ := ds.LoadLicense(productCode)

	stored_ld := licenseFile.LicenseData

	fmt.Println("License Data stored in the license file: ")
	PrintlnModule(stored_ld)

	return nil

}
