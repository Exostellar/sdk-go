package license_data_test

import (
	"context"
	"fmt"
	"time"

	"testing"

	"github.com/stretchr/testify/assert"
	"gitlab.com/l3178/sdk-go/core/auth"
	"gitlab.com/l3178/sdk-go/core/models/types"
	"gitlab.com/l3178/sdk-go/license_client/license_handler"
)

func SetupClient(useOAuth bool, productCode string) (*license_handler.LicenseHandler, *types.LicenseData, error) {

	config_file, err := ReadConfig()
	if err != nil {
		return nil, nil, err
	}

	productAuth, exists := config_file.Products[productCode]

	if !exists {
		return nil, nil, fmt.Errorf("product code '%s' not found in configuration", productCode)
	}

	c := license_handler.LicenseHandlerConfig{
		ApiKey:      config_file.ApiKey,
		SharedKey:   config_file.SharedKey,
		ProductCode: productCode,
		AuthData:    auth.FromKey(productAuth.LicenseKey),
		OAuth:       useOAuth,
	}

	lh, _ := license_handler.NewLicenseHandler(c)

	license_data := lh.LicenseManager.LicenseData

	return lh, license_data, nil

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

func TestLicenseCheck(t *testing.T) {

	ls, _, err := SetupClient(false, "test")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	ctx := context.Background()
	var ld *types.LicenseData
	t.Run("test license online check", func(t *testing.T) {

		ld, err = ls.ActivateLicense(ctx)
		initial_floating_in_use_devices := ld.FloatingInUseDevices
		assert.Nil(t, err)

		startTime := time.Now()

		ld, err = ls.CheckLicense(ctx)
		assert.Nil(t, err)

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

		_, err = ls.DeactivateLicense(ctx, false)
		assert.Nil(t, err)
	})
}

func TestLicenseFloatingRelease(t *testing.T) {

	ls, _, err := SetupClient(false, "test")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	ctx := context.Background()
	var ld *types.LicenseData

	t.Run("test license floating release", func(t *testing.T) {

		ld, err = ls.ActivateLicense(ctx)
		initial_floating_in_use_devices := ld.FloatingInUseDevices
		assert.Nil(t, err)
		assert.NotNil(t, ld)

		ld, err = ls.CheckLicense(ctx)
		floating_in_use_devices_after_check := ld.FloatingInUseDevices
		assert.Equal(t, initial_floating_in_use_devices+1, floating_in_use_devices_after_check)

		ld, err = ls.ReleaseFloatingLicense(ctx)
		assert.Nil(t, err)

		floating_in_use_devices_after_release := ld.FloatingInUseDevices
		assert.Equal(t, initial_floating_in_use_devices, floating_in_use_devices_after_release)

		dh := ls.Storage
		licenseFile, _ := dh.LoadLicense("test")
		stored_floating_in_use_devices := licenseFile.LicenseData.FloatingInUseDevices
		assert.Equal(t, stored_floating_in_use_devices, floating_in_use_devices_after_release)

		_, err = ls.DeactivateLicense(ctx, false)
		assert.Nil(t, err)
	})
}

// func TestLicenseFloatingBorrow(t *testing.T) {

// 	ls, _, err := SetupClient(false, "testBorrow")
// 	if err != nil {
// 		t.Fatalf("unexpected error: %v", err)
// 	}

// 	ctx := context.Background()
// 	var ld *types.LicenseData

// 	t.Run("test license floating release", func(t *testing.T) {

// 		ld, err = ls.ActivateLicense(ctx)
// 		assert.Nil(t, err)

// 		ld, err = ls.CheckLicense(ctx)

// 		initial_floating_period := ld.FloatingPeriod

// 		err = ls.Borrow(ctx, nil)

// 		floating_period_after_borrow := ld.FloatingPeriod

// 		assert.Equal(t, initial_floating_period.Add(time.Duration(ld.MaxBorrowTime)*time.Hour), *floating_period_after_borrow)

// 	})
// }

// // Test Customizable Configuration validates the correct setup of the LicenseManager configuration.
// //
// // This sample test ensures that the LicenseManager is properly configured with custom parameters.
// // Make sure to include the API and Shared keys in `config.yaml` before running this test.
// func TestCustomLicenseManagerConfigWithoutOAuth(t *testing.T) {

// 	productCode := "test"
// 	config_file, err := ReadConfig()
// 	if err != nil {
// 		t.Fatalf("failed to read config file: %v", err)
// 	}

// 	productAuth, exists := config_file.Products[productCode]

// 	if !exists {
// 		t.Fatalf("product code '%s' not found in configuration", productCode)
// 	}

// 	// in this mode, the crypto key is the same as the shared key. You can change it later
// 	ls, _ := license_manager.NewLicenseManager(config_file.ApiKey, config_file.SharedKey, productCode, auth.FromKey(productAuth.LicenseKey),
// 		license_manager.WithGracePeriod(72),
// 		license_manager.WithEnableGuardFile(false),
// 		license_manager.WithSyncPeriod(6),
// 		license_manager.WithVerbose(false),
// 		license_manager.WithVerifySignature(false))

// 	// assert.NotEqual(t, ls.DataHandler, data_handler.DataHandler{})
// 	assert.NotNil(t, ls.LicenseData)
// 	assert.NotNil(t, ls.LicenseClient)
// 	ls_config := ls.LicenseClient.LicenseClientConfiguration
// 	cryptoKey, err := ls_config.CryptoProvider.GetKey()
// 	assert.Nil(t, err)
// 	assert.Equal(t, cryptoKey, config_file.SharedKey)
// 	assert.False(t, ls_config.Verbose)
// 	assert.False(t, ls_config.VerifySignature)
// 	assert.False(t, ls_config.EnableGuardFile)
// 	assert.Equal(t, ls_config.GracePeriod, 72)
// 	assert.Equal(t, ls_config.SyncPeriod, 6)

// 	ls.UpdateConfiguration(license_manager.WithAPIKey("ABC"),
// 		license_manager.WithGracePeriod(24))
// 	ls_config = ls.LicenseClient.LicenseClientConfiguration
// 	assert.Equal(t, ls_config.GracePeriod, 24)
// 	assert.Equal(t, ls_config.ApiKey, "ABC")

// }

// // Test Customizable Configuration validates the correct setup of the LicenseManager configuration.
// //
// // This sample test ensures that the LicenseManager is properly configured with custom parameters.
// // Make sure to include the client ID and secret in `config.yaml` before running this test.
// func TestCustomLicenseManagerConfigWithOAuth(t *testing.T) {

// 	productCode := "test"
// 	config_file, err := ReadConfig()
// 	if err != nil {
// 		t.Fatalf("failed to read config file: %v", err)
// 	}

// 	productAuth, exists := config_file.Products[productCode]

// 	if !exists {
// 		t.Fatalf("product code '%s' not found in configuration", productCode)
// 	}

// 	// in this mode, the crypto key is the same as the shared key. You can change it later
// 	ls, _ := license_manager.NewLicenseManagerOAuth(config_file.ClientId, config_file.ClientSecret, config_file.CryptoProviderKey, productCode, auth.FromKey(productAuth.LicenseKey),
// 		license_manager.WithGracePeriod(72),
// 		license_manager.WithEnableGuardFile(false),
// 		license_manager.WithSyncPeriod(6),
// 		license_manager.WithVerbose(false),
// 		license_manager.WithVerifySignature(false))

// 	// assert.NotEqual(t, ls.DataHandler, data_handler.DataHandler{})
// 	assert.NotNil(t, ls.LicenseData)
// 	assert.NotNil(t, ls.LicenseClient)
// 	ls_config := ls.LicenseClient.LicenseClientConfiguration
// 	cryptoKey, err := ls_config.CryptoProvider.GetKey()
// 	assert.Nil(t, err)
// 	assert.Equal(t, cryptoKey, config_file.CryptoProviderKey)
// 	assert.False(t, ls_config.Verbose)
// 	assert.False(t, ls_config.VerifySignature)
// 	assert.False(t, ls_config.EnableGuardFile)
// 	assert.Equal(t, ls_config.GracePeriod, 72)
// 	assert.Equal(t, ls_config.SyncPeriod, 6)

// }
