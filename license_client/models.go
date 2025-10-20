package license_client

import (
	"encoding/base64"
	"encoding/json"
	"time"

	"github.com/exostellar/sdk-go/v2/core/auth"
	core_request "github.com/exostellar/sdk-go/v2/core/models/request"
	core_response "github.com/exostellar/sdk-go/v2/core/models/response"

	core_types "github.com/exostellar/sdk-go/v2/core/models/types"
)

type ActivationRequest = core_request.ActivationRequest
type LicenseRequest = core_request.LicenseRequest
type ConsumptionRequest = core_request.ConsumptionRequest
type FeatureConsumptionRequest = core_request.FeatureConsumptionRequest
type FloatingFeatureRequest = core_request.FloatingFeatureRequest
type TrialLicenseRequest = core_request.TrialLicenseRequest
type ProductDetailsRequest = core_request.ProductDetailsRequest
type DeviceVariablesRequest = core_request.DeviceVariablesRequest
type Auth = auth.Auth
type OAuthTokenRequest = core_request.OAuthTokenRequest
type Version = core_request.Version

type OfflineRequest struct {
	ActivationRequest

	ApiKey            string                      `json:"api_key,omitempty"`
	ClientId          string                      `json:"client_id,omitempty"`
	Date              string                      `json:"date"`
	Request           OfflineRequestType          `json:"request"`
	Signature         string                      `json:"signature"`
	RequestId         string                      `json:"request_id"`
	LocalConsumptions int                         `json:"consumptions,omitempty"`
	Features          []FeatureConsumptionRequest `json:"product_features,omitempty"`
	Variables         []core_types.DeviceVariable `json:"variables,omitempty"`
}

func (req *OfflineRequest) Encode() (string, error) {
	jsn, err := json.Marshal(req)
	if err != nil {
		return "", err
	}

	encoded := base64.StdEncoding.EncodeToString(jsn)
	return encoded, nil
}

func (req *OfflineRequest) SetFeatures(features []*core_types.LicenseFeature) {
	featureConsumptionRequests := []FeatureConsumptionRequest{}
	for _, f := range features {
		if f.FeatureType != core_types.FeatureTypeConsumption || f.LocalConsumptions == 0 {
			continue
		}
		featureConsumptionRequests = append(featureConsumptionRequests,
			core_request.FeatureConsumptionRequest{
				Feature:      f.Code,
				Consumptions: f.LocalConsumptions,
			})
	}
	req.Features = featureConsumptionRequests
}

type OfflineRequestType string

const (
	OfflineActivationRequest   = "activation"
	OfflineDeactivationRequest = "deactivation"
)

type FloatingBorrowRequest struct {
	LicenseRequest

	BorrowedUntil string `json:"borrowed_until"`
}

type FloatingBorrowResponse struct {
	BorrowedUntil time.Time `json:"borrowed_until"`
	MaxBorrowTime int       `json:"max_borrow_time,omitempty"`
	DeviceId      int64     `json:"device_id,omitempty"`
	LicenseId     int64     `json:"license_id,omitempty"`
}

type ChangePasswordRequest struct {
	auth.BasicAuth
	NewPassword string `json:"new_password,omitempty"`
}

type CustomerLicenseUsersRequest struct {
	Product string `json:"product"`
	core_types.Customer
}

type CustomerLicenseUsersResponse struct {
	Customer core_response.Customer `json:"customer,omitempty"`
	Users    []core_response.User   `json:"users,omitempty"`
}

type SSOUrlRequest struct {
	Product             string `json:"product,omitempty"`
	CustomerAccountCode string `json:"customer_account_code,omitempty"`
}

type SSOUrlResponse struct {
	Url string `json:"url,omitempty"`
}

type LocalLicenseCheckRequest struct {
	Product string `json:"product,omitempty"`
}
