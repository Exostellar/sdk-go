package license_client

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"time"

	"github.com/denisbrodbeck/machineid"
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

	OauthAuthMode  = "oauth"
	APIKeyAuthMode = "APIKey"
	NoAuthMode     = "None"
)

type LicenseClientConfiguration struct {
	*configuration.CoreConfiguration
	CryptoProvider license_file.CryptoProvider
	DataLocation   license_file.DataLocation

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

	GracePeriod     int
	SyncPeriod      int
	EnableGuardFile bool
}

func (config LicenseClientConfiguration) AuthHeader(authMode string, date time.Time) string {

	if authMode == OauthAuthMode {
		// todo: licenseClient.FetchOAuthToken
		return ""
	} else {
		dateStr := date.Format(dateFormat)
		signatureString := fmt.Sprintf("%s\ndate: %s", signaturePrefix, dateStr)

		encoder := hmac.New(sha256.New, []byte(config.SharedKey))
		encoder.Write([]byte(signatureString))
		encodedSignature := base64.StdEncoding.EncodeToString(encoder.Sum(nil))

		return fmt.Sprintf("algorithm=\"%s\",headers=\"%s\",signature=\"%s\",apikey=\"%s\"",
			algorithm, headers, encodedSignature, config.ApiKey)
	}
}

func (config LicenseClientConfiguration) OfflineLicenseSignature(date time.Time, authData Auth) string {

	signingKey := authData.Key
	if authData.Username != "" {
		signingKey = authData.Username
	}

	dateStr := date.Format(dateFormat)
	signatureString := fmt.Sprintf("%s\ndate: %s\n%s\n%s\n%s",
		signaturePrefix, dateStr, signingKey, config.HardwareId, config.ApiKey)

	encoder := hmac.New(sha256.New, []byte(config.SharedKey))
	encoder.Write([]byte(signatureString))
	return base64.StdEncoding.EncodeToString(encoder.Sum(nil))
}

func (config LicenseClientConfiguration) UrlPrefix() string {
	return config.CoreConfiguration.UrlPrefix()
}

func NewLicenseClientConfiguration(apiKey, sharedKey, productCode string) LicenseClientConfiguration {
	config := configuration.NewClientConfig(baseUrl, apiPrefix)

	hardwareId, _ := machineid.ProtectedID(configuration.SdkName)

	return LicenseClientConfiguration{
		CryptoProvider:    license_file.DefaultCryptoProvider{},
		DataLocation:      license_file.DefaultDataLocation{},
		CoreConfiguration: config,
		ApiKey:            apiKey,
		SharedKey:         sharedKey,
		ProductCode:       productCode,
		HardwareId:        hardwareId,
		VerifySignature:   true,
		GracePeriod:       48,
	}
}

func NewLicenseClientConfigurationCustom(cryptoProvider license_file.CryptoProvider, dataLocation license_file.DataLocation, apiKey, sharedKey, productCode string, gracePeriod, syncPeriond int) LicenseClientConfiguration {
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
		GracePeriod:       gracePeriod,
		SyncPeriod:        syncPeriond,
	}
}
