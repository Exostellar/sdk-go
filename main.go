package main

import "gitlab.com/l3178/sdk-go/samples"

func main() {

	// the first parameter of the sample functions determine whether you want to use OAuth as you authenticaiton mode or not.
	// If using OAuth, don't forget to configure the client id, clietn secret, and the crypto key, whether usig the config.yaml
	// file or later by updating the LicenseManager instance directly.

	//--- offline activation and deactivation using license client ---//
	samples.ExampleOfflineActivationLicenseClient("your-offline-product-code")
	samples.ExampleOfflineDeactivationLicenseClient("your-offline-product-code")

	//--- offline request generation, activation, and deactivation in the new module: LicenseManager --- //
	samples.ExampleOfflineActivationReqGenerate(false, "your-offline-product-code")

	// Default for offline license activation file path is ~/Desktop/ls_activation.lic
	samples.ExampleActivateOfflineWithFile(false, "your-offline-product-code", "license activatin file path")
	samples.ExampleOfflineDeactivation(false, "your-offline-product-code")
	samples.ExampleRefreshOfflineWithFile(false, "your-offline-product-code", "license refresh file path") // no default location!

	//--- license activation using new LicenseManager Module ---//
	samples.ExampleOnlineActivation(false, "your-online-license-product-code")
	samples.ExampleOnlineDeactivation(false, "your-online-product-code")

	//--- consumption licenses using new LicenseManager Module ---//
	samples.ExampleOnlineActivationAddConsumption(false, "your-consumption-license-product-code")

	//--- license check using new LicenseManager Module ---//
	samples.ExampleOnlineActivationCheck(false, "your-online-license-product-code")

	//--- online activation using new LicenseManager Module ---//
	samples.ExampleOnlineActivation(false, "your-online-product-code")

	//--- offline and online activation with local license check ---//
	samples.ExampleOnlineActivationAndLocalCheck("your-online-product-code")
	samples.ExampleOfflineActivationAndLocalCheck("your-offline-product-code")

	//--- online floating release using the new LicenseManager module ---//
	samples.ExampleFloatingRelease(false, "your-online-floating-license-product-codet")

	//--- online floating feature functions using the new LicenseManager module ---//
	samples.ExampleOnlineActivationFeatureCheck(false, "your-online-floating-license-product-codet", "feature-code")
	samples.ExampleOnlineActivationFeatureRelease(false, "your-online-floating-license-product-codet", "feature-code")
	samples.ExampleOnlineFeatureConsumption(false, "your-online-floating-license-product-codet", "feature-code", 1)

	//--- Get Current License using License File --- //
	samples.ExampleCheckCurrentLicense(false, "your-locally-stored-product-code")

	// --- Use Algorithms to generate hardware ID --- //
	samples.ExampleOnlineActivationWithNewHardwareID(false, "your-online-license-product-code")

	// --- air gap license activation --- //

	samples.ExampleAirGapActivationCodeGeneration(false, "product code", "airgap public key", "initialization code")
	samples.ExampleAirGapActivation(false, "product code", "airgap public key", "confirmation code", "path to license policy", "policy id")

	// --- floating borrow --- //
	samples.ExampleOnlineActivationBorrow(false, "your-product-code-with-borrow-allowed")

	// --- trials, versions, installation files, users, product details, device var --- //
	samples.ExampleTrialKey(false, "your-trial-allowed-product-code")
	samples.ExampleGetVersions(false, "your-product-with-versions")
	samples.ExampleGetInstallFile(false, "your-product-with-install-file")
	samples.ExampleGetProductDetails(false, "your-product-code")
	samples.ExampleLicenseUser(false, "your-user-based-license", "email")
	samples.ExampleDeviceVarSendGet(false, "your-product-code")
}
