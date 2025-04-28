// Package types defines structures for managing license data and files.
//
// LicenseData represents the base license object, including fields returned
// by the platform's license JSON response, as well as additional fields
// required for local license management.
//
// LicenseFile extends LicenseData by incorporating the timestamp of the
// last update, enabling the license data to be stored locally and persist
// across program restarts.
package types

import (
	"math"
	"runtime/debug"
	"time"

	"gitlab.com/l3178/sdk-go/core/auth"
	"gitlab.com/l3178/sdk-go/core/errors"
	core_errors "gitlab.com/l3178/sdk-go/core/errors"
)

const (
	LicenseTypeConsumption  = "consumption"
	LicenseTypeSubscription = "subscription"
)

// LicenseData represents the core object for managing licenses.
// It includes fields that define the license, such as identifiers, authentication details,
// and license attributes like type, activation times, and floating user limits.
// Additionally, it contains fields for local management, tracking license actions,
// and handling offline periods or internet disconnection scenarios.
type LicenseData struct {
	// LicenseDataConfiguration
	// AuthenticationData holds the license key or username/password required
	// to perform any actions on this license via the LicenseSpring API.
	auth.Auth

	// ProductCode is the identifier of the product to which the license belongs.
	// This value is set during license activation.
	ProductCode string `json:"product"`

	// HardwareID is the hardware identifier used during license activation.
	// This value is set during license activation.
	HardwareID string `json:"hardware_id"`

	// Status variables indicating the license state:
	IsLicensed       bool `json:"is_licensed"`        // True if the license is currently valid and in use.
	IsUnlicensedCopy bool `json:"is_unlicensed_copy"` // True if this is an unlicensed copy of the product.
	IsValid          bool `json:"is_valid"`           // True if the license is considered valid.

	// LocalConsumptions tracks the number of consumptions that have occurred locally
	// but have not yet been synchronized with the platform.
	LocalConsumptions int `json:"local_consumptions"`

	// FloatingPeriod represents the expiration time for a floating license,
	// calculated by adding the floating timeout to the registration time.
	FloatingPeriod *time.Time `json:"floating_vp"`

	// CustomFields contains license-specific data that cannot be modified by the software.
	CustomFields map[string]string `json:"custom_fields"`

	// UserData contains data that can be modified by the software using the SDK.
	UserData map[string]string `json:"user_data"`

	// IsDirty indicates whether the license has unsynchronized changes with the platform.
	IsDirty bool `json:"is_dirty"`

	// LastCheckDate records the last time the license was validated or checked.
	LastCheckDate time.Time `json:"last_check"`

	// LastUsageDate records the last time the license file was written to.
	LastUsageDate time.Time `json:"last_usage_date"`

	// GracePeriodStartDate is set when the software fails to connect to the platform
	// and starts a grace period. This value resets to zero upon reconnection.
	GracePeriodStartDate time.Time `json:"grace_period_start"`

	// PolicyID is the license ID for air-gapped licenses.
	PolicyID int64 `json:"policy_id"`

	// License fields found in LicenseResponse:
	ID        int64 `json:"id"`              // Unique identifier for the license.
	IsActive  bool  `json:"license_active"`  // Indicates if the license is currently active.
	IsEnabled bool  `json:"license_enabled"` // Indicates if the license is enabled.
	IsExpired bool  `json:"is_expired"`      // Indicates if the license has expired.

	// LicenseType specifies the type of license, such as "consumption", "subscription",
	// "perpetual", or "time-limited". Other properties like floating or offline licenses
	// are represented by separate fields.
	LicenseType LicenseType `json:"license_type"`

	// Trial and validity details:
	IsTrial           bool       `json:"is_trial"`           // True if the license is a trial license.
	TrialPeriod       int        `json:"trial_days"`         // Number of days for the trial period.
	ValidityPeriod    *time.Time `json:"validity_period"`    // Expiration time for time-limited licenses.
	MaintenancePeriod *time.Time `json:"maintenance_period"` // Time for license updates or maintenance payments.

	// Consumption-related data:
	AllowOverages              bool   `json:"allow_overages"`               // Indicates if exceeding the consumption limit is allowed.
	MaxOverages                int    `json:"max_overages"`                 // Maximum allowed overages.
	MaxConsumptions            int    `json:"max_consumptions"`             // Maximum consumptions before resetting.
	TotalConsumptions          int    `json:"total_consumptions"`           // Total consumptions recorded.
	AllowUnlimitedConsumptions bool   `json:"allow_unlimited_consumptions"` // Indicates if unlimited consumption is allowed.
	ResetConsumption           bool   `json:"reset_consumption"`            // Indicates if the consumption count resets periodically.
	ConsumptionPeriod          string `json:"consumption_period"`           // Periodicity of consumption resets.
	AllowNegativeConsumptions  bool   `json:"allow_negative_consumptions"`  // Indicates if consumption can go below zero.

	// Floating license details:
	FloatingInUseDevices int  `json:"floating_in_use_devices"` // Number of devices currently using floating slots.
	IsFloatingCloud      bool `json:"is_floating_cloud"`       // True if the license supports cloud floating.
	IsFloating           bool `json:"is_floating"`             // True if the license supports offline floating.
	FloatingTimeout      int  `json:"floating_timeout"`        // Hours before a floating slot requires renewal.
	MaxFloatingUsers     int  `json:"floating_users"`          // Maximum number of concurrent floating users.

	// Borrowing and transfer details:
	MaxBorrowTime           int               `json:"max_borrow_time"`   // Maximum hours for extending the floating period (borrowing).
	PreventVm               bool              `json:"prevent_vm"`        // Indicates if VMs are restricted.
	IsAirGapped             bool              `json:"is_air_gapped"`     // True if the license is air-gapped.
	Signature               string            `json:"signature"`         // Digital signature of the license.
	StartDate               time.Time         `json:"start_date"`        // Start date for future-start licenses.
	TimesActivated          int               `json:"times_activated"`   // Number of devices that have activated this license.
	MaxActivations          int               `json:"max_activations"`   // Maximum number of concurrent activations allowed.
	TransferCount           int               `json:"transfer_count"`    // Number of times the license has been transferred between devices.
	TransferLimit           int               `json:"max_transfers"`     // Maximum allowable transfers.
	IsBorrowed              bool              `json:"is_borrowed"`       // True if the license is currently borrowed.
	SubscriptionGracePeriod int               `json:"grace_period"`      // Grace period for subscription renewal after expiration.
	IsOfflineActivated      bool              `json:"offline_activated"` // True if the license was activated offline.
	Metadata                map[string]string `json:"metadata"`          // Additional metadata from the LicenseSpring API.

	// Customer and user details:
	Customer Customer `json:"customer"` // Customer assigned at the time of license creation.
	User     User     `json:"user"`     // Current user of the license within this software.

	FeatureManager   // Embedded struct (no JSON tag needed unless special handling)
	VariablesManager // Embedded struct
}

