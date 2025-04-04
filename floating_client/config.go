package floating_client

import (
	"time"

	"gitlab.com/l3178/sdk-go/core/configuration"
	"gitlab.com/l3178/sdk-go/crypto_provider"
	"gitlab.com/l3178/sdk-go/data_location"
)

const (
	apiPrefix = "/api/v4/floating"
)

type FloatingClientConfiguration struct {
	*configuration.CoreConfiguration
	CryptoProvider crypto_provider.CryptoProvider
	DataLocation   data_location.DataLocation
}

func (config FloatingClientConfiguration) IsOauthAuth() bool {
	return false
}

func (config FloatingClientConfiguration) AuthHeader(authMode string, date time.Time) string {
	return ""
}

func (config FloatingClientConfiguration) UrlPrefix() string {
	return config.CoreConfiguration.UrlPrefix()
}

type ConfigurationOption func(*FloatingClientConfiguration)

func WithCryptoProvider(cryptoProvider crypto_provider.CryptoProvider) ConfigurationOption {
	return func(c *FloatingClientConfiguration) {
		c.CryptoProvider = cryptoProvider
	}
}

func WithDataLocation(dataLocation data_location.DataLocation) ConfigurationOption {
	return func(c *FloatingClientConfiguration) {
		c.DataLocation = dataLocation
	}
}

// NewFloatingClientConfiguration creates a new FloatingClientConfiguration instance with default settings.
// It initializes the core configuration and applies optional configuration options.
//
// Parameters:
// - url
// - opts: Optional configuration parameters (e.g., custom CryptoProvider, DataLocation).
//
// Returns:
// A configured FloatingClientConfiguration instance.
//
// Example usage:
//
//	clientConfig := NewFloatingClientConfiguration(
//	    url,
//	    license_client.WithCryptoProvider(license_file.DefaultCryptoProvider{}),
//	    license_client.WithDataLocation(license_file.DefaultDataLocation{}),
//	)
func NewFloatingClientConfiguration(url string, opts ...ConfigurationOption) FloatingClientConfiguration {
	config := configuration.NewClientConfig(url, apiPrefix)

	cryptoProvider := crypto_provider.DefaultCryptoProvider{}
	cryptoProvider.SetKey("")

	floatingConfig := FloatingClientConfiguration{
		CoreConfiguration: config,
		CryptoProvider:    &cryptoProvider,
		DataLocation:      data_location.DefaultDataLocation{},
	}

	for _, option := range opts {
		if option != nil {
			option(&floatingConfig)
		}
	}
	return floatingConfig

}

// Deprecated: Use NewFloatingClientConfiguration with configuration options instead.
func NewFloatingClientConfigurationCustom(cryptoProvider crypto_provider.CryptoProvider, dataLocation data_location.DataLocation, url string) FloatingClientConfiguration {
	config := configuration.NewClientConfig(url, apiPrefix)

	return FloatingClientConfiguration{
		CoreConfiguration: config,
		CryptoProvider:    cryptoProvider,
		DataLocation:      dataLocation,
	}
}
