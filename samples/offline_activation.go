package samples

import (
	"fmt"

	"gitlab.com/l3178/sdk-go/license_file"
)

func ExampleOfflineActivationReqGenerate(productCode string) error {
	ls, _, err := SetupClient(productCode)
	if err != nil {
		// Logs the error and stops the test if err is not nil
		return fmt.Errorf("unexpected error: %v", err)
	}

	// enter the custom path if desired
	path, err := ls.CreateOfflineActivationFile("")

	fmt.Println(path)
	fmt.Println(err)

	return nil

}

// ExampleOfflineActivationUseFile gets the productCode and the path to the license activation file
func ExampleActivateOfflineWithFile(productCode, path string) error {
	ls, _, err := SetupClient(productCode)
	if err != nil {
		return fmt.Errorf("unexpected error: %v", err)
	}
	// path to the license activation file
	err = ls.ActivateLicenseOffline(path)

	fmt.Println(err)

	ds := license_file.DataStorage{
		CryptoProvider: license_file.DefaultCryptoProvider{},
		DataLocation:   license_file.DefaultDataLocation{},
	}
	licenseFile, _ := ds.LoadLicense(productCode, "cJ0xdmGw1xrU9l8f4Mv-eKg89iBt0ybC5zxclDD5s3w")

	ld := licenseFile.LicenseData

	fmt.Println(ld.ProductCode)
	fmt.Println(ld.TotalConsumptions)
	fmt.Println(ld.FloatingTimeout)
	fmt.Println(ld.FloatingInUseDevices)
	fmt.Println(ld.MaxFloatingUsers)

	return nil

}

func ExampleOfflineDeactivation(productCode string) error {
	ls, _, err := SetupClient(productCode)
	if err != nil {
		return fmt.Errorf("unexpected error: %v", err)
	}

	path, err := ls.DeactivateOffline("")

	fmt.Println(path)
	fmt.Println(err)

	return nil

}
