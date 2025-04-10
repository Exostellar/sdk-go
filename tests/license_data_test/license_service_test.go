package license_data_test

import (
	"context"
	"fmt"
	"time"

	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gitlab.com/l3178/sdk-go/core/auth"
	core_errors "gitlab.com/l3178/sdk-go/core/errors"
	"gitlab.com/l3178/sdk-go/core/models/types"
	"gitlab.com/l3178/sdk-go/data_handler"
	"gitlab.com/l3178/sdk-go/license_manager"
)

func SetupClient(useOAuth bool, productCode string) (*license_manager.LicenseManager, *types.LicenseData, error) {

	config_file, err := ReadConfig()
	if err != nil {
		return nil, nil, err
	}

	productAuth, exists := config_file.Products[productCode]

	if !exists {
		return nil, nil, fmt.Errorf("product code '%s' not found in configuration", productCode)
	}

	var ls *license_manager.LicenseManager
	// change for user-based licenses
	if useOAuth {
		// don't forget to set up the crypto key in OAuth mode
		ls, _ = license_manager.NewLicenseManagerOAuth(config_file.ClientId, config_file.ClientSecret, config_file.CryptoProviderKey, productCode, auth.FromKey(productAuth.LicenseKey))
	} else {
		// in this mode, the crypto key is the same as the shared key. You can change it later
		ls, _ = license_manager.NewLicenseManager(config_file.ApiKey, config_file.SharedKey, productCode, auth.FromKey(productAuth.LicenseKey))
	}

	license_data := ls.LicenseData

	return ls, license_data, nil

}

func TestActivateLicense(t *testing.T) {

	ls, _, err := SetupClient(false, "test")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	ctx := context.Background()

	t.Run("check activate", func(t *testing.T) {
		ld, err := ls.ActivateLicense(ctx)

		assert.Nil(t, err)
		assert.NotNil(t, ld)
		assert.True(t, ld.IsActive)

		dh := ls.DataHandler
		licenseFile, err := dh.Load("test")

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
		err = ls.DeactivateLicense(ctx, false)
		assert.Equal(t, nil, err)
	})

	t.Run("check deactivate with clear storage", func(t *testing.T) {
		_, err := ls.ActivateLicense(ctx)
		assert.Nil(t, err)

		err = ls.DeactivateLicense(ctx, true)
		assert.Equal(t, nil, err)

		dh := ls.DataHandler
		_, err = dh.Load("test")
		assert.NotNil(t, err)

	})

}

// Note: When testing with a file in Go, the test cache can cause the file state to appear unchanged in subsequent runs.
// This happens because Go reuses cached test results for identical inputs, which is standard behavior for efficiency.
// For example, you might see the file state change during the first test run, but it remains the same in repeated runs
// due to caching. To disable caching and ensure the tests always execute afresh, run the following command:
// go test ./tests/license_data_test/license_manager_test.go -count=1 -v
func TestLicenseConsumption(t *testing.T) {

	ls, _, err := SetupClient(false, "testConsumption")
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
		dh := ls.DataHandler
		licenseFile, _ := dh.Load("testConsumption")
		initial_consumption := licenseFile.LicenseData.TotalConsumptions

		ls.UpdateConsumption(1)

		ls.SyncConsumption(ctx, false, 0)

		current_consumption := ls.LicenseData.TotalConsumptions
		assert.Equal(t, initial_consumption+1, current_consumption)

		licenseFile2, _ := dh.Load("testConsumption")
		stored_consumption := licenseFile2.LicenseData.TotalConsumptions

		assert.Equal(t, stored_consumption, current_consumption)
	})
}

func TestLicenseFeatureConsumption(t *testing.T) {

	featureCode := "c1"
	productCode := "toff"

	ls, _, err := SetupClient(false, productCode)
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

		dh := ls.DataHandler
		fm := ld.FeatureManager
		feature, err := fm.GetFeature(featureCode)

		assert.Nil(t, err)
		initial_consumption := feature.TotalConsumptions

		err = ls.UpdateFeatureConsumption(featureCode, 1, true)
		assert.Nil(t, err)
		assert.Equal(t, 1, feature.LocalConsumptions)

		err = ls.SyncFeatureConsumption(ctx)
		assert.Nil(t, err)

		current_consumption := feature.TotalConsumptions
		assert.Equal(t, initial_consumption+1, current_consumption)

		licenseFile2, _ := dh.Load(productCode)
		fm = licenseFile2.LicenseData.FeatureManager
		feature, err = fm.GetFeature(featureCode)
		assert.Nil(t, err)
		stored_consumption := feature.TotalConsumptions

		assert.Equal(t, stored_consumption, current_consumption)
	})
}

func TestActivateDisabledLicense(t *testing.T) {

	ls, _, err := SetupClient(false, "testDisabled")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	ctx := context.Background()
	var ld *types.LicenseData
	t.Run("test license online check and floating release", func(t *testing.T) {
		ld, err = ls.ActivateLicense(ctx)
		assert.Nil(t, ld)
		assert.Equal(t, core_errors.LicenseActivationFail(), err)
	})
}

