package samples

import (
	"context"
	"fmt"

	"gitlab.com/l3178/sdk-go/core/auth"
	"gitlab.com/l3178/sdk-go/core/models/types"
	"gitlab.com/l3178/sdk-go/hardware_id"
	"gitlab.com/l3178/sdk-go/license_manager"
)

func ExampleOnlineActivationWithNewHardwareID(useOAuth bool, productCode string) error {

	config_file, err := ReadConfig()
	if err != nil {
		return err
	}

	productAuth, exists := config_file.Products[productCode]

	if !exists {
		return fmt.Errorf("product code '%s' not found in configuration", productCode)
	}

	custom_hardware_id, _ := hardware_id.GenerateHardwareId(0)

	var ls *license_manager.LicenseManager
	if useOAuth {
		// don't forget to set up the crypto key in OAuth mode
		ls, _ = license_manager.NewLicenseManagerOAuth(config_file.ClientId, config_file.ClientSecret, config_file.CryptoProviderKey, productCode,
			auth.FromKey(productAuth.LicenseKey),
			license_manager.WithVerbose(config_file.Verbose),
			license_manager.WithVerifySignature(config_file.VerifySignature),
			license_manager.WithHardwareId(custom_hardware_id))
	} else {
		// in this mode, the crypto key is the same as the shared key. You can change it later
		ls, _ = license_manager.NewLicenseManager(config_file.ApiKey, config_file.SharedKey, productCode,
			auth.FromKey(productAuth.LicenseKey),
			license_manager.WithVerbose(config_file.Verbose),
			license_manager.WithVerifySignature(config_file.VerifySignature),
			license_manager.WithHardwareId(custom_hardware_id))
	}

	ctx := context.Background()
	var ld *types.LicenseData
	ld, err = ls.ActivateLicense(ctx)
	if err != nil {
		return err
	}
	fmt.Println("License Data obtained from Activation: ")
	PrintlnModule(ld)

	fmt.Println("hardware ID:")
	fmt.Println(ld.HardwareID)

	return nil

}
