package client

import (
	"context"
	"encoding/json"
	"time"

	"github.com/go-resty/resty/v2"
	"github.com/pkg/errors"
	"gitlab.com/l3178/sdk-go/core/configuration"
	"gitlab.com/l3178/sdk-go/core/helpers"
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

	req := c.c.R().
		SetContext(ctx).
		SetPathParams(pathParams).
		SetQueryParamsFromValues(values).
		SetHeaders(c.buildHeaders(nil))

	if len(queryParams) > 0 {
		c.addQueryParams(req, queryParams[0])
	}

	return c.send(endpoint, false, resty.MethodGet, req)
}

func (c *Client) Post(ctx context.Context, endpoint string, pathParams map[string]string, data interface{}, headerOptions *HeaderOptions) (*resty.Response, error) {
	req := c.c.R().
		SetContext(ctx).
		SetPathParams(pathParams).
		SetBody(data).
		SetHeaders(c.buildHeaders(headerOptions))
	return c.send(endpoint, false, resty.MethodPost, req)
}

func (c *Client) PostFullURL(ctx context.Context, url string, pathParams map[string]string, data map[string]string, headerOptions *HeaderOptions) (*resty.Response, error) {
	req := c.c.R().
		SetContext(ctx).
		SetPathParams(pathParams).
		SetFormData(data).
		SetHeaders(c.buildHeaders(headerOptions))
	return c.send(url, true, resty.MethodPost, req)
}

func (c *Client) Patch(ctx context.Context, endpoint string, pathParams map[string]string, data interface{}) (*resty.Response, error) {
	req := c.c.R().
		SetContext(ctx).
		SetPathParams(pathParams).
		SetBody(data).
		SetHeaders(c.buildHeaders(nil))
	return c.send(endpoint, false, resty.MethodPatch, req)
}

func (c *Client) Delete(ctx context.Context, endpoint string, pathParams map[string]string) (*resty.Response, error) {
	req := c.c.R().
		SetContext(ctx).
		SetPathParams(pathParams).
		SetHeaders(c.buildHeaders(nil))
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

func (c *Client) buildUrl(endpoint string) string {
	return c.config.UrlPrefix() + endpoint
}

func (c *Client) addQueryParams(req *resty.Request, queryParams map[string]string) *resty.Request {
	for k, v := range queryParams {
		req.SetQueryParam(k, v)
	}
	return req
}

func NewClient(config configuration.Config, verbose bool) *Client {
	requestConfig := config.GetRequestConfig()
	c := resty.New()
	c.Debug = verbose
	c.SetRetryCount(requestConfig.RetryCount)
	c.SetTimeout(time.Duration(requestConfig.RequestTimeout) * time.Second)
	return &Client{
		c:      c,
		config: config,
	}
}
