package samples

import "fmt"

func ExampleOfflineActivationReqGenerate(useOAuth bool, productCode string) error {
	ls, _, err := SetupClient(useOAuth, productCode)
	if err != nil {
		// Logs the error and stops the test if err is not nil
		return fmt.Errorf("unexpected error: %v", err)
	}

	// enter the custom path if desired
	_, path, err := ls.CreateOfflineActivationFile("")

	fmt.Println(path)
	fmt.Println(err)

	return nil

}

// ExampleOfflineActivationUseFile gets the productCode and the path to the license activation file
func ExampleActivateOfflineWithFile(useOAuth bool, productCode, path string) error {
	ls, _, err := SetupClient(useOAuth, productCode)
	if err != nil {
		return fmt.Errorf("unexpected error: %v", err)
	}
	// path to the license activation file
	ld, err := ls.ActivateLicenseOffline(path)

	fmt.Println(err)

	dh := ls.Storage
	licenseFile, _ := dh.LoadLicense(productCode)

	ld = licenseFile.LicenseData
	PrintlnModule(ld)

	fmt.Println(ld.ProductCode)
	fmt.Println(ld.TotalConsumptions)
	fmt.Println(ld.FloatingTimeout)
	fmt.Println(ld.FloatingInUseDevices)
	fmt.Println(ld.MaxFloatingUsers)

	return nil

}

// ExampleRefreshOfflineWithFile gets the productCode and the path to the license refresh file
func ExampleRefreshOfflineWithFile(useOAuth bool, productCode, path string) error {
	ls, _, err := SetupClient(useOAuth, productCode)
	if err != nil {
		return fmt.Errorf("unexpected error: %v", err)
	}
	// path to the license activation file
	ld, err := ls.OfflineUpdate(path, true)

	fmt.Println(err)

	dh := ls.Storage
	licenseFile, _ := dh.LoadLicense(productCode)

	ld = licenseFile.LicenseData
	PrintlnModule(ld)

	fmt.Println(ld.ProductCode)
	fmt.Println(ld.TotalConsumptions)
	fmt.Println(ld.FloatingTimeout)
	fmt.Println(ld.FloatingInUseDevices)
	fmt.Println(ld.MaxFloatingUsers)

	return nil

}

func ExampleOfflineDeactivation(useOAuth bool, productCode string) error {
	ls, _, err := SetupClient(useOAuth, productCode)
	if err != nil {
		return fmt.Errorf("unexpected error: %v", err)
	}

	_, path, err := ls.DeactivateOffline("")

	fmt.Println(path)
	fmt.Println(err)

	return nil

}
