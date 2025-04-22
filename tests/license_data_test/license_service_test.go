package license_data_test

import (
	"context"
	"fmt"
	"time"

	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gitlab.com/l3178/sdk-go/core/auth"
	"gitlab.com/l3178/sdk-go/core/models/types"
	"gitlab.com/l3178/sdk-go/license_client/license_handler"
)

func SetupHandler(useOAuth bool, productCode string) (*license_handler.LicenseHandler, *types.LicenseData, error) {

	config_file, err := ReadConfig()
	if err != nil {
		return nil, nil, err
	}

	productAuth, exists := config_file.Products[productCode]

	if !exists {
		return nil, nil, fmt.Errorf("product code '%s' not found in configuration", productCode)
	}

	c := license_handler.LicenseHandlerConfig{
		ApiKey:            config_file.ApiKey,
		SharedKey:         config_file.SharedKey,
		ClientId:          config_file.ClientId,
		ClientSecret:      config_file.ClientSecret,
		CryptoProviderKey: config_file.CryptoProviderKey,
		ProductCode:       productCode,
		AuthData:          auth.FromKey(productAuth.LicenseKey),
		OAuth:             useOAuth,
	}

	lh, _ := license_handler.NewLicenseHandler(c)

	license_data := lh.LicenseManager.LicenseData

	return lh, license_data, nil

}

func TestActivateLicense(t *testing.T) {

	ls, _, err := SetupHandler(false, "test")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	ctx := context.Background()

	t.Run("check activate", func(t *testing.T) {
		ld, err := ls.ActivateLicense(ctx)

		assert.Nil(t, err)
		assert.NotNil(t, ld)
		assert.True(t, ld.IsActive)

		dh := ls.Storage
		licenseFile, err := dh.LoadLicense("test")

		ld = licenseFile.LicenseData
		assert.Nil(t, err)
		assert.NotNil(t, ld)
		assert.True(t, ld.IsActive)
		assert.True(t, ld.IsValid)
		assert.True(t, ld.IsLicensed)
		assert.False(t, ld.IsUnlicensedCopy)

		assert.Equal(t, licenseFile.LicenseData.ProductCode, "test")
	})

	t.Run("check deactivate without clear storage", func(t *testing.T) {
		_, err = ls.DeactivateLicense(ctx, false)
		assert.Nil(t, err)
	})

	t.Run("check deactivate with clear storage", func(t *testing.T) {
		_, err := ls.ActivateLicense(ctx)
		assert.Nil(t, err)

		_, err = ls.DeactivateLicense(ctx, true)
		assert.Nil(t, err)

		dh := ls.Storage
		_, err = dh.LoadLicense("test")
		assert.NotNil(t, err)

	})

}

// Note: When testing with a file in Go, the test cache can cause the file state to appear unchanged in subsequent runs.
// This happens because Go reuses cached test results for identical inputs, which is standard behavior for efficiency.
// For example, you might see the file state change during the first test run, but it remains the same in repeated runs
// due to caching. To disable caching and ensure the tests always execute afresh, run the following command:
// go test ./tests/license_data_test/license_manager_test.go -count=1 -v
func TestLicenseConsumption(t *testing.T) {

	ls, _, err := SetupHandler(false, "testConsumption")
	if err != nil {
		t.Fatalf("unexpected error: %v", err) // Logs the error and stops the test if err is not nil
	}

	ctx := context.Background()
	var ld *types.LicenseData

	t.Run("check activate", func(t *testing.T) {
		ld, err = ls.ActivateLicense(ctx)

		assert.Nil(t, err)
		assert.NotNil(t, ld)
		assert.True(t, ld.IsActive)

	})

	t.Run("test consumption", func(t *testing.T) {
		dh := ls.Storage
		licenseFile, _ := dh.LoadLicense("testConsumption")
		initial_consumption := licenseFile.LicenseData.TotalConsumptions

		ls.UpdateConsumption(1)

		ls.SyncConsumption(ctx, false, 0)

		current_consumption := ls.LicenseManager.LicenseData.TotalConsumptions
		assert.Equal(t, initial_consumption+1, current_consumption)

		licenseFile2, _ := dh.LoadLicense("testConsumption")
		stored_consumption := licenseFile2.LicenseData.TotalConsumptions

		assert.Equal(t, stored_consumption, current_consumption)
	})
}

