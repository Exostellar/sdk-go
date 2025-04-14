package samples

import (
	"encoding/json"
	"fmt"

	"gitlab.com/l3178/sdk-go/core/auth"
	"gitlab.com/l3178/sdk-go/core/models/types"
	"gitlab.com/l3178/sdk-go/license_client/license_handler"
)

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
// 2. With Resty Logger:
// ls, _ = license_manager.NewLicenseManager(
//     config.ApiKey,
//     config.SharedKey,
//     productCode,
//     auth.FromKey(productAuth.LicenseKey),
//     license_manager.WithRestyLogger(&CustomLogger{}),
// )
//

func SetupClient(useOAuth bool, productCode string) (*license_handler.LicenseHandler, *types.LicenseData, error) {

	config_file, err := ReadConfig()
	if err != nil {
		return nil, nil, err
	}

	productAuth, exists := config_file.Products[productCode]

	if !exists {
		return nil, nil, fmt.Errorf("product code '%s' not found in configuration", productCode)
	}

	c := license_handler.LicenseHandlerConfig{
		ApiKey:      config_file.ApiKey,
		SharedKey:   config_file.SharedKey,
		ProductCode: productCode,
		AuthData:    auth.FromKey(productAuth.LicenseKey),
		OAuth:       useOAuth,
	}

	lh, _ := license_handler.NewLicenseHandler(c)

	license_data := lh.LicenseManager.LicenseData

	return lh, license_data, nil

}

func SetupClientWtithRestyCustom(useOAuth bool, productCode string) (*license_handler.LicenseHandler, *types.LicenseData, error) {

	config_file, err := ReadConfig()
	if err != nil {
		return nil, nil, err
	}

	productAuth, exists := config_file.Products[productCode]

	if !exists {
		return nil, nil, fmt.Errorf("product code '%s' not found in configuration", productCode)
	}

	c := license_handler.LicenseHandlerConfig{
		ApiKey:      config_file.ApiKey,
		SharedKey:   config_file.SharedKey,
		ProductCode: productCode,
		AuthData:    auth.FromKey(productAuth.LicenseKey),
		OAuth:       useOAuth,
	}

	lh, _ := license_handler.NewLicenseHandler(c)

	license_data := lh.LicenseManager.LicenseData

	return lh, license_data, nil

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
