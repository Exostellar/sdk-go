package license_client

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"time"

	"github.com/denisbrodbeck/machineid"
	"github.com/go-resty/resty/v2"
	"gitlab.com/l3178/sdk-go/core/client"
	"gitlab.com/l3178/sdk-go/core/configuration"
	"gitlab.com/l3178/sdk-go/license_file"
)

const (
	baseUrl   = "https://api.licensespring.com"
	apiPrefix = "/api/v4/"

	signaturePrefix = "licenseSpring"
	headers         = "date"
	algorithm       = "hmac-sha256"
	dateFormat      = time.RFC1123
)

type LicenseClientConfiguration struct {
	*configuration.CoreConfiguration
	CryptoProvider license_file.CryptoProvider
	DataLocation   license_file.DataLocation

	ApiKey    string
	SharedKey string

	ServerPublicKey string

	ProductCode string
	HardwareId  string

	AppName    string
	AppVersion string

	VerifySignature bool

	RestyLogger client.RestyClientOption
}

func (config LicenseClientConfiguration) AuthHeader(date time.Time) string {
	dateStr := date.Format(dateFormat)
	signatureString := fmt.Sprintf("%s\ndate: %s", signaturePrefix, dateStr)

	encoder := hmac.New(sha256.New, []byte(config.SharedKey))
	encoder.Write([]byte(signatureString))
	encodedSignature := base64.StdEncoding.EncodeToString(encoder.Sum(nil))

	return fmt.Sprintf("algorithm=\"%s\",headers=\"%s\",signature=\"%s\",apikey=\"%s\"",
		algorithm, headers, encodedSignature, config.ApiKey)
}

func (config LicenseClientConfiguration) OfflineLicenseSignature(date time.Time, licenseKey string) string {
	dateStr := date.Format(dateFormat)
	signatureString := fmt.Sprintf("%s\ndate: %s\n%s\n%s\n%s",
		signaturePrefix, dateStr, licenseKey, config.HardwareId, config.ApiKey)

	encoder := hmac.New(sha256.New, []byte(config.SharedKey))
	encoder.Write([]byte(signatureString))
	return base64.StdEncoding.EncodeToString(encoder.Sum(nil))
}

func (config LicenseClientConfiguration) UrlPrefix() string {
	return config.CoreConfiguration.UrlPrefix()
}

type ConfigurationOption func(*LicenseClientConfiguration)

func WithCryptoProvider(cryptoProvider license_file.CryptoProvider) ConfigurationOption {
	return func(c *LicenseClientConfiguration) {
		c.CryptoProvider = cryptoProvider
	}
}

func WithDataLocation(dataLocation license_file.DataLocation) ConfigurationOption {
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
func NewLicenseClientConfiguration(apiKey, sharedKey, productCode string, opts ...ConfigurationOption) LicenseClientConfiguration {
	config := configuration.NewClientConfig(baseUrl, apiPrefix)

	hardwareId, _ := machineid.ProtectedID(configuration.SdkName)

	clientConfig := LicenseClientConfiguration{
		CryptoProvider:    license_file.DefaultCryptoProvider{},
		DataLocation:      license_file.DefaultDataLocation{},
		CoreConfiguration: config,
		ApiKey:            apiKey,
		SharedKey:         sharedKey,
		ProductCode:       productCode,
		HardwareId:        hardwareId,
		VerifySignature:   true,
	}

	for _, option := range opts {
		if option != nil {
			option(&clientConfig)
		}
	}
	return clientConfig
}

// Deprecated: Use NewLicenseClientConfiguration with configuration options instead.
func NewLicenseClientConfigurationCustom(cryptoProvider license_file.CryptoProvider, dataLocation license_file.DataLocation, apiKey, sharedKey, productCode string) LicenseClientConfiguration {
	config := configuration.NewClientConfig(baseUrl, apiPrefix)

	hardwareId, _ := machineid.ProtectedID(configuration.SdkName)

	return LicenseClientConfiguration{
		CryptoProvider:    cryptoProvider,
		DataLocation:      dataLocation,
		CoreConfiguration: config,
		ApiKey:            apiKey,
		SharedKey:         sharedKey,
		ProductCode:       productCode,
		HardwareId:        hardwareId,
		VerifySignature:   true,
	}
}
