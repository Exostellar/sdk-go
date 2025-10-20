package core_response

import (
	"time"

	"github.com/exostellar/sdk-go/v2/core/models/types"
)

type LicenseResponse struct {
	Id                int64      `json:"id,omitempty"`
	LicenseSignature  string     `json:"license_signature,omitempty"`
	ValidityPeriod    *time.Time `json:"validity_period"`
	MaintenancePeriod *time.Time `json:"maintenance_period"`
	HardwareId        string     `json:"hardware_id"`

	LicenseType types.LicenseType `json:"license_type,omitempty"`
	LicenseKey  string            `json:"license_key,omitempty"`

	IsTrial bool `json:"is_trial,omitempty"`

	Active bool `json:"active,omitempty"`

	ProductFeatures []*types.LicenseFeature `json:"product_features,omitempty"`

	CustomFields []CustomFields `json:"custom_fields,omitempty"`

	MaxActivations int `json:"max_activations,omitempty"`
	TimesActivated int `json:"times_activated,omitempty"`

	Customer Customer `json:"customer"`

	MaxConsumptions           int    `json:"max_consumptions,omitempty"`
	TotalConsumptions         int    `json:"total_consumptions,omitempty"`
	AllowOverages             bool   `json:"allow_overages,omitempty"`
	MaxOverages               int    `json:"max_overages,omitempty"`
	ResetConsumption          bool   `json:"reset_consumption,omitempty"`
	ConsumptionPeriod         string `json:"consumption_period,omitempty"`
	AllowNegativeConsumptions bool   `json:"allow_negative_consumptions"`

	PreventVm            bool `json:"prevent_vm,omitempty"`
	IsFloatingCloud      bool `json:"is_floating_cloud,omitempty"`
	IsFloating           bool `json:"is_floating,omitempty"`
	FloatingTimeout      int  `json:"floating_timeout,omitempty"`
	FloatingInUseDevices int  `json:"floating_in_use_devices,omitempty"`
	FloatingInUse        bool `json:"floating_in_use,omitempty"`

	User User `json:"user"`

	ProductDetails ProductDetails `json:"product_details"`

	OrderStoreID               string    `json:"order_store_id"`
	LicenseEnabled             bool      `json:"enabled"`
	TrialPeriod                int       `json:"trial_period"`
	AllowGracePeriod           bool      `json:"allow_grace_period"`
	GracePeriod                int       `json:"grace_period"`
	AllowUnlimitedActivations  bool      `json:"allow_unlimited_activations"`
	StartDate                  time.Time `json:"start_date"`
	TransferCount              int       `json:"transfer_count"`
	MaxTransfers               int       `json:"max_transfers"`
	AllowUnlimitedConsumptions bool      `jsond:"allow_unlimited_consumptions"`

	MaxFloatingUsers int `json:"floating_users"`

	CanBorrow     bool `json:"can_borrow"`
	MaxBorrowTime int  `json:"max_borrow_time"`

	Metadata           map[string]string `json:"metadata"`
	DeviceID           int64             `json:"device_id"`
	IsBorrowed         bool              `json:"is_borrowed"`
	BorrowedUntil      *time.Time        `json:"borrowed_until"`
	IsOfflineActivated bool              `json:"offline_activated"`
	IsAirGapped        bool              `json:"is_air_gapped"`
}

// type ProductFeature struct {
// 	Code        string `json:"code,omitempty"`
// 	Name        string `json:"name,omitempty"`
// 	FeatureType string `json:"feature_type,omitempty"`
// 	ExpiryDate  string `json:"expiry_date,omitempty"`

// 	MaxConsumption             int    `json:"max_consumption,omitempty"`
// 	TotalConsumptions          int    `json:"total_consumptions,omitempty"`
// 	LocalConsumptions          int    `json:"local_consumptions,omitempty"`
// 	AllowOverages              bool   `json:"allow_overages,omitempty"`
// 	MaxOverages                int    `json:"max_overages,omitempty"`
// 	AllowUnlimitedConsumptions bool   `json:"allow_unlimited_consumptions,omitempty"`
// 	AllowNegativeConsumptions  bool   `json:"allow_negative_consumptions,omitempty"`
// 	ResetConsumption           bool   `json:"reset_consumption"`
// 	ConsumptionPeriod          string `json:"consumption_period"`

