package samples

import (
	"encoding/json"
	"fmt"

	"gitlab.com/l3178/sdk-go/core/auth"
	"gitlab.com/l3178/sdk-go/core/models/objects"
	"gitlab.com/l3178/sdk-go/license_service"
)

func SetupClient(useOAuth bool, productCode string) (*license_service.LicenseService, *objects.LicenseData, error) {

	config_file, err := ReadConfig()
	if err != nil {
		return nil, nil, err
	}

	productAuth, exists := config_file.Products[productCode]

	if !exists {
		return nil, nil, fmt.Errorf("product code '%s' not found in configuration", productCode)
	}

	var ls *license_service.LicenseService
	if useOAuth {
		// don't forget to set up the crypto key in OAuth mode
		ls = license_service.NewLicenseServiceOAuth(config_file.ClientId, config_file.ClientSecret, config_file.CryptoProviderKey, productCode,
			auth.FromKey(productAuth.LicenseKey),
			license_service.WithVerbose(config_file.Verbose),
			license_service.WithVerifySignature(config_file.VerifySignature))
	} else {
		// in this mode, the crypto key is the same as the shared key. You can change it later
		ls = license_service.NewLicenseService(config_file.ApiKey, config_file.SharedKey, productCode,
			auth.FromKey(productAuth.LicenseKey),
			license_service.WithVerbose(config_file.Verbose),
			license_service.WithVerifySignature(config_file.VerifySignature))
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