func TestExpiredLicenseCheck(t *testing.T) {

	// use a license that has been activated and then expired after that.
	ls, _, err := SetupClient(false, "test")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	ctx := context.Background()
	var ld *types.LicenseData
	t.Run("test license online check and floating release", func(t *testing.T) {
		ld, err = ls.CheckLicense(ctx)
		assert.Nil(t, err)

		assert.True(t, ld.IsExpired)

		local_check_return_value := ls.LocalCheck(true)
		assert.True(t, local_check_return_value.IsExpired)
	})
}

func TestLicenseCheckAndRelease(t *testing.T) {

	ls, _, err := SetupClient(false, "test")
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

		dh := ls.DataHandler
		licenseFile, _ := dh.Load("test")
		stored_floating_in_use_devices := licenseFile.LicenseData.FloatingInUseDevices
		assert.Equal(t, stored_floating_in_use_devices, current_floating_in_use_devices)
		assert.Equal(t, ld.GracePeriodStartDate, time.Time{})

		endTime := time.Now()
		expected_floating_period_min := startTime.Add(time.Duration(ld.FloatingTimeout) * time.Minute)
		expected_floating_period_max := endTime.Add(time.Duration(ld.FloatingTimeout) * time.Minute)
		assert.True(t, ld.FloatingPeriod.After(expected_floating_period_min) || ld.FloatingPeriod.Equal(expected_floating_period_min), "FloatingPeriod should be after or equal to expected_floating_period_min")
		assert.True(t, ld.FloatingPeriod.Before(expected_floating_period_max) || ld.FloatingPeriod.Equal(expected_floating_period_max), "FloatingPeriod should be before or equal to expected_floating_period_max")

		err = ls.DeactivateLicense(ctx, false)
		assert.Nil(t, err)

		err = ls.ReleaseFloatingLicense(ctx)
		floating_in_use_devices_after_release := ld.FloatingInUseDevices
		assert.Equal(t, initial_floating_in_use_devices, floating_in_use_devices_after_release)

		licenseFile, _ = dh.Load("test")
		stored_floating_in_use_devices = licenseFile.LicenseData.FloatingInUseDevices
		assert.Equal(t, stored_floating_in_use_devices, floating_in_use_devices_after_release)

		err = ls.DeactivateLicense(ctx, false)
		assert.Nil(t, err)
	})
}

func TestLicenseFeatureCheckAndRelease(t *testing.T) {

	productCode := "toff"

	ls, _, err := SetupClient(false, productCode)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// use a floating cloud license

	ctx := context.Background()
	var ld *types.LicenseData
	t.Run("test license online check and floating release", func(t *testing.T) {

		featureCode := "cf"
		ld, err = ls.ActivateLicense(ctx)
		assert.Nil(t, err)
		assert.NotNil(t, ld)
		fm := ld.FeatureManager
		feature, err := fm.GetFeature(featureCode)

		assert.Nil(t, err)
		initial_floating_in_use_count := feature.FloatingInUseCount
		assert.Nil(t, err)

		startTime := time.Now()

		err = ls.CheckLicenseFeature(ctx, featureCode)
		assert.Nil(t, err)
		current_floating_in_use_count := feature.FloatingInUseCount
		assert.Equal(t, initial_floating_in_use_count+1, current_floating_in_use_count)

		dh := ls.DataHandler
		licenseFile, _ := dh.Load(productCode)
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

		err = ls.ReleaseFloatingLicenseFeature(ctx, featureCode)
		assert.Nil(t, err)
		fm = ld.FeatureManager
		feature, err = fm.GetFeature(featureCode)
		assert.Nil(t, err)
		floating_in_use_count_after_release := feature.FloatingInUseCount
		assert.Equal(t, initial_floating_in_use_count, floating_in_use_count_after_release)

		licenseFile, _ = dh.Load(productCode)
		fm = licenseFile.LicenseData.FeatureManager
		feature, err = fm.GetFeature(featureCode)
		assert.Nil(t, err)
		stored_floating_in_use_count = feature.FloatingInUseCount
		assert.Equal(t, stored_floating_in_use_count, floating_in_use_count_after_release)

		err = ls.DeactivateLicense(ctx, false)
		assert.Nil(t, err)
	})
}
func TestLicenseFloatingBorrow(t *testing.T) {

	ls, _, err := SetupClient(false, "testBorrow")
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
		err = ls.BorrowHoursAndDays(ctx, 1, 0)
		assert.Nil(t, err)
		floating_period_after_borrow := ld.FloatingPeriod
		assert.Equal(t, expected, *floating_period_after_borrow)

		expected = time.Now().UTC().Add(time.Duration(3) * time.Hour)
		err = ls.BorrowHoursAndDays(ctx, 3, 0)
		assert.Nil(t, err)
		floating_period_after_borrow = ld.FloatingPeriod
		require.WithinDuration(t, expected, *floating_period_after_borrow, time.Second)

		expected = time.Now().UTC().Add(time.Duration(4) * time.Hour)
		t_b := time.Now().Add(time.Duration(4 * time.Hour)).UTC()
		err = ls.Borrow(ctx, &t_b)
		assert.Nil(t, err)
		floating_period_after_borrow = ld.FloatingPeriod
		require.WithinDuration(t, expected, *floating_period_after_borrow, time.Second)

		expected = time.Now().UTC().Add(time.Duration(5) * time.Hour)
		err = ls.Borrow(ctx, nil)
		assert.Nil(t, err)
		floating_period_after_borrow = ld.FloatingPeriod
		require.WithinDuration(t, expected, *floating_period_after_borrow, time.Second)

		expected = *ld.FloatingPeriod
		err = ls.BorrowHoursAndDays(ctx, 7, 0)
		assert.NotNil(t, err)
		floating_period_after_borrow = ld.FloatingPeriod
		assert.Equal(t, expected, *floating_period_after_borrow)

		err = ls.ReleaseFloatingLicense(ctx)
		assert.Nil(t, err)
		assert.Equal(t, &time.Time{}, ld.FloatingPeriod)

	})
}

