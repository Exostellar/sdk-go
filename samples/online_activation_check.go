package samples

import (
	"context"
	"fmt"

	"gitlab.com/l3178/sdk-go/core/auth"
	core_request "gitlab.com/l3178/sdk-go/core/models/request"
	"gitlab.com/l3178/sdk-go/license_client"
)

func ExampleOnlineActivationCheck(productCode string) error {
	config, err := ReadConfig()
	if err != nil {
		return err
	}

	productAuth, exists := config.Products[productCode]
	if !exists {
		return fmt.Errorf("product code '%s' not found in configuration", productCode)
	}

	// Example: Configuring LicenseClient with optional modules.
	//
	// This example demonstrates different ways to configure the LicenseClient by
	// adding optional CryptoProvider and DataLocation modules.
	//
	// 1️. Basic Configuration (without additional modules):
	// clientConfig := license_client.NewLicenseClientConfiguration(
	//     config.ApiKey,
	//     config.SharedKey,
	//     productCode,
	// )
	//
	// 2️. With CryptoProvider:
	// clientConfig := license_client.NewLicenseClientConfiguration(
	//     config.ApiKey,
	//     config.SharedKey,
	//     productCode,
	//     license_client.WithCryptoProvider(license_file.DefaultCryptoProvider{}),
	// )
	//
	// 3️. With DataLocation:
	// clientConfig := license_client.NewLicenseClientConfiguration(
	//     config.ApiKey,
	//     config.SharedKey,
	//     productCode,
	//     license_client.WithDataLocation(license_file.DefaultDataLocation{}),
	// )
	//
	// 4. With Both CryptoProvider & DataLocation:
	// clientConfig := license_client.NewLicenseClientConfiguration(
	//     config.ApiKey,
	//     config.SharedKey,
	//     productCode,
	//     license_client.WithCryptoProvider(license_file.DefaultCryptoProvider{}),
	//     license_client.WithDataLocation(license_file.DefaultDataLocation{}),
	// )
	//
	clientConfig := license_client.NewLicenseClientConfiguration(
		config.ApiKey,
		config.SharedKey,
		productCode,
	)
	clientConfig.Verbose = config.Verbose
	clientConfig.VerifySignature = config.VerifySignature

	client := license_client.NewLicenseClient(clientConfig)

	resp := client.ActivateLicense(context.Background(), license_client.ActivationRequest{
		LicenseRequest: core_request.LicenseRequest{
			Product: productCode,
			Auth:    auth.FromKey(productAuth.LicenseKey),
			// Auth: auth.FromUsername(productAuth.Username, productAuth.Password),
		},
	})
	fmt.Println(resp.Error)
	fmt.Println(string(resp.Payload))

	local_resp := client.LocalLicenseCheck(context.Background(), license_client.LocalLicenseCheckRequest{Product: productCode})
	fmt.Println("Local Check Error: ", local_resp.Error)
	fmt.Println("Local Check Payload: ", string(local_resp.Payload))
	fmt.Println("Local Check Value: ", local_resp.Value)

	resp2 := client.CheckLicense(context.Background(), license_client.ActivationRequest{
		LicenseRequest: core_request.LicenseRequest{
			Product: productCode,
			Auth:    auth.FromKey(productAuth.LicenseKey),
			// Auth: auth.FromUsername(productAuth.Username, productAuth.Password),
		},
	})
	fmt.Println(resp2.Error)
	fmt.Println(string(resp2.Payload))

	local_resp = client.LocalLicenseCheck(context.Background(), license_client.LocalLicenseCheckRequest{Product: productCode})
	fmt.Println("Local Check Error: ", local_resp.Error)
	fmt.Println("Local Check Payload: ", string(local_resp.Payload))
	fmt.Println("Local Check Value: ", local_resp.Value)

	return nil

}
