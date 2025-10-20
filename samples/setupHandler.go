package samples

import (
	"encoding/json"
	"fmt"

	"github.com/exostellar/sdk-go/v2/core/auth"
	"github.com/exostellar/sdk-go/v2/license_handler"
	"github.com/exostellar/sdk-go/v2/logger"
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

// in the samples provided in this repo, we are using a config.yaml file to store our configurations
// including keys and oauth credentials, etc, and also license credentials. So, you will first put
// the license credentials in the config file and then spcifiy in this function the product code of the license
// that you want to work with in this sample.
func SetupLicenseHandler(useOAuth bool, productCode string) (*license_handler.LicenseHandler, error) {

	config_file, err := ReadConfig()
	if err != nil {
		return nil, err
	}

	productAuth, exists := config_file.Products[productCode]

	if !exists {
		return nil, fmt.Errorf("product code '%s' not found in configuration", productCode)
	}

	c := license_handler.LicenseHandlerConfig{
		ApiKey:            config_file.ApiKey,
		SharedKey:         config_file.SharedKey,
		ClientId:          config_file.ClientId,
		ClientSecret:      config_file.ClientSecret,
		CryptoProviderKey: config_file.CryptoProviderKey,
		ProductCode:       productCode,
		AuthData:          auth.FromKey(productAuth.LicenseKey),
		OAuth:             useOAuth,
		Verbose:           logger.VERBOSE,
	}

	lh, err := license_handler.NewLicenseHandler(c)

	if err != nil {
		return nil, err
	}

	return lh, nil

}

func SetupLicenseHandlerWtithRestyCustom(useOAuth bool, productCode string) (*license_handler.LicenseHandler, error) {

	config_file, err := ReadConfig()
	if err != nil {
		return nil, err
	}

	productAuth, exists := config_file.Products[productCode]

	if !exists {
		return nil, fmt.Errorf("product code '%s' not found in configuration", productCode)
	}

	c := license_handler.LicenseHandlerConfig{
		ApiKey:            config_file.ApiKey,
		SharedKey:         config_file.SharedKey,
		ClientId:          config_file.ClientId,
		ClientSecret:      config_file.ClientSecret,
		CryptoProviderKey: config_file.CryptoProviderKey,
		ProductCode:       productCode,
		AuthData:          auth.FromKey(productAuth.LicenseKey),
		OAuth:             useOAuth,
	}

	lh, err := license_handler.NewLicenseHandler(c)

	if err != nil {
		return nil, err
	}

	return lh, nil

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
