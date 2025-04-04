package samples

import (
	"encoding/json"
	"fmt"

	"gitlab.com/l3178/sdk-go/core/auth"
	"gitlab.com/l3178/sdk-go/core/models/types"
	"gitlab.com/l3178/sdk-go/license_manager"
)

func SetupClient(useOAuth bool, productCode string) (*license_manager.LicenseManager, *types.LicenseData, error) {

	config_file, err := ReadConfig()
	if err != nil {
		return nil, nil, err
	}

	productAuth, exists := config_file.Products[productCode]

	if !exists {
		return nil, nil, fmt.Errorf("product code '%s' not found in configuration", productCode)
	}

	// Example: Configuring LicenseManager with optional modules.
	//
	// This example demonstrates different ways to configure the LicenseManager by
	// adding optional CryptoProvider, DataLocation, and other modules.
	//
	// 1️. Basic Configuration (without additional modules):
	// ls, _ = license_manager.NewLicenseManager(
	//     config.ApiKey,
	//     config.SharedKey,
	//     productCode,
	//     auth.FromKey(productAuth.LicenseKey),
	// )
	//
	// 2️. With CryptoProvider:
	// ls, _ = license_manager.NewLicenseManager(
	//     config.ApiKey,
	//     config.SharedKey,
	//     productCode,
	//     auth.FromKey(productAuth.LicenseKey),
	//     license_manager.WithCryptoProvider(license_file.DefaultCryptoProvider{}),
	// )
	//
	// 3️. With DataLocation:
	// ls, _ = license_manager.NewLicenseManager(
	//     config.ApiKey,
	//     config.SharedKey,
	//     productCode,
	//     auth.FromKey(productAuth.LicenseKey),
	//     license_manager.WithDataLocation(license_file.DefaultDataLocation{}),
	// )
	//
	// 4. With Both CryptoProvider & DataLocation:
	// ls, _ = license_manager.NewLicenseManager(
	//     config.ApiKey,
	//     config.SharedKey,
	//     productCode,
	//     auth.FromKey(productAuth.LicenseKey),
	//     license_manager.WithCryptoProvider(license_file.DefaultCryptoProvider{}),
	//     license_client.WithDataLocation(license_file.DefaultDataLocation{}),
	// )
	//
	// 5. With Resty Logger:
	// ls, _ = license_manager.NewLicenseManager(
	//     config.ApiKey,
	//     config.SharedKey,
	//     productCode,
	//     auth.FromKey(productAuth.LicenseKey),
	//     license_manager.WithRestyLogger(&CustomLogger{}),
	// )
	//

	var ls *license_manager.LicenseManager
	if useOAuth {
		// don't forget to set up the crypto key in OAuth mode
		ls, _ = license_manager.NewLicenseManagerOAuth(config_file.ClientId, config_file.ClientSecret, config_file.CryptoProviderKey, productCode,
			auth.FromKey(productAuth.LicenseKey),
			license_manager.WithVerbose(config_file.Verbose),
			license_manager.WithVerifySignature(config_file.VerifySignature))
	} else {
		// in this mode, the crypto key is the same as the shared key. You can change it later
		ls, _ = license_manager.NewLicenseManager(config_file.ApiKey, config_file.SharedKey, productCode,
			auth.FromKey(productAuth.LicenseKey),
			license_manager.WithVerbose(config_file.Verbose),
			license_manager.WithVerifySignature(config_file.VerifySignature))
	}

	license_data := ls.LicenseData

	return ls, license_data, nil

}

func SetupClientWtithRestyCustom(useOAuth bool, productCode string) (*license_manager.LicenseManager, *types.LicenseData, error) {

	config_file, err := ReadConfig()
	if err != nil {
		return nil, nil, err
	}

	productAuth, exists := config_file.Products[productCode]

	if !exists {
		return nil, nil, fmt.Errorf("product code '%s' not found in configuration", productCode)
	}

	var ls *license_manager.LicenseManager
	if useOAuth {
		// don't forget to set up the crypto key in OAuth mode
		ls, _ = license_manager.NewLicenseManagerOAuth(config_file.ClientId, config_file.ClientSecret, config_file.CryptoProviderKey, productCode,
			auth.FromKey(productAuth.LicenseKey),
			license_manager.WithVerbose(config_file.Verbose),
			license_manager.WithVerifySignature(config_file.VerifySignature),
			license_manager.WithRestyLogger(&CustomLogger{}))
	} else {
		// in this mode, the crypto key is the same as the shared key. You can change it later
		ls, _ = license_manager.NewLicenseManager(config_file.ApiKey, config_file.SharedKey, productCode,
			auth.FromKey(productAuth.LicenseKey),
			license_manager.WithVerbose(config_file.Verbose),
			license_manager.WithVerifySignature(config_file.VerifySignature),
			license_manager.WithRestyLogger(&CustomLogger{}))
	}

	license_data := ls.LicenseData

	return ls, license_data, nil

}

func PrintlnModule(data interface{}) string {
	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		fmt.Println("Failed to Marshal data.")
		return ""
	} else {
		fmt.Println(string(jsonData))
		return string(jsonData)
	}
}
