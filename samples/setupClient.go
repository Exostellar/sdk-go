package samples

import (
	"encoding/json"
	"fmt"

	"gitlab.com/l3178/sdk-go/core/auth"
	"gitlab.com/l3178/sdk-go/core/models/objects"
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

	ls := license_service.NewLicenseService(config_file.ApiKey, config_file.SharedKey, productCode, auth.FromKey(productAuth.LicenseKey))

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
