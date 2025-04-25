package license_client

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/go-resty/resty/v2"
	"gitlab.com/l3178/sdk-go/core/auth"
	"gitlab.com/l3178/sdk-go/core/client"
	core_response "gitlab.com/l3178/sdk-go/core/models/response"
	"gitlab.com/l3178/sdk-go/core/models/types"
)

const (
	signatureHeader = "LicenseSignature"
)

func (c *LicenseClient) ActivateLicense(ctx context.Context, request ActivationRequest) client.Response[core_response.LicenseResponse] {
	request.Product = c.ProductCode
	request.HardwareId = c.HardwareId

	body, err := c.c.Post(ctx, "activate_license", nil, request, nil)
	if err != nil {
		return client.ErrorResponse[core_response.LicenseResponse](err)
	}

	if err := c.verifySignature(body); err != nil {
		return client.ErrorResponse[core_response.LicenseResponse](err)
	}

	license_response := client.NewResponse[core_response.LicenseResponse](body, nil)

	return license_response
}

func (c *LicenseClient) DeactivateLicense(ctx context.Context, request LicenseRequest) error {
	request.Product = c.ProductCode
	request.HardwareId = c.HardwareId
	_, err := c.c.Post(ctx, "deactivate_license", nil, request, nil)

	return err
}

// it must be floating cloud
func (c *LicenseClient) CheckLicense(ctx context.Context, request ActivationRequest) client.Response[core_response.CheckResponse] {
	request.Product = c.ProductCode
	request.HardwareId = c.HardwareId
	body, err := c.c.Get(ctx, "check_license", nil, request, nil)
	if err != nil {
		return client.ErrorResponse[core_response.CheckResponse](err)
	}
	if c.verifySignature(body) != nil {
		return client.ErrorResponse[core_response.CheckResponse](err)
	}

	check_response := client.NewResponse[core_response.CheckResponse](body, nil)
	check_response_value := check_response.Value

	if check_response_value.LicenseActive {
		new_license_resp := check_response_value.LicenseResponse
		new_license_resp.Active = true
		check_response_value.LicenseResponse = new_license_resp
		check_response.Value = check_response_value
	}

	if check_response.Value.HardwareId == "" {
		check_response.Value.HardwareId = c.LicenseClientConfiguration.HardwareId
	}

	return check_response
}

func (c *LicenseClient) AddConsumption(ctx context.Context, request ConsumptionRequest) client.Response[core_response.ConsumptionResponse] {
	request.Product = c.ProductCode
	request.HardwareId = c.HardwareId
	body, err := c.c.Post(ctx, "add_consumption", nil, request, nil)
	return client.NewResponse[core_response.ConsumptionResponse](body, err)
}

func (c *LicenseClient) AddFeatureConsumption(ctx context.Context, request FeatureConsumptionRequest) client.Response[core_response.FeatureConsumptionResponse] {
	request.Product = c.ProductCode
	request.HardwareId = c.HardwareId
	body, err := c.c.Post(ctx, "add_feature_consumption", nil, request, nil)
	return client.NewResponse[core_response.FeatureConsumptionResponse](body, err)
}

func (c *LicenseClient) CheckLicenseFeature(ctx context.Context, featureCode string, queryParams map[string]string) client.Response[core_response.CheckLicenseFeatureResponse] {
	body, err := c.c.Get(ctx, "check_license_feature", nil, nil, nil, queryParams)
	fmt.Println(string(body.Body()))
	return client.NewResponse[core_response.CheckLicenseFeatureResponse](body, err)
}

func (c *LicenseClient) ReleaseFloatingLicenseFeature(ctx context.Context, request FloatingFeatureRequest) error {
	request.Product = c.ProductCode
	request.HardwareId = c.HardwareId
	_, err := c.c.Post(ctx, "floating/feature_release", nil, request, nil)
	return err
}

func (c *LicenseClient) TrialKey(ctx context.Context, request TrialLicenseRequest) client.Response[core_response.TrialKeyResponse] {
	request.Product = c.ProductCode
	request.HardwareId = c.HardwareId

	queryParams := map[string]string{}

	jsonBytes, err := json.Marshal(request)
	if err != nil {
		return client.NewResponse[core_response.TrialKeyResponse](nil, err)
	}
	err = json.Unmarshal(jsonBytes, &queryParams)
	if err != nil {
		return client.NewResponse[core_response.TrialKeyResponse](nil, err)
	}
	body, err2 := c.c.Get(ctx, "trial_key", nil, request, nil, queryParams)
	return client.NewResponse[core_response.TrialKeyResponse](body, err2)

}

func (c *LicenseClient) ProductDetails(ctx context.Context, verifySignature bool, params ...map[string]string) client.Response[core_response.ProductDetails] {
	request := ProductDetailsRequest{Product: c.ProductCode}
	body, err := c.c.Get(ctx, "product_details", nil, request, nil, params...)
	if verifySignature {
		if err := c.verifySignature(body); err != nil {
			return client.ErrorResponse[core_response.ProductDetails](err)
		}
	}
	return client.NewResponse[core_response.ProductDetails](body, err)
}

