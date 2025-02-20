package license_data_test

import (
	"context"
	"fmt"
	"time"

	"testing"

	"github.com/stretchr/testify/assert"
	"gitlab.com/l3178/sdk-go/core/auth"
	"gitlab.com/l3178/sdk-go/core/models/objects"
	"gitlab.com/l3178/sdk-go/license_file"
	"gitlab.com/l3178/sdk-go/license_service"
)

func SetupClient(productCode string) (*license_service.LicenseService, auth.Auth, string, error) {

	config_file, err := ReadConfig()
	if err != nil {
		return nil, auth.Auth{}, config_file.SharedKey, err
	}

	productAuth, exists := config_file.Products[productCode]

	authData := auth.Auth{
		KeyAuth: auth.KeyAuth{Key: productAuth.LicenseKey},
		BasicAuth: auth.BasicAuth{Username: productAuth.Username,
			Password: productAuth.Password,
		},
	}

	if !exists {
		return nil, authData, config_file.SharedKey, fmt.Errorf("product code '%s' not found in configuration", productCode)
	}

	ls := license_service.LicenseService{}

	license_data := &objects.LicenseData{
		AuthenticationData: auth.FromKey(productAuth.LicenseKey),
	}

	ls.LicenseData = license_data

	ls.Configure(config_file.ApiKey, config_file.SharedKey, productCode, true, true, true, license_file.DefaultCryptoProvider{}, license_file.DefaultDataLocation{}, 48, 1)

	// license_data, err := ls.ActivateLicense(context.Background(), auth.FromKey(productAuth.LicenseKey))

	return &ls, authData, config_file.SharedKey, nil

}

func TestActivateLicense(t *testing.T) {

	ls, _, sharedKey, err := SetupClient("test")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	ctx := context.Background()

	t.Run("check activate", func(t *testing.T) {
		ld, err := ls.ActivateLicense(ctx)

		assert.Nil(t, err)
		assert.NotNil(t, ld)
		assert.True(t, ld.IsActive)

		ds := license_file.DataStorage{
			CryptoProvider: license_file.DefaultCryptoProvider{},
			DataLocation:   license_file.DefaultDataLocation{},
		}
		licenseFile, err := ds.LoadLicense("test", sharedKey)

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
		assert.Nil(t, err)
	})

	t.Run("check deactivate with clear storage", func(t *testing.T) {
		_, err := ls.ActivateLicense(ctx)
		assert.Nil(t, err)

		err = ls.DeactivateLicense(ctx, true)
		assert.Nil(t, err)

		ds := license_file.DataStorage{
			CryptoProvider: license_file.DefaultCryptoProvider{},
			DataLocation:   license_file.DefaultDataLocation{},
		}
		_, err = ds.LoadLicense("test", "cJ0xdmGw1xrU9l8f4Mv-eKg89iBt0ybC5zxclDD5s3w")
		assert.NotNil(t, err)
		fmt.Println(err)

	})

}

// Note: When testing with a file in Go, the test cache can cause the file state to appear unchanged in subsequent runs.
// This happens because Go reuses cached test results for identical inputs, which is standard behavior for efficiency.
// For example, you might see the file state change during the first test run, but it remains the same in repeated runs
// due to caching. To disable caching and ensure the tests always execute afresh, run the following command:
// go test ./tests/license_data_test/license_service_test.go -count=1 -v
func TestLicenseConsumption(t *testing.T) {

	ls, _, sharedKey, err := SetupClient("testConsumption")
	if err != nil {
		t.Fatalf("unexpected error: %v", err) // Logs the error and stops the test if err is not nil
	}

	ctx := context.Background()
	var ld *objects.LicenseData

	t.Run("check activate", func(t *testing.T) {
		ld, err = ls.ActivateLicense(ctx)

		assert.Nil(t, err)
		assert.NotNil(t, ld)
		assert.True(t, ld.IsActive)

	})

	t.Run("test consumption", func(t *testing.T) {
		ds := license_file.DataStorage{
			CryptoProvider: license_file.DefaultCryptoProvider{},
			DataLocation:   license_file.DefaultDataLocation{},
		}
		licenseFile, _ := ds.LoadLicense("testConsumption", sharedKey)
		initial_consumption := licenseFile.LicenseData.TotalConsumptions

		ld.UpdateConsumption(1)

		ls.SyncConsumption(ctx, false, 0)

		current_consumption := ls.LicenseData.TotalConsumptions
		assert.Equal(t, initial_consumption+1, current_consumption)

		licenseFile2, _ := ds.LoadLicense("testConsumption", sharedKey)
		stored_consumption := licenseFile2.LicenseData.TotalConsumptions

		assert.Equal(t, stored_consumption, current_consumption)
	})
}

