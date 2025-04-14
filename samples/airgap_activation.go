package samples

import (
	"fmt"
)

func ExampleAirGapActivationCodeGeneration(useOAuth bool, productCode, airgapPublicKey, initializationCode string) error {

	ls, ld, err := SetupClient(useOAuth, productCode)
	if err != nil {
		return fmt.Errorf("unexpected error: %v", err)
	}

	ls.LicenseManager.LicenseClient.LicenseClientConfiguration.AirGapPublicKey = airgapPublicKey

	licenseKey := ld.AuthenticationData.Key
	activationCode, err := ls.GetAirGapActivationCode(initializationCode, licenseKey)
	fmt.Println("activation code: ")
	fmt.Println(activationCode, err)
	fmt.Println("License Data obtained from Activation: ")
	PrintlnModule(ld)

	dh := ls.Storage

	licenseFile, _ := dh.LoadLicense(productCode)

	stored_ld := licenseFile.LicenseData

	fmt.Println("License Data stored in the license file: ")
	PrintlnModule(stored_ld)

	return nil

}

func ExampleAirGapActivation(useOAuth bool, productCode, airgapPublicKey, confimationCode, policyPath, policyId string) error {

	ls, ld, err := SetupClient(useOAuth, productCode)
	if err != nil {
		return fmt.Errorf("unexpected error: %v", err)
	}

	licenseKey := ld.AuthenticationData.Key

	ls.LicenseManager.LicenseClient.LicenseClientConfiguration.AirGapPublicKey = airgapPublicKey

	ld, err = ls.ActivateAirGapLicense(confimationCode, policyPath, licenseKey, policyId)
	fmt.Println("error in airgap activation: ", err)
	fmt.Println("License Data obtained from Activation: ")
	PrintlnModule(ld)

	dh := ls.Storage

	licenseFile, _ := dh.LoadLicense(productCode)

	stored_ld := licenseFile.LicenseData

	fmt.Println("License Data stored in the license file: ")
	PrintlnModule(stored_ld)

	return nil

}
