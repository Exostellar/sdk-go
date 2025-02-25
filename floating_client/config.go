package floating_client

import (
	"time"

	"gitlab.com/l3178/sdk-go/core/configuration"
	"gitlab.com/l3178/sdk-go/license_file"
)

const (
	apiPrefix = "/api/v4/floating"
)

type FloatingClientConfiguration struct {
	*configuration.CoreConfiguration
	CryptoProvider license_file.CryptoProvider
	DataLocation   license_file.DataLocation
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

	cryptoProvider := license_file.DefaultCryptoProvider{}
	cryptoProvider.SetKey("")

	return FloatingClientConfiguration{
		CoreConfiguration: config,
		CryptoProvider:    &cryptoProvider,
		DataLocation:      license_file.DefaultDataLocation{},
	}
}

func NewFloatingClientConfigurationCustom(cryptoProvider license_file.CryptoProvider, dataLocation license_file.DataLocation, url string) FloatingClientConfiguration {
	config := configuration.NewClientConfig(url, apiPrefix)

	return FloatingClientConfiguration{
		CoreConfiguration: config,
		CryptoProvider:    cryptoProvider,
		DataLocation:      dataLocation,
	}
}
