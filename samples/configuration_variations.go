package samples

import (
	"fmt"

	"github.com/exostellar/sdk-go/v2/core/auth"
	"github.com/exostellar/sdk-go/v2/crypto_provider"
	"github.com/exostellar/sdk-go/v2/data_handler"
	"github.com/exostellar/sdk-go/v2/license_handler"
	"github.com/exostellar/sdk-go/v2/logger"
)

// SetupLicenseHandlerWithStorage initializes a LicenseHandler with a configured file storage and crypto provider.
// This function demonstrates the required pattern for setting up and injecting custom storage and crypto providers
// into the LicenseHandler configuration. Although the default implementations are used here (DefaultFileStorage
// and DefaultCryptoProvider), the same pattern applies when using custom implementations.
//
// Depending on the useOAuth flag, it selects the appropriate key (OAuth CryptoProviderKey key or shared key) for encryption.

func SetupLicenseHandlerWithStorage(useOAuth bool, productCode string) (*license_handler.LicenseHandler, error) {

	config_file, err := ReadConfig()
	if err != nil {
		return nil, err
	}

	productAuth, exists := config_file.Products[productCode]

	if !exists {
		return nil, fmt.Errorf("product code '%s' not found in configuration", productCode)
	}

	storage := &data_handler.DefaultFileStorage{}
	crypto := crypto_provider.DefaultCryptoProvider{}
	if useOAuth {
		crypto.SetKey(config_file.CryptoProviderKey)
	} else {
		crypto.SetKey(config_file.SharedKey)
	}
	storage.SetCryptoProvider(&crypto)

	c := license_handler.LicenseHandlerConfig{
		ApiKey:      config_file.ApiKey,
		SharedKey:   config_file.SharedKey,
		ProductCode: productCode,
		AuthData:    auth.FromKey(productAuth.LicenseKey),
		OAuth:       useOAuth,
		Verbose:     logger.VERBOSE,
		Storage:     storage,
	}

	lh, err := license_handler.NewLicenseHandler(c)

	if err != nil {
		return nil, err
	}

	return lh, nil

}
