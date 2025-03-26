package samples

import (
	"fmt"

	"gitlab.com/l3178/sdk-go/license_client"
)

func ExampleAirGapActivationLicenseClient(useOAuth bool, productCode, airgapPublicKey, initializationCode string) error {
	config, err := ReadConfig()
	if err != nil {
		return err
	}

	productAuth, exists := config.Products[productCode]
	if !exists {
		return fmt.Errorf("product code '%s' not found in configuration", productCode)
	}

	clientConfig, err := license_client.NewLicenseClientConfiguration(
		config.ApiKey,
		config.SharedKey,
		productCode,
	)

	if err != nil {
		fmt.Println("new client configuration error: ")
		fmt.Println(err)
	}
	clientConfig.Verbose = config.Verbose
	clientConfig.VerifySignature = config.VerifySignature

	client := license_client.NewLicenseClient(clientConfig)
	client.LicenseClientConfiguration.AirGapPublicKey = airgapPublicKey

	activation_code, err := client.AirgapInitialization(productAuth.LicenseKey, "/yv1jlUklkVJK9g+sAO4brAt5g4D0feJFtI+utRI3uA=")
	if err != nil {
		fmt.Println("activation code error: ")
		fmt.Println(err)
	}
	fmt.Println("activation code: ")
	fmt.Println(activation_code)

	return nil

}