func TestLicenseCheck(t *testing.T) {

	ls, _, sharedKey, err := SetupClient("test")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	ctx := context.Background()
	var ld *objects.LicenseData
	t.Run("test license online check", func(t *testing.T) {

		ld, err = ls.ActivateLicense(ctx)
		initial_floating_in_use_devices := ld.FloatingInUseDevices
		assert.Nil(t, err)

		startTime := time.Now()

		ld, err = ls.CheckLicense(ctx)
		current_floating_in_use_devices := ld.FloatingInUseDevices
		assert.Equal(t, initial_floating_in_use_devices+1, current_floating_in_use_devices)

		ds := license_file.DataStorage{
			CryptoProvider: license_file.DefaultCryptoProvider{},
			DataLocation:   license_file.DefaultDataLocation{},
		}
		licenseFile, _ := ds.LoadLicense("test", sharedKey)
		stored_floating_in_use_devices := licenseFile.LicenseData.FloatingInUseDevices
		assert.Equal(t, stored_floating_in_use_devices, current_floating_in_use_devices)
		assert.Equal(t, ld.GracePeriodStartDate, time.Time{})

		endTime := time.Now()
		expected_floating_period_min := startTime.Add(time.Duration(ld.FloatingTimeout) * time.Hour)
		expected_floating_period_max := endTime.Add(time.Duration(ld.FloatingTimeout) * time.Hour)
		assert.True(t, ld.FloatingPeriod.After(expected_floating_period_min) || ld.FloatingPeriod.Equal(expected_floating_period_min), "FloatingPeriod should be after or equal to expected_floating_period_min")
		assert.True(t, ld.FloatingPeriod.Before(expected_floating_period_max) || ld.FloatingPeriod.Equal(expected_floating_period_max), "FloatingPeriod should be before or equal to expected_floating_period_max")

		err = ls.DeactivateLicense(ctx, false)
		assert.Nil(t, err)
	})
}

func TestLicenseFloatingRelease(t *testing.T) {

	ls, _, sharedKey, err := SetupClient("test")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	ctx := context.Background()
	var ld *objects.LicenseData

	t.Run("test license floating release", func(t *testing.T) {

		ld, err = ls.ActivateLicense(ctx)
		initial_floating_in_use_devices := ld.FloatingInUseDevices
		assert.Nil(t, err)

		ld, err = ls.CheckLicense(ctx)
		floating_in_use_devices_after_check := ld.FloatingInUseDevices
		assert.Equal(t, initial_floating_in_use_devices+1, floating_in_use_devices_after_check)

		err = ls.ReleaseFloatingLicense(ctx)
		floating_in_use_devices_after_release := ld.FloatingInUseDevices
		assert.Equal(t, initial_floating_in_use_devices, floating_in_use_devices_after_release)

		ds := license_file.DataStorage{
			CryptoProvider: license_file.DefaultCryptoProvider{},
			DataLocation:   license_file.DefaultDataLocation{},
		}
		licenseFile, _ := ds.LoadLicense("test", sharedKey)
		stored_floating_in_use_devices := licenseFile.LicenseData.FloatingInUseDevices
		assert.Equal(t, stored_floating_in_use_devices, floating_in_use_devices_after_release)

		err = ls.DeactivateLicense(ctx, false)
		assert.Nil(t, err)
	})
}

func TestLicenseFloatingBorrow(t *testing.T) {

	ls, _, _, err := SetupClient("testBorrow")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	ctx := context.Background()
	var ld *objects.LicenseData

	t.Run("test license floating release", func(t *testing.T) {

		ld, err = ls.ActivateLicense(ctx)
		assert.Nil(t, err)

		ld, err = ls.CheckLicense(ctx)

		initial_floating_period := ld.FloatingPeriod

		err = ls.Borrow(ctx, nil)

		floating_period_after_borrow := ld.FloatingPeriod

		assert.Equal(t, initial_floating_period.Add(time.Duration(ld.MaxBorrowTime)*time.Hour), *floating_period_after_borrow)

	})
}