// Test Customizable Configuration validates the correct setup of the LicenseManager configuration.
//
// This sample test ensures that the LicenseManager is properly configured with custom parameters.
// Make sure to include the API and Shared keys in `config.yaml` before running this test.
func TestCustomLicenseManagerConfigWithoutOAuth(t *testing.T) {

	productCode := "test"
	config_file, err := ReadConfig()
	if err != nil {
		t.Fatalf("failed to read config file: %v", err)
	}

	productAuth, exists := config_file.Products[productCode]

	if !exists {
		t.Fatalf("product code '%s' not found in configuration", productCode)
	}

	// in this mode, the crypto key is the same as the shared key. You can change it later
	ls, _ := license_manager.NewLicenseManager(config_file.ApiKey, config_file.SharedKey, productCode, auth.FromKey(productAuth.LicenseKey),
		license_manager.WithGracePeriod(72),
		license_manager.WithEnableGuardFile(false),
		license_manager.WithSyncPeriod(6),
		license_manager.WithVerbose(false),
		license_manager.WithVerifySignature(false))

	assert.NotEqual(t, ls.DataHandler, data_handler.DataHandler{})
	assert.NotNil(t, ls.LicenseData)
	assert.NotNil(t, ls.LicenseClient)
	ls_config := ls.LicenseClient.LicenseClientConfiguration
	cryptoKey, err := ls_config.CryptoProvider.GetKey()
	assert.Nil(t, err)
	assert.Equal(t, cryptoKey, config_file.SharedKey)
	assert.False(t, ls_config.Verbose)
	assert.False(t, ls_config.VerifySignature)
	assert.False(t, ls_config.EnableGuardFile)
	assert.Equal(t, ls_config.GracePeriod, 72)
	assert.Equal(t, ls_config.SyncPeriod, 6)

	ls.UpdateConfiguration(license_manager.WithAPIKey("ABC"),
		license_manager.WithGracePeriod(24))
	ls_config = ls.LicenseClient.LicenseClientConfiguration
	assert.Equal(t, ls_config.GracePeriod, 24)
	assert.Equal(t, ls_config.ApiKey, "ABC")

}

// Test Customizable Configuration validates the correct setup of the LicenseManager configuration.
//
// This sample test ensures that the LicenseManager is properly configured with custom parameters.
// Make sure to include the client ID and secret in `config.yaml` before running this test.
func TestCustomLicenseManagerConfigWithOAuth(t *testing.T) {

	productCode := "test"
	config_file, err := ReadConfig()
	if err != nil {
		t.Fatalf("failed to read config file: %v", err)
	}

	productAuth, exists := config_file.Products[productCode]

	if !exists {
		t.Fatalf("product code '%s' not found in configuration", productCode)
	}

	// in this mode, the crypto key is the same as the shared key. You can change it later
	ls, _ := license_manager.NewLicenseManagerOAuth(config_file.ClientId, config_file.ClientSecret, config_file.CryptoProviderKey, productCode, auth.FromKey(productAuth.LicenseKey),
		license_manager.WithGracePeriod(72),
		license_manager.WithEnableGuardFile(false),
		license_manager.WithSyncPeriod(6),
		license_manager.WithVerbose(false),
		license_manager.WithVerifySignature(false))

	assert.NotEqual(t, ls.DataHandler, data_handler.DataHandler{})
	assert.NotNil(t, ls.LicenseData)
	assert.NotNil(t, ls.LicenseClient)
	ls_config := ls.LicenseClient.LicenseClientConfiguration
	cryptoKey, err := ls_config.CryptoProvider.GetKey()
	assert.Nil(t, err)
	assert.Equal(t, cryptoKey, config_file.CryptoProviderKey)
	assert.False(t, ls_config.Verbose)
	assert.False(t, ls_config.VerifySignature)
	assert.False(t, ls_config.EnableGuardFile)
	assert.Equal(t, ls_config.GracePeriod, 72)
	assert.Equal(t, ls_config.SyncPeriod, 6)

}