// 	IsFloating            bool `json:"is_floating,omitempty"`
// 	IsOfflineFloating     bool `json:"is_offline_floating,omitempty"`
// 	FloatingTimeout       int  `json:"floating_timeout,omitempty"`
// 	FloatingUsers         int  `json:"floating_users,omitempty"`
// 	FloatingInUseCount    int  `json:"floating_in_use_devices,omitempty"`
// 	FloatingStartDateTime *time.Time
// 	FloatingEndDateTime   *time.Time
// }

type CustomFields struct {
	Name  string `json:"name,omitempty"`
	Value string `json:"value,omitempty"`
}

type Customer struct {
	Email       string `json:"email,omitempty"`
	FirstName   string `json:"first_name,omitempty"`
	LastName    string `json:"last_name,omitempty"`
	CompanyName string `json:"company_name,omitempty"`
	Phone       string `json:"phone,omitempty"`
	Reference   string `json:"reference,omitempty"`
	Address     string `json:"address,omitempty"`
	Postcode    string `json:"postcode,omitempty"`
	City        string `json:"city,omitempty"`
	Country     string `json:"country,omitempty"`
	State       string `json:"state,omitempty"`
}

type User struct {
	Id                int    `json:"id,omitempty"`
	Email             string `json:"email,omitempty"`
	IsActive          bool   `json:"is_active,omitempty"`
	FirstName         string `json:"first_name,omitempty"`
	LastName          string `json:"last_name,omitempty"`
	PhoneNumber       string `json:"phone_number,omitempty"`
	IsInitialPassword bool   `json:"is_initial_password,omitempty"`
	InitialPassword   string `json:"initial_password,omitempty"`
	LicenseId         int64  `json:"license_id,omitempty"`
	OrderStoreId      string `json:"order_store_id,omitempty"`
	OrderId           int64  `json:"order_id,omitempty"`
}

type ProductDetails struct {
	ProductID           int64          `json:"product_id,omitempty"`
	ProductName         string         `json:"product_name,omitempty"`
	ShortCode           string         `json:"short_code,omitempty"`
	AllowTrial          bool           `json:"allow_trial,omitempty"`
	TrialDays           int            `json:"trial_days,omitempty"`
	AuthorizationMethod string         `json:"authorization_method,omitempty"`
	AllowOverages       bool           `json:"allow_overages,omitempty"`
	MaxOverages         int            `json:"max_overages,omitempty"`
	PreventVM           bool           `json:"prevent_vm,omitempty"`
	FloatingTimeout     int            `json:"floating_timeout,omitempty"`
	Metadata            map[string]any `json:"metadata,omitempty"`
	LatestVersion       LatestVersion  `json:"latest_version,omitempty"`
}

type LatestVersion struct {
	ID               int    `json:"id,omitempty"`
	CreatedAt        string `json:"created_at,omitempty"`
	UpdatedAt        string `json:"updated_at,omitempty"`
	Version          string `json:"version,omitempty"`
	FullLink         string `json:"full_link,omitempty"`
	Filename         string `json:"filename,omitempty"`
	ReleaseDate      string `json:"release_date,omitempty"`
	Enabled          bool   `json:"enabled,omitempty"`
	HashMD5          string `json:"hash_md5,omitempty"`
	ProductID        int64  `json:"product_id,omitempty"`
	Environment      string `json:"environment,omitempty"`
	EulaLink         string `json:"eula_link,omitempty"`
	ReleaseNotesLink string `json:"release_notes_link,omitempty"`
	Size             string `json:"size,omitempty"`
	RequiresVersion  string `json:"requires_version,omitempty"`
	Channel          string `json:"channel,omitempty"`
}