func TestLicenseFeatureConsumption(t *testing.T) {

	featureCode := "cf"
	productCode := "toff"

	ls, _, err := SetupHandler(false, productCode)
	if err != nil {
		t.Fatalf("unexpected error: %v", err) // Logs the error and stops the test if err is not nil
	}

	ctx := context.Background()
	var ld *types.LicenseData

	t.Run("test consumption", func(t *testing.T) {
		ld, err = ls.ActivateLicense(ctx)

		assert.Nil(t, err)
		assert.NotNil(t, ld)
		assert.True(t, ld.IsActive)

		dh := ls.Storage
		fm := ld.FeatureManager
		feature, err := fm.GetFeature(featureCode)

		assert.Nil(t, err)
		initial_consumption := feature.TotalConsumptions

		ld, err = ls.LicenseManager.UpdateFeatureConsumption(featureCode, 1, true)
		assert.Nil(t, err)
		assert.Equal(t, 1, feature.LocalConsumptions)

		ld, err = ls.SyncFeatureConsumption(ctx)
		assert.Nil(t, err)

		current_consumption := feature.TotalConsumptions
		assert.Equal(t, initial_consumption+1, current_consumption)

		licenseFile2, _ := dh.LoadLicense(productCode)
		fm = licenseFile2.LicenseData.FeatureManager
		feature, err = fm.GetFeature(featureCode)
		assert.Nil(t, err)
		stored_consumption := feature.TotalConsumptions

		assert.Equal(t, stored_consumption, current_consumption)
	})
}

// func TestActivateDisabledLicense(t *testing.T) {

// 	// use a license that has been disabled.

// 	ls, _, err := SetupHandler(false, "testDisabled")
// 	if err != nil {
// 		t.Fatalf("unexpected error: %v", err)
// 	}

// 	ctx := context.Background()
// 	var ld *types.LicenseData
// 	t.Run("test license online check and floating release", func(t *testing.T) {
// 		ld, err = ls.ActivateLicense(ctx)
// 		assert.Nil(t, ld)
// 		assert.Equal(t, core_errors.LicenseActivationFail(), err)
// 	})
// }

// func TestExpiredLicenseCheck(t *testing.T) {

// 	// use a license that has been activated and then expired after that.
// 	ls, _, err := SetupHandler(false, "test")
// 	if err != nil {
// 		t.Fatalf("unexpected error: %v", err)
// 	}

// 	ctx := context.Background()
// 	var ld *types.LicenseData
// 	t.Run("test license online check and floating release", func(t *testing.T) {
// 		ld, err = ls.CheckLicense(ctx)
// 		assert.Nil(t, err)

// 		assert.True(t, ld.IsExpired)

// 		_, local_check_return_value, _ := ls.LocalCheck(true)
// 		assert.True(t, local_check_return_value.IsExpired)
// 	})
// }

func TestLicenseCheckAndRelease(t *testing.T) {

	ls, _, err := SetupHandler(false, "test")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// use a floating cloud license

	ctx := context.Background()
	var ld *types.LicenseData
	t.Run("test license online check and floating release", func(t *testing.T) {

		ld, err = ls.ActivateLicense(ctx)
		assert.Nil(t, err)
		assert.NotNil(t, ld)
		initial_floating_in_use_devices := ld.FloatingInUseDevices
		assert.Nil(t, err)

		startTime := time.Now()

		ld, err = ls.CheckLicense(ctx)
		assert.NotNil(t, ld)

		current_floating_in_use_devices := ld.FloatingInUseDevices
		assert.Equal(t, initial_floating_in_use_devices+1, current_floating_in_use_devices)

		dh := ls.Storage
		licenseFile, _ := dh.LoadLicense("test")
		stored_floating_in_use_devices := licenseFile.LicenseData.FloatingInUseDevices
		assert.Equal(t, stored_floating_in_use_devices, current_floating_in_use_devices)
		assert.Equal(t, ld.GracePeriodStartDate, time.Time{})

		endTime := time.Now()
		expected_floating_period_min := startTime.Add(time.Duration(ld.FloatingTimeout) * time.Minute)
		expected_floating_period_max := endTime.Add(time.Duration(ld.FloatingTimeout) * time.Minute)
		assert.True(t, ld.FloatingPeriod.After(expected_floating_period_min) || ld.FloatingPeriod.Equal(expected_floating_period_min), "FloatingPeriod should be after or equal to expected_floating_period_min")
		assert.True(t, ld.FloatingPeriod.Before(expected_floating_period_max) || ld.FloatingPeriod.Equal(expected_floating_period_max), "FloatingPeriod should be before or equal to expected_floating_period_max")

		ld, err = ls.ReleaseFloatingLicense(ctx)
		floating_in_use_devices_after_release := ld.FloatingInUseDevices
		assert.Equal(t, initial_floating_in_use_devices, floating_in_use_devices_after_release)

		licenseFile, _ = dh.LoadLicense("test")
		stored_floating_in_use_devices = licenseFile.LicenseData.FloatingInUseDevices
		assert.Equal(t, stored_floating_in_use_devices, floating_in_use_devices_after_release)

		ld, err = ls.DeactivateLicense(ctx, false)
		assert.Nil(t, err)
	})
}

