package floating_client

import (
	"context"

	"gitlab.com/l3178/sdk-go/core/client"
	core_response "gitlab.com/l3178/sdk-go/core/models/response"
)

func (c *FloatingClient) Register(ctx context.Context, request FloatingRegistrationRequest) client.Response[core_response.LicenseResponse] {

	body, err := c.c.Post(ctx, "register", nil, request, nil)
	if err != nil {
		return client.ErrorResponse[core_response.LicenseResponse](err)
	}

	// if err := c.CheckSignature(body); err != nil {
	// 	return client.ErrorResponse[core_response.LicenseResponse](err)
	// }

	license_response := client.NewResponse[core_response.LicenseResponse](body, nil)
	// license_file.SaveLicense(c.CryptoProvider, c.DataLocation, license_response.Value, "", "")
	return license_response
}

func (c *FloatingClient) Unregister(ctx context.Context, request FloatingRegistrationRequest) error {
	_, err := c.c.Post(ctx, "unregister", nil, request, nil)
	return err
}

func (c *FloatingClient) UnregisterAll(ctx context.Context) error {
	_, err := c.c.Post(ctx, "unregister/all", nil, nil, nil)
	return err
}

func (c *FloatingClient) AddConsumption(ctx context.Context, request ProductRequest) error {
	_, err := c.c.Post(ctx, "add_consumption", nil, request, nil)
	return err
}

func (c *FloatingClient) GetLicense(ctx context.Context, request ProductRequest) client.Response[core_response.LicenseResponse] {
	body, err := c.c.Get(ctx, "license", nil, request, nil)
	return client.NewResponse[core_response.LicenseResponse](body, err)
}

func (c *FloatingClient) Ping(ctx context.Context) error {
	_, err := c.c.Get(ctx, "health", nil, nil, nil)
	return err
}
