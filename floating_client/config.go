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

func NewFloatingClientConfiguration(url string) FloatingClientConfiguration {
	config := configuration.NewClientConfig(url, apiPrefix)

	cryptoProvider := crypto_provider.DefaultCryptoProvider{}
	cryptoProvider.SetKey("")

	return FloatingClientConfiguration{
		CoreConfiguration: config,
		CryptoProvider:    &cryptoProvider,
		DataLocation:      data_location.DefaultDataLocation{},
	}
}

func NewFloatingClientConfigurationCustom(cryptoProvider crypto_provider.CryptoProvider, dataLocation data_location.DataLocation, url string) FloatingClientConfiguration {
	config := configuration.NewClientConfig(url, apiPrefix)

	return FloatingClientConfiguration{
		CoreConfiguration: config,
		CryptoProvider:    cryptoProvider,
		DataLocation:      dataLocation,
	}
}
