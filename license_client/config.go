package license_client

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"time"

	"github.com/go-resty/resty/v2"
	"github.com/exostellar/sdk-go/v2/core/client"
	"github.com/exostellar/sdk-go/v2/core/configuration"
)

const (
	DefaultBaseUrl   = "https://api.licensespring.com"
	DefaultApiPrefix = "/api/v4/"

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

func (config LicenseClientConfiguration) AuthHeader(authMode string, date time.Time) (string, error) {

	if authMode == client.OauthAuthMode {
		token, err := config.FetchOAuthToken(context.Background())
		if err != nil {
			return "", err
		} else {
			return "Bearer " + token, nil
		}
	}

	dateStr := date.Format(dateFormat)
	signatureString := fmt.Sprintf("%s\ndate: %s", signaturePrefix, dateStr)

	encoder := hmac.New(sha256.New, []byte(config.SharedKey))
	encoder.Write([]byte(signatureString))
	encodedSignature := base64.StdEncoding.EncodeToString(encoder.Sum(nil))

	return fmt.Sprintf("algorithm=\"%s\",headers=\"%s\",signature=\"%s\",apikey=\"%s\"",
		algorithm, headers, encodedSignature, config.ApiKey), nil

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

func WithRestyLogger(restyLogger resty.Logger) ConfigurationOption {
	return func(c *LicenseClientConfiguration) {
		c.RestyLogger = func(c *resty.Client) {
			c.SetLogger(restyLogger)
		}
	}
}
