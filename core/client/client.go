package client

import (
	"context"
	"encoding/json"
	"errors"
	"runtime/debug"
	"time"

	core_errors "github.com/exostellar/sdk-go/v2/core/errors"

	"github.com/go-resty/resty/v2"
	"github.com/exostellar/sdk-go/v2/core/configuration"
	"github.com/exostellar/sdk-go/v2/core/helpers"
)

type Client struct {
	c      *resty.Client
	config configuration.Config
}

func (c *Client) Get(ctx context.Context, endpoint string, pathParams map[string]string, data interface{}, headerOptions *HeaderOptions, queryParams ...map[string]string) (*resty.Response, error) {
	values, err := helpers.Values(data)
	if err != nil {
		return nil, err
	}

	h, err := c.buildHeaders(nil)
	if err != nil {
		return nil, err
	}

	req := c.c.R().
		SetContext(ctx).
		SetPathParams(pathParams).
		SetQueryParamsFromValues(values).
		SetHeaders(h)

	if len(queryParams) > 0 {
		c.addQueryParams(req, queryParams[0])
	}

	return c.send(endpoint, false, resty.MethodGet, req)
}

func (c *Client) Post(ctx context.Context, endpoint string, pathParams map[string]string, data interface{}, headerOptions *HeaderOptions) (*resty.Response, error) {

	h, err := c.buildHeaders(headerOptions)
	if err != nil {
		return nil, err
	}

	req := c.c.R().
		SetContext(ctx).
		SetPathParams(pathParams).
		SetBody(data).
		SetHeaders(h)
	return c.send(endpoint, false, resty.MethodPost, req)
}

func (c *Client) PostFullURL(ctx context.Context, url string, pathParams map[string]string, data map[string]string, headerOptions *HeaderOptions) (*resty.Response, error) {

	h, err := c.buildHeaders(headerOptions)
	if err != nil {
		return nil, err
	}

	req := c.c.R().
		SetContext(ctx).
		SetPathParams(pathParams).
		SetFormData(data).
		SetHeaders(h)
	return c.send(url, true, resty.MethodPost, req)
}

func (c *Client) Patch(ctx context.Context, endpoint string, pathParams map[string]string, data interface{}) (*resty.Response, error) {

	h, err := c.buildHeaders(nil)
	if err != nil {
		return nil, err
	}

	req := c.c.R().
		SetContext(ctx).
		SetPathParams(pathParams).
		SetBody(data).
		SetHeaders(h)
	return c.send(endpoint, false, resty.MethodPatch, req)
}

func (c *Client) Delete(ctx context.Context, endpoint string, pathParams map[string]string) (*resty.Response, error) {

	h, err := c.buildHeaders(nil)
	if err != nil {
		return nil, err
	}

	req := c.c.R().
		SetContext(ctx).
		SetPathParams(pathParams).
		SetHeaders(h)
	return c.send(endpoint, false, resty.MethodDelete, req)
}

func (c *Client) send(endpoint string, fullURL bool, method string, req *resty.Request) (*resty.Response, error) {
	if fullURL {
		req.URL = endpoint
	} else {
		req.URL = c.buildUrl(endpoint)
	}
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
		jsonErr := json.Unmarshal(resp.Body(), &Err)
		if jsonErr != nil {
			e := &core_errors.Error{Message: "unable to unmarshal JSON"}
			e.StackTrace = string(debug.Stack())
			return nil, e
		}
		Err.StackTrace = string(debug.Stack())
		return nil, &Err
	}

	return resp, nil
}

func (c *Client) buildUrl(endpoint string) string {
	return c.config.UrlPrefix() + endpoint
}

func (c *Client) addQueryParams(req *resty.Request, queryParams map[string]string) *resty.Request {
	for k, v := range queryParams {
		req.SetQueryParam(k, v)
	}
	return req
}

type RestyClientOption func(*resty.Client)

func WithRestyLogger(restyLogger resty.Logger) RestyClientOption {
	return func(c *resty.Client) {
		c.SetLogger(restyLogger)
	}
}

func NewClient(config configuration.Config, verbose bool, opts ...RestyClientOption) *Client {
	requestConfig := config.GetRequestConfig()
	c := resty.New()
	c.Debug = verbose
	c.SetRetryCount(requestConfig.RetryCount)
	c.SetTimeout(time.Duration(requestConfig.RequestTimeout) * time.Second)

	for _, option := range opts {
		if option != nil {
			option(c)
		}
	}

	return &Client{
		c:      c,
		config: config,
	}
}
