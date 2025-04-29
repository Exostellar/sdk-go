package samples

import (
	"fmt"
)

// This sample demonstrates how to activate a license in an air-gapped environment.
// An air-gapped environment is one where the system has no internet access, and
// using the standard offline licensing flow (which involves file transfers) is not possible.

// Instead, the air-gap flow uses manual code exchanges between the machine and the LicenseSpring Air-Gap Portal.
// The steps are as follows:
//
// 1. Visit the Air-Gap Portal and obtain an initialization code.
// 2. Use that code with the SDK to generate an activation code.
// 3. Copy the activation code back into the Air-Gap Portal to receive a confirmation code.
// 4. Use the confirmation code to activate the license on the air-gapped machine.

func ExampleAirGapActivationCodeGeneration(useOAuth bool, productCode, airgapPublicKey, initializationCode string) error {

	lh, err := SetupLicenseHandler(useOAuth, productCode)
	if err != nil {
		return fmt.Errorf("license handler setup error: %v", err)
	}

	// Set the public key used for air-gap encryption (retrieved from the LicenseSpring portal).
	lh.LicenseManager.LicenseClient.LicenseClientConfiguration.AirGapPublicKey = airgapPublicKey

	// Extract the license key used for authentication.
	ld := lh.LicenseManager.LicenseData
	licenseKey := ld.Auth.Key

	// Generate an activation code using the initialization code and license key.
	// This code must be submitted to the Air-Gap Portal to receive a confirmation code.
	activationCode, err := lh.GetAirGapActivationCode(initializationCode, licenseKey)
	if err != nil {
		fmt.Printf("failed to generate air-gap activation code: %v", err)
		return err
	}
	fmt.Printf("Activation Code: %s\n", activationCode)

	fmt.Printf("Hardware ID: %s\n", lh.LicenseManager.LicenseClient.HardwareId)

	// Show the current license data loaded into memory (before activation).
	ld, err = lh.GetCurrentLicense()
	if err != nil {
		fmt.Printf("failed to get current license: %v", err)
		return err
	}
	fmt.Println("License Data currently in memory:")
	PrintlnModule(ld)

	return nil
}

// After receiving the confirmation code from the Air-Gap Portal, run this function to complete activation.
//
// Required Inputs:
// - confirmationCode: obtained from the portal after submitting the activation code.
// - policyId: unique ID for the policy associated with the license (can be found on the portal).
// - airgapPublicKey: used to verify and decrypt license data (available in portal settings).
// - policyPath: path to a policy file (must be shipped with your software).
func ExampleAirGapActivation(useOAuth bool, productCode, airgapPublicKey, confirmationCode, policyPath, policyId string) error {

	lh, err := SetupLicenseHandler(useOAuth, productCode)
	if err != nil {
		return fmt.Errorf("license handler setup error: %v", err)
	}

	// Set the air-gap public key for decryption.
	lh.LicenseManager.LicenseClient.LicenseClientConfiguration.AirGapPublicKey = airgapPublicKey

	// Extract the license key for use during activation.
	ld := lh.LicenseManager.LicenseData
	licenseKey := ld.Auth.Key

	// Complete the activation using the confirmation code and policy file.
	ld, err = lh.ActivateAirGapLicense(confirmationCode, policyPath, licenseKey, policyId)
	if err != nil {
		fmt.Println("error during air-gap activation:", err)
		return err
	}

	fmt.Println("License Data obtained after Air-Gap Activation:")
	PrintlnModule(ld)

	// Load the updated license data from storage for verification.
	ld, err = lh.GetCurrentLicense()
	if err != nil {
		fmt.Printf("failed to get current license: %v", err)
		return err
	}
	fmt.Println("License Data stored locally:")
	PrintlnModule(ld)

	return nil
}
