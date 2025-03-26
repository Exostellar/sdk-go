package samples

import (
	"context"
	"fmt"

	"gitlab.com/l3178/sdk-go/core/auth"
	core_request "gitlab.com/l3178/sdk-go/core/models/request"
	"gitlab.com/l3178/sdk-go/license_client"
)

// To be used WITHOUT OAuth.
// This sample uses the deprecated functions for offline license activation.
// These modules were not updated to support OAuth
func ExampleOfflineActivationAndLocalCheck(productCode string) error {
	config, err := ReadConfig()
	if err != nil {
		return err
	}

	// Get the ProductAuth details for the given product code.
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

	activationRequest := license_client.ActivationRequest{
		LicenseRequest: core_request.LicenseRequest{
			Product: productCode,
			Auth:    auth.FromKey(productAuth.LicenseKey),
		},
	}

	offlineReq := client.GenerateOfflineLicenseRequest(activationRequest, license_client.OfflineActivationRequest)

	ctx := context.Background()
	resp := client.ActivateOffline(ctx, offlineReq.Value)

	fmt.Println("Error:", resp.Error)
	fmt.Println("Payload:", string(resp.Payload))

	resp2 := client.LocalLicenseCheck(context.Background(), license_client.LocalLicenseCheckRequest{Product: productCode})
	fmt.Println("Local Check Error: ", resp2.Error)
	fmt.Println("Local Check Payload: ", string(resp2.Payload))
	fmt.Println("Local Check Value: ", resp2.Value)

	return nil
}
