package samples

import (
	"encoding/json"
	"fmt"

	"gitlab.com/l3178/sdk-go/core/auth"
	"gitlab.com/l3178/sdk-go/crypto_provider"
	"gitlab.com/l3178/sdk-go/data_handler"
	"gitlab.com/l3178/sdk-go/license_client/license_handler"
	"gitlab.com/l3178/sdk-go/license_manager"
)

// func SetupHandler(useOAuth bool, productCode string) (*license_handler.LicenseHandler, error) {

// 	config_file, err := ReadConfig()
// 	if err != nil {
// 		return nil, err
// 	}

// 	productAuth, exists := config_file.Products[productCode]

// 	if !exists {
// 		return nil, fmt.Errorf("product code '%s' not found in configuration", productCode)
// 	}

// 	// fields that have to be filled in the handler config
// 	handlerConfig := license_handler.LicenseHandlerConfig{
// 		ApiKey:      config_file.ApiKey,
// 		SharedKey:   config_file.SharedKey,
// 		ProductCode: productCode,
// 		AuthData:    auth.FromKey(productAuth.LicenseKey),
// 	}

// 	// fields that are optional in the handler config include license manager
// 	// and storage. if they are apsent, the default
// 	// values will be used.

// 	// examples for these 2 values

// 	// we can set the license manager and/or storage in the config before passing
// 	// it to the NewLicenseHandler
// 	lm, _ := license_manager.NewLicenseManager(
// 		config_file.ApiKey,
// 		config_file.SharedKey,
// 		productCode,
// 		auth.FromKey(productAuth.LicenseKey),
// 		license_manager.WithHardwareId("ABC"),
// 		license_manager.WithVerbose(true),
// 	)

// 	// put the new manager in the license handler config
// 	handlerConfig.Manager = lm

// 	// now, same thing for storage
// 	cryptoProvider := crypto_provider.DefaultCryptoProvider{}
// 	cryptoProvider.SetKey(config_file.SharedKey)

// 	storage := data_handler.DefaultFileStorage{}
// 	storage.SetCryptoProvider(&cryptoProvider)

// 	//2. as a field in config
// 	*handlerConfig.Storage = storage

// 	lh, _ := license_handler.NewLicenseHandler(
// 		handlerConfig,
// 	)

// 	// if you are using OAuth as your method of authentication, you have carefully
// 	// do one of the following two configurations styles:
// 	// 1. you create the license manager using the NewLicenseManagerOAuth
// 	// method and put it in the Manger field in LicenseHander
// 	// 2. you add your basic OAuth information i.e. OAuth = true, ClientId,
// 	// ClientSecret, and CryptoProviderKey and pass the config object to NewLicenseHander
// 	// this will generate the default for license manager and storage. for storage, it
// 	// will use your provided CryptoProviderKey as the encryption key. You can also create
// 	// your own custom Storage object and pass it to the license hander.
// 	oauth_lm, _ := license_manager.NewLicenseManagerOAuth(
// 		config_file.ClientId,
// 		config_file.ClientSecret,
// 		productCode,
// 		auth.FromKey(productAuth.LicenseKey),
// 		license_manager.WithHardwareId("ABC"),
// 		license_manager.WithVerbose(true),
// 	)

// 	handlerConfig.Manager = oauth_lm

// 	oauth_cryptoProvider := crypto_provider.DefaultCryptoProvider{}
// 	oauth_cryptoProvider.SetKey(config_file.CryptoProviderKey)

// 	storage = data_handler.DefaultFileStorage{}
// 	storage.SetCryptoProvider(&cryptoProvider)

// 	*handlerConfig.Storage = storage
// 	lh, _ = license_handler.NewLicenseHandler(
// 		handlerConfig,
// 	)

// 	return lh, nil

// }

// SetupHandler initializes and returns a LicenseHandler for a given product code.
//
// It reads the config file, extracts authentication data, and constructs the
// LicenseHandler with sensible defaults — or with custom LicenseManager and
// Storage logic if needed. Both standard API key and OAuth flows are supported.
func SetupHandler(useOAuth bool, productCode string) (*license_handler.LicenseHandler, error) {
	// Load configuration
	config, err := ReadConfig()
	if err != nil {
		return nil, err
	}

	productAuth, exists := config.Products[productCode]
	if !exists {
		return nil, fmt.Errorf("product code '%s' not found in configuration", productCode)
	}

	// Base LicenseHandler config (required fields)
	handlerConfig := license_handler.LicenseHandlerConfig{
		ApiKey:      config.ApiKey,
		SharedKey:   config.SharedKey,
		ProductCode: productCode,
		AuthData:    auth.FromKey(productAuth.LicenseKey),
	}

	// ------------------------------
	// OPTIONAL: Custom Setup
	// ------------------------------

	// You can optionally provide a custom LicenseManager:
	customManager, _ := license_manager.NewLicenseManager(
		config.ApiKey,
		config.SharedKey,
		productCode,
		auth.FromKey(productAuth.LicenseKey),
		license_manager.WithHardwareId("ABC"),
		license_manager.WithVerbose(true),
	)
	handlerConfig.Manager = customManager

	// You can also customize Storage with your own CryptoProvider:
	customCrypto := crypto_provider.DefaultCryptoProvider{}
	customCrypto.SetKey(config.SharedKey)

	customStorage := data_handler.DefaultFileStorage{}
	customStorage.SetCryptoProvider(&customCrypto)

	handlerConfig.Storage = customStorage

	// ------------------------------
	// OAUTH MODE SUPPORT
	// ------------------------------

	if useOAuth {
		// When using OAuth, you must either:
		// 1. Construct and inject a custom LicenseManager using NewLicenseManagerOAuth
		// 2. Or pass relevant OAuth fields in config and let LicenseHandler handle setup

		oauthManager, _ := license_manager.NewLicenseManagerOAuth(
			config.ClientId,
			config.ClientSecret,
			productCode,
			auth.FromKey(productAuth.LicenseKey),
			license_manager.WithHardwareId("ABC"),
			license_manager.WithVerbose(true),
		)
		handlerConfig.Manager = oauthManager

		oauthCrypto := crypto_provider.DefaultCryptoProvider{}
		oauthCrypto.SetKey(config.CryptoProviderKey)

		oauthStorage := data_handler.DefaultFileStorage{}
		oauthStorage.SetCryptoProvider(&oauthCrypto)

		handlerConfig.Storage = oauthStorage
	}

	// Create and return the LicenseHandler
	lh, err := license_handler.NewLicenseHandler(handlerConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create LicenseHandler: %w", err)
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