type CustomField struct {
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
	ProductId           int64  `json:"product_id,omitempty"`
	ProductName         string `json:"product_name,omitempty"`
	ShortCode           string `json:"short_code,omitempty"`
	TrialDays           int    `json:"trial_days,omitempty"`
	AuthorizationMethod string `json:"authorization_method,omitempty"`
	AllowOverages       bool   `json:"allow_overages,omitempty"`
	MaxOverages         int    `json:"max_overages,omitempty"`
}

func (ld *LicenseData) UpdateStatusFromError(err *errors.Error) {

	if err == nil || err.Code == "" {
		return
	}
	if err.Code == errors.NotFound || err.Code == errors.NotEnabled {
		ld.IsEnabled = false
	}
	if err.Code == errors.NotActive {
		ld.IsActive = false
	}
	if err.Code == errors.TrialExpired || err.Code == errors.Expired {
		ld.IsExpired = true
	}
	if err.Code == errors.DeviceNotFound || err.Code == errors.BlockListed {
		ld.IsUnlicensedCopy = true
	}

}

// UpdateLastUsageDate updates the LastUsageDate to the current time. This function is called when the licens is written to the file.
func (ld *LicenseData) UpdateLastUsageDate() {
	ld.LastUsageDate = time.Now().UTC()
}

// SetDefaultValues initializes the status variables of LicenseData to their default values.
// This is typically called after a license is successfully activated without errors.
func (ld *LicenseData) SetDefaultValues() {
	ld.IsEnabled = true
	ld.IsExpired = false
	ld.IsLicensed = true
	ld.IsUnlicensedCopy = false
	ld.IsValid = true
}

