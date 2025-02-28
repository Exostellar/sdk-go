package license_client

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"time"

	"github.com/denisbrodbeck/machineid"
	"github.com/go-resty/resty/v2"
	"github.com/pkg/errors"
	"gitlab.com/l3178/sdk-go/core/client"
	"gitlab.com/l3178/sdk-go/core/configuration"
	"gitlab.com/l3178/sdk-go/core/helpers"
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

type OauthUrlResponse struct {
	Url       string `json:"url"`
	LoginType string `json:"login_type"`
}

type OauthTokenResponse struct {
	AccessToken      string `json:"access_token"`
	TokenType        string `json:"token_type,omitempty"`
	Scope            string `json:"scope,omitempty"`
	ExpiresIn        int    `json:"expires_in,omitempty"`
	RefreshExpiresIn int    `json:"refresh_expires_in,omitempty"`
	NotBeforePolicy  int    `json:"not-before-policy,omitempty"`
}

func (c *LicenseClientConfiguration) FetchOAuthToken(ctx context.Context) (string, error) {
	if c.OauthToken != "" && time.Now().UTC().After(*c.OauthTokenExpiry) {
		return c.OauthToken, nil
	}

	baseUrl := c.BaseUrl

	loginType := struct {
		LoginType string `json:"login_type"`
	}{LoginType: "client_credentials"}

	body, err := get(ctx, baseUrl+"/api/v4/oauth_url", loginType)

	if err != nil {
		fmt.Println("error getting oauth url: %w", err)
		return "", err
	}
	oauth_url_response := client.NewResponse[OauthUrlResponse](body, nil)

	requestMap := map[string]string{
		"grant_type":    oauth_url_response.Value.LoginType,
		"client_id":     c.OauthClientID,
		"client_secret": c.OauthClientSecret,
	}

	body, err = postFullURL(ctx, oauth_url_response.Value.Url, requestMap)
	if err != nil {
		fmt.Println("error posting to oauth url: %w", err)
		return "", err
	}
	oauth_token_response := client.NewResponse[OauthTokenResponse](body, nil)

	oauthToken := oauth_token_response.Value.AccessToken
	oauthTokenExpiry := time.Now().UTC().Add(time.Duration(oauth_token_response.Value.ExpiresIn) * time.Second)

	c.OauthToken = oauthToken
	c.OauthTokenExpiry = &oauthTokenExpiry
	return oauthToken, nil
}

func get(ctx context.Context, url string, data interface{}) (*resty.Response, error) {
	values, err := helpers.Values(data)
	if err != nil {
		return nil, err
	}
	c := resty.New()
	c.Debug = false
	req := c.R().
		SetContext(ctx).
		SetQueryParamsFromValues(values).
		SetHeaders(map[string]string{"content-type": "application/json"})

	return send(url, resty.MethodGet, req)
}

func postFullURL(ctx context.Context, url string, data map[string]string) (*resty.Response, error) {
	c := resty.New()
	c.Debug = false
	req := c.R().
		SetContext(ctx).
		SetFormData(data).
		SetHeaders(map[string]string{"content-type": "application/x-www-form-urlencoded"})
	return send(url, resty.MethodPost, req)
}

func send(url string, method string, req *resty.Request) (*resty.Response, error) {
	req.URL = url
	req.Method = method
	resp, err := req.Send()
	if err != nil {
		return nil, errors.New(err.Error())
	}

	if resp.StatusCode() > 299 {
		m := make(map[string]interface{})
		jsonErr := json.Unmarshal(resp.Body(), &m)
		if jsonErr != nil {
			return nil, errors.New("unable to unmarshal JSON")
		}
		return nil, errors.New(m["message"].(string))
	}

	return resp, nil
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

func NewLicenseClientConfiguration(apiKey, sharedKey, productCode string) LicenseClientConfiguration {
	config := configuration.NewClientConfig(baseUrl, apiPrefix)

	hardwareId, _ := machineid.ProtectedID(configuration.SdkName)

	cryptoProvider := license_file.DefaultCryptoProvider{}
	cryptoProvider.SetKey(sharedKey)

	return LicenseClientConfiguration{
		CryptoProvider:    &cryptoProvider,
		DataLocation:      license_file.DefaultDataLocation{},
		CoreConfiguration: config,
		IsOauth:           false,
		ApiKey:            apiKey,
		SharedKey:         sharedKey,
		ProductCode:       productCode,
		HardwareId:        hardwareId,
		VerifySignature:   true,
		GracePeriod:       48,
	}
}

func NewLicenseClientConfigurationOAuth(clientId, clientSecret, cryptoKey, productCode string) LicenseClientConfiguration {
	config := configuration.NewClientConfig(baseUrl, apiPrefix)

	hardwareId, _ := machineid.ProtectedID(configuration.SdkName)

	cryptoProvider := license_file.DefaultCryptoProvider{}
	cryptoProvider.SetKey(cryptoKey)

	return LicenseClientConfiguration{
		CryptoProvider:    &cryptoProvider,
		DataLocation:      license_file.DefaultDataLocation{},
		CoreConfiguration: config,
		IsOauth:           true,
		OauthClientID:     clientId,
		OauthClientSecret: clientSecret,
		ProductCode:       productCode,
		HardwareId:        hardwareId,
		VerifySignature:   true,
		GracePeriod:       48,
	}
}

func NewLicenseClientConfigurationCustom(cryptoProvider license_file.CryptoProvider, dataLocation license_file.DataLocation, isOauth bool, clientId, clientSecret, cryptoKey, apiKey, sharedKey, productCode string, gracePeriod, syncPeriond int) (LicenseClientConfiguration, error) {
	config := configuration.NewClientConfig(baseUrl, apiPrefix)

	hardwareId, _ := machineid.ProtectedID(configuration.SdkName)

	if isOauth {
		if cryptoKey == "" {
			return LicenseClientConfiguration{}, fmt.Errorf("cryptoProvider key cannot be empty if using OAuth authentication")
		} else {
			cryptoProvider.SetKey(cryptoKey)
		}
	} else {
		cryptoProvider.SetKey(sharedKey)
	}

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
		IsOauth:           isOauth,
		OauthClientID:     clientId,
		OauthClientSecret: clientSecret,
	}, nil
}
