package samples

import (
	"fmt"
)

// These functions demonstrate the full offline activation and deactivation process
// using the SDK. Each step is split into a separate function due to manual
// interactions required with the LicenseSpring offline portal.
//
// Overview of the process:
// 1. Generate an offline activation request file.
// 2. Upload it to the LicenseSpring portal to obtain an activation response file.
// 3. Use the response file to activate the license locally.
// 4. Optionally refresh the license with an offline refresh file.
// 5. Deactivate the license and generate a deactivation request file for upload.

// Step 1: Generate an offline activation request file.
func ExampleOfflineActivationReqGenerate(useOAuth bool, productCode string) error {
	lh, err := SetupLicenseHandler(useOAuth, productCode)
	if err != nil {
		return fmt.Errorf("license handler setup error: %v", err)
	}

	// Provide a path where the request file should be stored.
	// If an empty string is given, the file will be saved to the default desktop path.
	offlineActivationData, path, err := lh.CreateOfflineActivationFile("")
	if err != nil {
		fmt.Printf("offline activation request generation failed: %w", err)
		return err
	}

	fmt.Printf("Offline Activation Request Data: %s\nStored in path: %s\n", offlineActivationData, path)
	return nil
}

// Step 2: Upload the activation request to the LicenseSpring portal to obtain an activation file.
// Then use the activation file to activate the license locally.
func ExampleActivateOfflineWithFile(useOAuth bool, productCode, path string) error {
	lh, err := SetupLicenseHandler(useOAuth, productCode)
	if err != nil {
		fmt.Printf("license handler setup error: %v", err)
		return err
	}

	// Provide the path to the license activation file obtained from the portal.
	// The SDK verifies the file (signature, hardware ID, etc.) and stores the license locally.
	ld, err := lh.ActivateLicenseOffline(path)
	if err != nil {
		fmt.Printf("offline license activation failed: %v", err)
		return err
	}

	fmt.Println("License Data obtained from Activation:", PrintlnModule(ld))
	return nil
}

// Step 3: (Optional) Apply updates from the platform using a license refresh file.
func ExampleRefreshOfflineWithFile(useOAuth bool, productCode, path string) error {
	lh, err := SetupLicenseHandler(useOAuth, productCode)
	if err != nil {
		fmt.Printf("unexpected error: %v", err)
		return err
	}

	// Provide the path to the refresh file.
	// The boolean flag determines whether local consumptions should be reset.
	ld, err := lh.OfflineUpdate(path, true)
	if err != nil {
		fmt.Printf("offline refresh failed: %v", err)
		return err
	}

	fmt.Println("License Data obtained from Offline Refresh:", PrintlnModule(ld))
	return nil
}

// Step 4: Deactivate the license and generate a deactivation request file.
// This step syncs any offline activity (like consumption) back to the server.
func ExampleOfflineDeactivation(useOAuth bool, productCode string) error {
	lh, err := SetupLicenseHandler(useOAuth, productCode)
	if err != nil {
		fmt.Printf("license handler setup error: %v", err)
		return err
	}

	// Generates a deactivation request file containing the local license state.
	// The file can then be uploaded to the portal to complete the deactivation.
	ld, deactivationReq, path, err := lh.DeactivateOffline("")
	if err != nil {
		fmt.Printf("offline deactivation failed: %v", err)
		return err
	}

	fmt.Printf("Offline Deactivation Request Data: %s\nStored in path: %s\n", &deactivationReq, path)

	// After this, ld.IsActive should be false.
	fmt.Println("License Data after Deactivation:", PrintlnModule(ld))
	return nil
}
