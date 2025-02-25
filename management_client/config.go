package management_client

import (
	"fmt"
	"time"

	"gitlab.com/l3178/sdk-go/core/configuration"
)

const (
	baseUrl   = "https://saas.licensespring.com"
	apiPrefix = "/api/v1/"
)

type ManagementClientConfiguration struct {
	*configuration.CoreConfiguration
	ManagementKey string
}

func (config ManagementClientConfiguration) IsOauthAuth() bool {
	return false
}

func (config ManagementClientConfiguration) AuthHeader(authMode string, _ time.Time) string {
	return fmt.Sprintf("Api-Key %s", config.ManagementKey)
}

func (config ManagementClientConfiguration) UrlPrefix() string {
	return config.CoreConfiguration.UrlPrefix()
}

func NewManagementClientConfiguration(managementKey string) ManagementClientConfiguration {
	config := configuration.NewClientConfig(baseUrl, apiPrefix)

	return ManagementClientConfiguration{
		CoreConfiguration: config,
		ManagementKey:     managementKey,
	}
}
