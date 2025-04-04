package license_client

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"time"

	"github.com/go-resty/resty/v2"
	"gitlab.com/l3178/sdk-go/core/client"
	"gitlab.com/l3178/sdk-go/core/configuration"
	"gitlab.com/l3178/sdk-go/crypto_provider"
	"gitlab.com/l3178/sdk-go/data_location"
	"gitlab.com/l3178/sdk-go/hardware_id"
)

const (
	baseUrl   = "https://api.licensespring.com"
	apiPrefix = "/api/v4/"

	signaturePrefix = "licenseSpring"
	headers         = "date"
	algorithm       = "hmac-sha256"
	dateFormat      = time.RFC1123

	OauthAuthMode  = "oauth"
	APIKeyAuthMode = "APIKey"
	NoAuthMode     = "None"
)

type LicenseClientConfiguration struct {
	*configuration.CoreConfiguration
	CryptoProvider crypto_provider.CryptoProvider
	DataLocation   data_location.DataLocation

	ApiKey    string
	SharedKey string

	IsOauth           bool
	OauthClientID     string
	OauthClientSecret string
	OauthToken        string
	OauthTokenExpiry  *time.Time

	ServerPublicKey string

	ProductCode string
	HardwareId  string

	AppName    string
	AppVersion string

	VerifySignature bool

	RestyLogger client.RestyClientOption

	GracePeriod     int
	SyncPeriod      int
	EnableGuardFile bool
	AirGapPublicKey string
}

func (config LicenseClientConfiguration) IsOauthAuth() bool {
	return config.IsOauth
}

func (config LicenseClientConfiguration) AuthHeader(authMode string, date time.Time) string {

	if authMode == client.OauthAuthMode {
		token, err := config.FetchOAuthToken(context.Background())
		if err != nil {
			return ""
		} else {
			return "Bearer " + token
		}
	}

	dateStr := date.Format(dateFormat)
	signatureString := fmt.Sprintf("%s\ndate: %s", signaturePrefix, dateStr)

	encoder := hmac.New(sha256.New, []byte(config.SharedKey))
	encoder.Write([]byte(signatureString))
	encodedSignature := base64.StdEncoding.EncodeToString(encoder.Sum(nil))

	return fmt.Sprintf("algorithm=\"%s\",headers=\"%s\",signature=\"%s\",apikey=\"%s\"",
		algorithm, headers, encodedSignature, config.ApiKey)

}

func (config LicenseClientConfiguration) OfflineLicenseSignature(dateStr string, authData Auth) string {

	signingKey := authData.Key
	if authData.Username != "" {
		signingKey = authData.Username
	}

	var apiOrClientId, sharedKeyOrClientSecret string
	if config.IsOauthAuth() {
		apiOrClientId = config.OauthClientID
		sharedKeyOrClientSecret = config.OauthClientSecret
	} else {
		apiOrClientId = config.ApiKey
		sharedKeyOrClientSecret = config.SharedKey
	}

	signatureString := fmt.Sprintf("%s\ndate: %s\n%s\n%s\n%s",
		signaturePrefix, dateStr, signingKey, config.HardwareId, apiOrClientId)

	encoder := hmac.New(sha256.New, []byte(sharedKeyOrClientSecret))
	encoder.Write([]byte(signatureString))
	return base64.StdEncoding.EncodeToString(encoder.Sum(nil))
}

func (config LicenseClientConfiguration) UrlPrefix() string {
	return config.CoreConfiguration.UrlPrefix()
}

type ConfigurationOption func(*LicenseClientConfiguration)

func WithCryptoProvider(cryptoProvider crypto_provider.CryptoProvider) ConfigurationOption {
	return func(c *LicenseClientConfiguration) {
		c.CryptoProvider = cryptoProvider
	}
}

func WithDataLocation(dataLocation data_location.DataLocation) ConfigurationOption {
	return func(c *LicenseClientConfiguration) {
		c.DataLocation = dataLocation
	}
}

func WithRestyLogger(restyLogger resty.Logger) ConfigurationOption {
	return func(c *LicenseClientConfiguration) {
		c.RestyLogger = func(c *resty.Client) {
			c.SetLogger(restyLogger)
		}
	}
}

// NewLicenseClientConfiguration creates a new LicenseClientConfiguration instance with default settings.
// It initializes the core configuration, generates a hardware ID, and applies optional configuration options.
//
// Parameters:
// - apiKey: The API key for authentication.
// - sharedKey: The shared key for secure communication.
// - productCode: The product code associated with the license.
// - opts: Optional configuration parameters (e.g., custom CryptoProvider, DataLocation).
//
// Returns:
// A configured LicenseClientConfiguration instance.
//
// Example usage:
//
//	clientConfig := NewLicenseClientConfiguration(
//	    config.ApiKey,
//	    config.SharedKey,
//	    productCode,
//	    license_client.WithCryptoProvider(license_file.DefaultCryptoProvider{}),
//	    license_client.WithDataLocation(license_file.DefaultDataLocation{}),
//	)
func NewLicenseClientConfiguration(apiKey, sharedKey, productCode string) (LicenseClientConfiguration, error) {
	config := configuration.NewClientConfig(baseUrl, apiPrefix)

	var err error
	hardwareId, err := hardware_id.DefaultHardwareId()
	if err != nil {
		err = fmt.Errorf("error retrieving default hardware id: %w", err)
	}

	cryptoProvider := crypto_provider.DefaultCryptoProvider{}
	cryptoProvider.SetKey(sharedKey)

	return LicenseClientConfiguration{
		CryptoProvider:    &cryptoProvider,
		DataLocation:      data_location.DefaultDataLocation{},
		CoreConfiguration: config,
		IsOauth:           false,
		ApiKey:            apiKey,
		SharedKey:         sharedKey,
		ProductCode:       productCode,
		HardwareId:        hardwareId,
		VerifySignature:   true,
		GracePeriod:       48,
	}, err
}

func NewLicenseClientConfigurationOAuth(clientId, clientSecret, cryptoKey, productCode string) (LicenseClientConfiguration, error) {

	config := configuration.NewClientConfig(baseUrl, apiPrefix)

	var err error
	hardwareId, err := hardware_id.DefaultHardwareId()
	if err != nil {
		err = fmt.Errorf("error retrieving default hardware id: %w", err)
	}

	cryptoProvider := crypto_provider.DefaultCryptoProvider{}
	cryptoProvider.SetKey(cryptoKey)

	return LicenseClientConfiguration{
		CryptoProvider:    &cryptoProvider,
		DataLocation:      data_location.DefaultDataLocation{},
		CoreConfiguration: config,
		IsOauth:           true,
		OauthClientID:     clientId,
		OauthClientSecret: clientSecret,
		ProductCode:       productCode,
		HardwareId:        hardwareId,
		VerifySignature:   true,
		GracePeriod:       48,
	}, err
}