func TestLicenseFeatureCheckAndRelease(t *testing.T) {

	productCode := "toff"

	lh, ld, err := SetupHandler(false, productCode)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// use a floating cloud license

	ctx := context.Background()
	t.Run("test license online check and floating release", func(t *testing.T) {

		featureCode := "cf"
		ld, err = lh.ActivateLicense(ctx)
		assert.Nil(t, err)
		assert.NotNil(t, ld)
		fm := ld.FeatureManager
		feature, err := fm.GetFeature(featureCode)

		assert.Nil(t, err)
		initial_floating_in_use_count := feature.FloatingInUseCount
		assert.Nil(t, err)

		startTime := time.Now()

		ld, err = lh.CheckLicenseFeature(ctx, featureCode)
		assert.Nil(t, err)
		current_floating_in_use_count := feature.FloatingInUseCount
		assert.Equal(t, initial_floating_in_use_count+1, current_floating_in_use_count)

		dh := lh.Storage
		licenseFile, _ := dh.LoadLicense(productCode)
		fm = licenseFile.LicenseData.FeatureManager
		feature, err = fm.GetFeature(featureCode)
		assert.Nil(t, err)
		stored_floating_in_use_count := feature.FloatingInUseCount
		assert.Equal(t, stored_floating_in_use_count, current_floating_in_use_count)

		endTime := time.Now()
		expected_floating_period_min := startTime.Add(time.Duration(feature.FloatingTimeout) * time.Minute)
		expected_floating_period_max := endTime.Add(time.Duration(feature.FloatingTimeout) * time.Minute)
		assert.True(t, feature.FloatingEndDateTime.After(expected_floating_period_min) || feature.FloatingEndDateTime.Equal(expected_floating_period_min), "FloatingPeriod should be after or equal to expected_floating_period_min")
		assert.True(t, feature.FloatingEndDateTime.Before(expected_floating_period_max) || feature.FloatingEndDateTime.Equal(expected_floating_period_max), "FloatingPeriod should be before or equal to expected_floating_period_max")

		ld, err = lh.ReleaseFloatingLicenseFeature(ctx, featureCode)
		assert.Nil(t, err)
		fm = ld.FeatureManager
		feature, err = fm.GetFeature(featureCode)
		assert.Nil(t, err)
		floating_in_use_count_after_release := feature.FloatingInUseCount
		assert.Equal(t, initial_floating_in_use_count, floating_in_use_count_after_release)

		licenseFile, _ = dh.LoadLicense(productCode)
		fm = licenseFile.LicenseData.FeatureManager
		feature, err = fm.GetFeature(featureCode)
		assert.Nil(t, err)
		stored_floating_in_use_count = feature.FloatingInUseCount
		assert.Equal(t, stored_floating_in_use_count, floating_in_use_count_after_release)

		ld, err = lh.DeactivateLicense(ctx, false)
		assert.Nil(t, err)
	})
}

func TestLicenseFloatingBorrow(t *testing.T) {

	ls, _, err := SetupHandler(true, "testBorrow")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	ctx := context.Background()
	var ld *types.LicenseData

	t.Run("test license borrow", func(t *testing.T) {

		ld, err = ls.ActivateLicense(ctx)
		assert.Nil(t, err)

		ld, err = ls.CheckLicense(ctx)

		assert.NotNil(t, ld)

		assert.NotNil(t, ld.FloatingPeriod)

		// max allowed borrow time is 5 hours and floating period is 2 hours
		expected := *ld.FloatingPeriod
		ld, err = ls.BorrowHoursAndDays(ctx, 1, 0)
		assert.Nil(t, err)
		floating_period_after_borrow := ld.FloatingPeriod
		assert.Equal(t, expected, *floating_period_after_borrow)

		expected = time.Now().UTC().Add(time.Duration(3) * time.Hour)
		ld, err = ls.BorrowHoursAndDays(ctx, 3, 0)
		assert.Nil(t, err)
		floating_period_after_borrow = ld.FloatingPeriod
		require.WithinDuration(t, expected, *floating_period_after_borrow, time.Second)

		expected = time.Now().UTC().Add(time.Duration(4) * time.Hour)
		t_b := time.Now().Add(time.Duration(4 * time.Hour)).UTC()
		ld, err = ls.Borrow(ctx, &t_b)
		assert.Nil(t, err)
		floating_period_after_borrow = ld.FloatingPeriod
		require.WithinDuration(t, expected, *floating_period_after_borrow, time.Second)

		expected = time.Now().UTC().Add(time.Duration(5) * time.Hour)
		ld, err = ls.Borrow(ctx, nil)
		assert.Nil(t, err)
		floating_period_after_borrow = ld.FloatingPeriod
		require.WithinDuration(t, expected, *floating_period_after_borrow, time.Second)

		expected = *ld.FloatingPeriod
		ld, err = ls.BorrowHoursAndDays(ctx, 7, 0)
		assert.NotNil(t, err)
		floating_period_after_borrow = ld.FloatingPeriod
		assert.Equal(t, expected, *floating_period_after_borrow)

		ld, err = ls.ReleaseFloatingLicense(ctx)
		assert.Nil(t, err)
		assert.Equal(t, &time.Time{}, ld.FloatingPeriod)

	})
}