// SetProductCodeHardwareId sets the ProductCode and HardwareID fields.
// This is called during license activation.
func (ld *LicenseData) SetProductCodeHardwareId(productCode, hardwareId string) {
	ld.ProductCode = productCode
	ld.HardwareID = hardwareId
}

// MaxPossibleConsumption calculates the maximum allowed consumption value,
// considering overages if they are enabled.
func (ld *LicenseData) MaxPossibleConsumption() int {
	if ld.AllowOverages {
		return ld.MaxOverages + ld.MaxConsumptions
	}
	return ld.MaxConsumptions
}

// UpdateConsumption adjusts the LocalConsumptions value based on the input.
// Ensures the license type supports consumption and validates the resulting value.
func (ld *LicenseData) UpdateConsumption(value int) error {
	if ld.LicenseType != LicenseTypeConsumption {
		return core_errors.LicenseNotConsumption(ld.ProductCode, string(debug.Stack()))
	}

	local := ld.LocalConsumptions

	// Check for integer overflow
	if local > 0 && value > math.MaxInt-local {
		local = math.MaxInt
	} else if local < 0 && value < math.MinInt-local {
		local = math.MinInt
	} else {
		local += value
	}

	if local < 0 && !ld.AllowNegativeConsumptions {
		return core_errors.NegativeConsumptionsNotAllowed(ld.ProductCode, string(debug.Stack()))
	}

	if ld.AllowUnlimitedConsumptions {
		ld.LocalConsumptions = local
	} else {
		total := ld.TotalConsumptions + local
		if total > ld.MaxPossibleConsumption() {
			return core_errors.ConsumptionLimitExceeded(ld.ProductCode, string(debug.Stack()))
		}
		ld.LocalConsumptions = local
	}

	ld.IsDirty = true // Mark the license as modified
	return nil
}

// SetConsumption updates license consumption values after synchronization with the platform.
func (l *LicenseData) SetConsumption(totalCons, maxCons int, allowOverage bool, maxOverage int, allowUnlimitedConsumptions bool) {
	l.LocalConsumptions = 0
	l.TotalConsumptions = totalCons
	l.MaxConsumptions = maxCons
	l.AllowOverages = allowOverage
	l.MaxOverages = maxOverage
	l.AllowUnlimitedConsumptions = allowUnlimitedConsumptions
	l.IsDirty = true
}

// UpdateLastCheckDate sets the LastCheckDate to the provided timestamp.
func (ld *LicenseData) UpdateLastCheckDate(lastCheckDate time.Time) {
	ld.LastCheckDate = lastCheckDate
}

// UpdateActiveFlag sets the IsActive flag to the provided value.
func (ld *LicenseData) UpdateActiveFlag(active bool) {
	ld.IsActive = active
}

// UpdateEnabled sets the IsEnabled flag to the provided value.
func (ld *LicenseData) UpdateEnabled(enabled bool) {
	ld.IsEnabled = enabled
}

// UpdateValid sets the IsValid flag to the provided value.
func (ld *LicenseData) UpdateValid(valid bool) {
	ld.IsValid = valid
}

// UpdateLicensed sets the IsLicensed flag to the provided value.
func (ld *LicenseData) UpdateLicensed(licensed bool) {
	ld.IsLicensed = licensed
}

// IsGracePeriodStarted checks if the grace period has started.
func (ld *LicenseData) IsGracePeriodStarted() bool {
	return !ld.GracePeriodStartDate.IsZero()
}

// ResetGracePeriodStartDate clears the GracePeriodStartDate, indicating the grace period has ended.
func (ld *LicenseData) ResetGracePeriodStartDate() {
	if ld.IsGracePeriodStarted() {
		ld.GracePeriodStartDate = time.Time{}
	}
}

// UpdateGracePeriodStartDate initializes the GracePeriodStartDate if not already set.
func (ld *LicenseData) UpdateGracePeriodStartDate() {
	if !ld.IsGracePeriodStarted() {
		ld.GracePeriodStartDate = time.Now()
	}
}

