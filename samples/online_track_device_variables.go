package samples

import (
	"context"
	"fmt"

	"gitlab.com/l3178/sdk-go/core/auth"
	core_request "gitlab.com/l3178/sdk-go/core/models/request"
	"gitlab.com/l3178/sdk-go/license_client"
	"gitlab.com/l3178/sdk-go/license_file"
)

func ExampleOnlineTrackDeviceVariables(productCode string) error {
	config, err := ReadConfig()
	if err != nil {
		return err
	}

	productAuth, exists := config.Products[productCode]
	if !exists {
		return fmt.Errorf("product code '%s' not found in configuration", productCode)
	}

	clientConfig := license_client.NewLicenseClientConfiguration(
		config.ApiKey,
		config.SharedKey,
		productCode,
		license_client.WithDataLocation(license_file.DefaultDataLocation{}),
	)

	clientConfig.Verbose = config.Verbose
	clientConfig.VerifySignature = config.VerifySignature

	client := license_client.NewLicenseClient(clientConfig)

	resp := client.TrackDeviceVariables(context.Background(), license_client.DeviceVariablesRequest{
		LicenseRequest: core_request.LicenseRequest{
			Product: productCode,
			Auth:    auth.FromKey(productAuth.LicenseKey),
			// Auth: auth.FromUsername(productAuth.Username, productAuth.Password),
		},
		Variables: map[string]string{"name": "abc"},
	})
	fmt.Println(resp)

	return nil

}