func (c *LicenseClient) TrackDeviceVariables(ctx context.Context, request DeviceVariablesRequest) error {
	request.Product = c.ProductCode
	request.HardwareId = c.HardwareId
	_, err := c.c.Post(ctx, "track_device_variables", nil, request, nil)
	return err
}

func (c *LicenseClient) GetDeviceVariables(ctx context.Context, request LicenseRequest) client.Response[[]types.DeviceVariable] {
	request.Product = c.ProductCode
	request.HardwareId = c.HardwareId
	body, err := c.c.Get(ctx, "get_device_variables", nil, request, nil)
	return client.NewResponse[[]types.DeviceVariable](body, err)
}

func (c *LicenseClient) FloatingBorrow(ctx context.Context, request FloatingBorrowRequest) client.Response[FloatingBorrowResponse] {
	request.Product = c.ProductCode
	request.HardwareId = c.HardwareId
	body, err := c.c.Post(ctx, "floating/borrow", nil, request, nil)
	return client.NewResponse[FloatingBorrowResponse](body, err)
}

func (c *LicenseClient) FloatingRelease(ctx context.Context, request LicenseRequest) error {
	request.Product = c.ProductCode
	request.HardwareId = c.HardwareId
	_, err := c.c.Post(ctx, "floating/release", nil, request, nil)

	return err
}

func (c *LicenseClient) ChangePassword(ctx context.Context, request ChangePasswordRequest) error {
	_, err := c.c.Post(ctx, "change_password", nil, request, nil)
	return err
}

func (c *LicenseClient) Versions(ctx context.Context, request Version) client.Response[[]core_response.Version] {
	queryParams := map[string]string{}

	jsonBytes, err := json.Marshal(request)
	if err != nil {
		return client.NewResponse[[]core_response.Version](nil, err)
	}
	err = json.Unmarshal(jsonBytes, &queryParams)
	if err != nil {
		return client.NewResponse[[]core_response.Version](nil, err)
	}
	body, err2 := c.c.Get(ctx, "versions", nil, request, nil, queryParams)
	return client.NewResponse[[]core_response.Version](body, err2)
}

func (c *LicenseClient) InstallationFile(ctx context.Context, request LicenseRequest, params ...map[string]string) client.Response[core_response.InstallationFileResponse] {
	request.Product = c.ProductCode
	request.HardwareId = c.HardwareId
	body, err := c.c.Get(ctx, "installation_file", nil, request, nil, params...)
	return client.NewResponse[core_response.InstallationFileResponse](body, err)
}

func (c *LicenseClient) CustomerLicenseUsers(ctx context.Context, request CustomerLicenseUsersRequest) client.Response[CustomerLicenseUsersResponse] {
	request.Product = c.ProductCode
	queryParams := map[string]string{}

	jsonBytes, err := json.Marshal(request)
	if err != nil {
		return client.NewResponse[CustomerLicenseUsersResponse](nil, err)
	}
	err = json.Unmarshal(jsonBytes, &queryParams)
	if err != nil {
		return client.NewResponse[CustomerLicenseUsersResponse](nil, err)
	}

	queryParams["customer"] = queryParams["email"]

	body, err2 := c.c.Get(ctx, "customer_license_users", nil, request, nil, queryParams)
	return client.NewResponse[CustomerLicenseUsersResponse](body, err2)
}

func (c *LicenseClient) SSOUrl(ctx context.Context, params map[string]string) client.Response[SSOUrlResponse] {
	// request.Product = c.ProductCode
	body, err := c.c.Get(ctx, "sso_url", nil, nil, nil, params)
	return client.NewResponse[SSOUrlResponse](body, err)
}

func (c *LicenseClient) verifySignature(resp *resty.Response) error {

	if resp == nil {
		return fmt.Errorf("response is nil")
	}

	if !c.VerifySignature {
		return nil
	}

	signature := resp.Header().Get(signatureHeader)
	if signature == "" {
		return fmt.Errorf("signature header not found")
	}

	if c.ServerPublicKey == "" {
		return auth.VerifySignatureV2(signature, string(resp.Body()))
	}

	return auth.VerifySignatureV2WithPubKey(c.ServerPublicKey, signature, string(resp.Body()))
}

func (c *LicenseClient) verifySignatureOffline(resp *resty.Response) error {

	if resp == nil {
		return fmt.Errorf("response is nil")
	}

	if !c.VerifySignature {
		return nil
	}

	signature := resp.Header().Get(signatureHeader)
	if signature == "" {
		return fmt.Errorf("signature header not found")
	}

	if c.ServerPublicKey == "" {
		return auth.VerifySignatureV2Offline(signature, resp.Body())
	}

	return auth.VerifySignatureV2OfflineWithPubKey(c.ServerPublicKey, signature, resp.Body())
}