// SetBorrowed updates the IsBorrowed field based on the provided value.
func (ld *LicenseData) SetBorrowed(borrowed bool) {
	ld.IsBorrowed = borrowed
}

// GracePeriodEnd calculates the end time of the grace period based on the given duration in hours.
func (ld *LicenseData) GracePeriodEnd(gracePeriodHours int) time.Time {
	return ld.GracePeriodStartDate.Add(time.Duration(gracePeriodHours) * time.Hour)
}

// ValidityWithGracePeriod calculates the extended validity period for a subscription license,
// including the subscription grace period.
func (ld *LicenseData) ValidityWithGracePeriod() *time.Time {
	if ld.SubscriptionGracePeriod > 0 && ld.ValidityPeriod != nil {
		extendedValidity := ld.ValidityPeriod.Add(time.Duration(ld.SubscriptionGracePeriod) * time.Hour).UTC()
		return &extendedValidity
	}
	if ld.ValidityPeriod == nil {
		return nil
	}
	extendedValidity := ld.ValidityPeriod.UTC()
	return &extendedValidity
}

// UpdateFloatingPeriod calculates and updates the FloatingPeriod, representing
// the expiration time of a floating license.
func (ld *LicenseData) UpdateFloatingPeriod() {
	floatingPeriod := time.Now().Add(time.Duration(ld.FloatingTimeout) * time.Minute).UTC()
	ld.FloatingPeriod = &floatingPeriod
}

func (ld *LicenseData) HoursRemaining(period *time.Time) float64 {
	duration := time.Until(*period)
	return duration.Hours()

}

// UpdateFloatingPeriodBorrowed sets the FloatingPeriod using the provided borrowed_until time.
func (ld *LicenseData) UpdateFloatingPeriodBorrowed(borrowedUntil time.Time) {
	if borrowedUntil.After(*ld.FloatingPeriod) {
		ld.FloatingPeriod = &borrowedUntil
	}
}

// RevokeFloatingLicense releases a floating license by resetting relevant fields
// and decrementing the FloatingInUseDevices count.
func (ld *LicenseData) RevokeFloatingLicense() {
	ld.FloatingPeriod = &time.Time{}
	ld.SetBorrowed(false)
	if ld.FloatingInUseDevices > 0 {
		ld.FloatingInUseDevices--
	}
}

// DecrementTimesActivated reduces the TimesActivated count by one after a successful deactivation.
func (ld *LicenseData) DecrementTimesActivated() {
	if ld.TimesActivated > 0 {
		ld.TimesActivated--
	}
}

// AddUserData adds a key-value pair to the user data.
func (ld *LicenseData) AddUserData(key, value string) {
	if ld.UserData == nil {
		ld.UserData = make(map[string]string)
	}
	ld.UserData[key] = value
}

// RemoveUserData removes a key from the user data.
func (ld *LicenseData) RemoveUserData(key string) {
	delete(ld.UserData, key)
}

func (ld *LicenseData) IsFloatingorFloatingCloud() bool {
	return ld.IsFloating || ld.IsFloatingCloud
}

// --- feature manager --- //

func (ld *LicenseData) GetFeature(featureCode string) *LicenseFeature {
	return nil
}
func (ld *LicenseData) GetFeatures(featureCode string) []*LicenseFeature {
	return nil
}
func (ld *LicenseData) FeatureCount() int {
	if ld.FeatureManager.LicenseFeatures == nil {
		return 0
	}
	return len(ld.FeatureManager.LicenseFeatures)
}

func (ld *LicenseData) UpdateFeatureConsumption(featureCode string, value int) error {
	err := ld.FeatureManager.UpdateFeatureConsumption(featureCode, value)
	if err != nil {
		return err
	}
	ld.IsDirty = true
	return nil
}

func (ld *LicenseData) RegisterFloatingFeature(featureCode string, floating_in_use_count int) error {
	err := ld.FeatureManager.RegisterFloatingFeature(featureCode, floating_in_use_count)
	if err != nil {
		return err
	}
	ld.IsDirty = true
	return nil
}
func (ld *LicenseData) ReleaseFloatingFeature(featureCode string) error {
	err := ld.FeatureManager.ReleaseFloatingFeature(featureCode)
	if err != nil {
		return err
	}
	ld.IsDirty = true
	return nil
}
