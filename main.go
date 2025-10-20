package main

import "github.com/exostellar/sdk-go/v2/samples"

func main() {

	// the first parameter of the sample functions determine whether you want to use OAuth as you authenticaiton mode or not.
	// If using OAuth, don't forget to configure the client id, clietn secret, and the crypto key, whether usig the config.yaml
	// file or later by updating the LicenseHandler instance directly.

	//--- offline request generation, activation, and deactivation in the new module: LicenseHandler --- //
	samples.ExampleOfflineActivationReqGenerate(false, "your-offline-product-code")

	// Default for offline license activation file path is ~/Desktop/ls_activation.lic
	samples.ExampleActivateOfflineWithFile(false, "your-offline-product-code", "license activatin file path")
	samples.ExampleOfflineDeactivation(false, "your-offline-product-code")
	samples.ExampleRefreshOfflineWithFile(false, "your-offline-product-code", "license refresh file path") // no default location!

	//--- license activation using new LicenseHandler Module ---//
	samples.ExampleOnlineActivation(false, "your-online-license-product-code")

	//--- consumption licenses using new LicenseHandler Module ---//
	samples.ExampleOnlineActivationAddConsumption(false, "your-consumption-license-product-code")

	//--- online activation using new LicenseHandler Module ---//
	samples.ExampleOnlineActivation(false, "your-online-product-code")

	//--- online floating feature functions using the new LicenseHandler module ---//
	samples.ExampleOnlineFloatingFeature(false, "your-online-floating-license-product-codet", "feature-code")
	samples.ExampleOnlineConsumptionFeature(false, "your-online-floating-license-product-codet", "feature-code")

	// --- air gap license activation --- //

	samples.ExampleAirGapActivationCodeGeneration(false, "product code", "airgap public key", "initialization code")
	samples.ExampleAirGapActivation(false, "product code", "airgap public key", "confirmation code", "path to license policy", "policy id")

	// --- trials, versions, installation files, users, product details, device var --- //
	samples.ExampleTrialKey(false, "your-trial-allowed-product-code")
	samples.ExampleGetVersions(false, "your-product-with-versions")
	samples.ExampleGetInstallFile(false, "your-product-with-install-file")
	samples.ExampleGetProductDetails(false, "your-product-code")
	samples.ExampleLicenseUser(false, "your-user-based-license", "email")
	samples.ExampleDeviceVarSendGet(false, "your-product-code")
}
