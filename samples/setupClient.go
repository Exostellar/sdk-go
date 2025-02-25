package samples

import (
	"encoding/json"
	"fmt"

	"gitlab.com/l3178/sdk-go/core/auth"
	"gitlab.com/l3178/sdk-go/core/models/objects"
	"gitlab.com/l3178/sdk-go/license_file"
	"gitlab.com/l3178/sdk-go/license_service"
)

func SetupClient(productCode string) (*license_service.LicenseService, *objects.LicenseData, error) {

	config_file, err := ReadConfig()
	if err != nil {
		return nil, nil, err
	}

	productAuth, exists := config_file.Products[productCode]

	if !exists {
		return nil, nil, fmt.Errorf("product code '%s' not found in configuration", productCode)
	}

	ls := license_service.LicenseService{}

	license_data := &objects.LicenseData{
		AuthenticationData: auth.FromKey(productAuth.LicenseKey),
	}

	ls.LicenseData = license_data

	cryptoProvider := license_file.DefaultCryptoProvider{}

	err = ls.Configure(config_file.IsOauth, config_file.ClientId, config_file.ClientSecret, config_file.CryptoProviderKey, config_file.ApiKey, config_file.SharedKey, productCode, true, true, true, &cryptoProvider, license_file.DefaultDataLocation{}, 48, 1)

	if err != nil {
		return nil, nil, err
	}

	return &ls, license_data, nil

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
