package license_client

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/go-resty/resty/v2"
	"github.com/pkg/errors"
	"gitlab.com/l3178/sdk-go/core/client"
	"gitlab.com/l3178/sdk-go/core/helpers"
)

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

	body, err := get(ctx, baseUrl+"/api/v4/oauth_url", loginType, c.CoreConfiguration.Verbose)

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

	body, err = postFullURL(ctx, oauth_url_response.Value.Url, requestMap, c.CoreConfiguration.Verbose)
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

func get(ctx context.Context, url string, data interface{}, verbose bool) (*resty.Response, error) {
	values, err := helpers.Values(data)
	if err != nil {
		return nil, err
	}
	c := resty.New()
	c.Debug = verbose
	req := c.R().
		SetContext(ctx).
		SetQueryParamsFromValues(values).
		SetHeaders(map[string]string{"content-type": "application/json"})

	return send(url, resty.MethodGet, req)
}

func postFullURL(ctx context.Context, url string, data map[string]string, verbose bool) (*resty.Response, error) {
	c := resty.New()
	c.Debug = verbose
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
