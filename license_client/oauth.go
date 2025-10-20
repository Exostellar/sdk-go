package license_client

import (
	"context"
	"encoding/json"
	"errors"
	"runtime/debug"
	"time"

	"github.com/go-resty/resty/v2"
	"github.com/exostellar/sdk-go/v2/core/client"
	core_errors "github.com/exostellar/sdk-go/v2/core/errors"
	"github.com/exostellar/sdk-go/v2/core/helpers"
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

	body, err := get(ctx, baseUrl+"/api/v4/oauth_url", loginType, c.CoreConfiguration.RestyVerbose)

	if err != nil {
		return "", core_errors.OAuthURLFailed("getting oauth url failed", err, string(debug.Stack()))
	}
	oauth_url_response := client.NewResponse[OauthUrlResponse](body, nil)

	requestMap := map[string]string{
		"grant_type":    oauth_url_response.Value.LoginType,
		"client_id":     c.OauthClientID,
		"client_secret": c.OauthClientSecret,
	}

	body, err = postFullURL(ctx, oauth_url_response.Value.Url, requestMap, c.CoreConfiguration.RestyVerbose)
	if err != nil {
		return "", core_errors.OAuthURLFailed("posting to oauth url failed", err, string(debug.Stack()))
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

	return sendOAuth(url, resty.MethodGet, req)
}

func postFullURL(ctx context.Context, url string, data map[string]string, verbose bool) (*resty.Response, error) {
	c := resty.New()
	c.Debug = verbose
	req := c.R().
		SetContext(ctx).
		SetFormData(data).
		SetHeaders(map[string]string{"content-type": "application/x-www-form-urlencoded"})
	return sendOAuth(url, resty.MethodPost, req)
}

func sendOAuth(url string, method string, req *resty.Request) (*resty.Response, error) {

	req.URL = url
	req.Method = method
	resp, err := req.Send()
	if err != nil {
		var core_error *core_errors.Error
		if errors.As(err, &core_error) {
			wrapped_err := core_errors.Wrap(err, core_error.Status, core_error.Code, core_error.Message)
			wrapped_err.StackTrace = string(debug.Stack())
			return nil, wrapped_err
		} else {
			wrapped_err := core_errors.Wrap(err, 0, "", err.Error())

			wrapped_err.StackTrace = string(debug.Stack())
			return nil, wrapped_err
		}

	}

	if resp.StatusCode() > 299 {
		var Err core_errors.Error
		var oauthError map[string]string
		jsonErr := json.Unmarshal(resp.Body(), &oauthError)
		if jsonErr != nil {
			e := &core_errors.Error{Message: "unable to unmarshal JSON"}
			e.StackTrace = string(debug.Stack())
			return nil, e
		}
		Err.StackTrace = string(debug.Stack())
		if v, ok := oauthError["error"]; ok {
			Err.Code = v
		}
		if v, ok := oauthError["error_description"]; ok {
			Err.Message = v
		}
		return nil, &Err
	}

	return resp, nil
}
