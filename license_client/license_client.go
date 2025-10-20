package license_client

import (
	"github.com/exostellar/sdk-go/v2/core/client"
)

type LicenseClient struct {
	c *client.Client
	*LicenseClientConfiguration
}

func NewLicenseClient(config *LicenseClientConfiguration) *LicenseClient {
	license_client := LicenseClient{
		c:                          client.NewClient(config, config.RestyVerbose, config.RestyLogger),
		LicenseClientConfiguration: config,
	}
	return &license_client
}

// type AirgapClient struct {
// 	LicenseClient
// 	PublicKey string
// }

// func NewAirgapClient(config LicenseClientConfiguration, publicKey string) AirgapClient {
// 	lc := NewLicenseClient(config)
// 	return AirgapClient{
// 		LicenseClient: lc,
// 		PublicKey:     publicKey,
// 	}
// }
