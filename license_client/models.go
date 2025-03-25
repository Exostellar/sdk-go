package license_client

import (
	"encoding/base64"
	"encoding/json"
	"time"

	"gitlab.com/l3178/sdk-go/core/auth"
	core_object "gitlab.com/l3178/sdk-go/core/models/objects"
	core_request "gitlab.com/l3178/sdk-go/core/models/request"
	core_response "gitlab.com/l3178/sdk-go/core/models/response"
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
	Variables         interface{}                 `json:"variables,omitempty"`
}

func (req *OfflineRequest) Encode() (string, error) {
	jsn, err := json.Marshal(req)
	if err != nil {
		return "", err
	}

	encoded := base64.StdEncoding.EncodeToString(jsn)
	return encoded, nil
}

func (req *OfflineRequest) SetFeatures(features []*core_object.LicenseFeature) {
	featureConsumptionRequests := []FeatureConsumptionRequest{}
	for _, f := range features {
		if f.FeatureType != core_object.FeatureTypeConsumption || f.LocalConsumptions == 0 {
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

type DeviceVariable struct {
	Id        int       `json:"id,omitempty"`
	Value     string    `json:"value,omitempty"`
	Variable  string    `json:"variable,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	DeviceId  int64     `json:"device_id,omitempty"`
}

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
	Product  string `json:"product,omitempty"`
	Customer string `json:"customer,omitempty"`
}

type CustomerLicenseUsersResponse struct {
	core_response.Customer
	Users []core_response.User `json:"users,omitempty"`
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
