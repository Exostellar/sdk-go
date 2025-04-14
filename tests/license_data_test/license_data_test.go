package license_data_test

// import (
// 	"context"

// 	"testing"
// 	"time"

// 	"github.com/stretchr/testify/assert"
// 	"gitlab.com/l3178/sdk-go/core/models/types"
// )

// func TestLicenseDataFunctions(t *testing.T) {
// 	// testing a perpetual license
// 	license_manager, license_data, err := SetupClient(false, "test")

// 	if err != nil {
// 		t.Fatalf("unexpected error: %v", err)
// 	}

// 	license_data, err = license_manager.ActivateLicense(context.Background())

// 	if err != nil {
// 		t.Fatalf("unexpected error: %v", err)
// 	}

// 	assert.Nil(t, err)

// 	license_config := license_manager.LicenseClient.LicenseClientConfiguration

// 	t.Run("Check IsActive", func(t *testing.T) {
// 		assert.True(t, license_data.IsActive)
// 	})

// 	t.Run("check product code", func(t *testing.T) {
// 		assert.Equal(t, license_data.ProductCode, "test", "expected test")
// 	})

// 	t.Run("Check Is Perpetual", func(t *testing.T) {
// 		assert.Equal(t, types.LicenseType("perpetual"), license_data.LicenseType)
// 		assert.False(t, license_data.IsTrial)
// 		assert.Equal(t, 0, license_data.TrialPeriod)
// 		assert.Nil(t, license_data.ValidityPeriod)
// 		assert.Nil(t, license_data.MaintenancePeriod)
// 		assert.False(t, license_data.AllowOverages)
// 		assert.Equal(t, 0, license_data.MaxOverages)
// 		assert.Equal(t, 0, license_data.MaxConsumptions)
// 		assert.Equal(t, 0, license_data.TotalConsumptions)
// 		assert.False(t, license_data.AllowUnlimitedConsumptions)
// 		assert.False(t, license_data.ResetConsumption)
// 		assert.Equal(t, "", license_data.ConsumptionPeriod)

// 	})

// 	t.Run("Check Floating Cloud", func(t *testing.T) {
// 		assert.True(t, license_data.IsFloatingCloud)
// 		assert.False(t, license_data.IsFloating)
// 		assert.Equal(t, 120, license_data.FloatingTimeout)
// 		assert.Equal(t, 100, license_data.MaxFloatingUsers)
// 		assert.Equal(t, 0, license_data.MaxBorrowTime)
// 	})

// 	t.Run("check is air-gapped", func(t *testing.T) {
// 		assert.False(t, license_data.IsAirGapped)
// 	})

// 	t.Run("check Is borrowed", func(t *testing.T) {
// 		assert.False(t, license_data.IsBorrowed)
// 		license_data.SetBorrowed(true)
// 		assert.True(t, license_data.IsBorrowed)
// 		license_data.SetBorrowed(false)
// 		assert.False(t, license_data.IsBorrowed)
// 	})

// 	t.Run("Check is offline activated", func(t *testing.T) {
// 		assert.False(t, license_data.IsOfflineActivated)
// 	})

// 	t.Run("Check IsEnabled", func(t *testing.T) {
// 		assert.True(t, license_data.IsEnabled)
// 	})

// 	t.Run("Check IsExpired", func(t *testing.T) {
// 		assert.False(t, license_data.IsExpired)
// 	})

// 	t.Run("Check IsLicensed", func(t *testing.T) {
// 		assert.True(t, license_data.IsLicensed)
// 	})

// 	t.Run("Check IsUnlicensedCopy", func(t *testing.T) {
// 		assert.False(t, license_data.IsUnlicensedCopy)
// 	})

// 	t.Run("Check UpdateActiveFlag", func(t *testing.T) {
// 		license_data.UpdateActiveFlag(false)
// 		assert.False(t, license_data.IsActive)
// 	})

// 	t.Run("Check UpdateActiveFlag", func(t *testing.T) {
// 		license_data.UpdateActiveFlag(true)
// 		assert.True(t, license_data.IsActive)
// 	})

// 	t.Run("Check SetGracePeriodStartDate", func(t *testing.T) {
// 		assert.False(t, license_data.IsGracePeriodStarted())
// 		license_data.ResetGracePeriodStartDate()
// 		assert.False(t, license_data.IsGracePeriodStarted())

// 		startTime := time.Now()

// 		// Update the grace period start date
// 		license_data.UpdateGracePeriodStartDate()

// 		// Capture the current time after updating
// 		endTime := time.Now()

// 		assert.True(t, license_data.IsGracePeriodStarted())

// 		// Check that the updated time is within the acceptable range
// 		assert.True(t, license_data.GracePeriodStartDate.After(startTime) || license_data.GracePeriodStartDate.Equal(startTime), "GracePeriodStartDate should be after or equal to startTime")
// 		assert.True(t, license_data.GracePeriodStartDate.Before(endTime) || license_data.GracePeriodStartDate.Equal(endTime), "GracePeriodStartDate should be before or equal to endTime")
// 	})

// 	t.Run("Check Grace Period End Time", func(t *testing.T) {
// 		gracePeriodHours := license_config.GracePeriod
// 		gracePeriodEnd := license_data.GracePeriodEnd(gracePeriodHours)
// 		assert.Equal(t, gracePeriodEnd, license_data.GracePeriodStartDate.Add(time.Duration(gracePeriodHours)*time.Hour))
// 	})
// }

// func TestConsumptionLicenseDataFunctions(t *testing.T) {
// 	// testing a consumption license
// 	license_manager, license_data, err := SetupClient(false, "testConsumption")

// 	if err != nil {
// 		t.Fatalf("unexpected error: %v", err)
// 	}

// 	license_data, err = license_manager.ActivateLicense(context.Background())

// 	if err != nil {
// 		t.Fatalf("unexpected error: %v", err)
// 	}

// 	assert.Nil(t, err)

// 	license_config := license_manager.LicenseClient.LicenseClientConfiguration

// 	t.Run("Check IsActive", func(t *testing.T) {
// 		assert.True(t, license_data.IsActive)
// 	})

// 	t.Run("check product code", func(t *testing.T) {
// 		assert.Equal(t, license_data.ProductCode, "testConsumption", "expected testConsumption")
// 	})

// 	t.Run("Check Is Consumption", func(t *testing.T) {
// 		assert.Equal(t, types.LicenseType("consumption"), license_data.LicenseType)
// 		assert.False(t, license_data.IsTrial)
// 		assert.Equal(t, 0, license_data.TrialPeriod)
// 		assert.Nil(t, license_data.ValidityPeriod)
// 		expectedDate := time.Date(2025, time.December, 20, 0, 0, 0, 0, time.UTC)
// 		assert.Equal(t, license_data.MaintenancePeriod, &expectedDate)
// 		assert.True(t, license_data.AllowOverages)
// 		assert.Equal(t, 10, license_data.MaxOverages)
// 		assert.Equal(t, 100, license_data.MaxConsumptions)
// 		// assert.Equal(t, 0, license_data.TotalConsumptions)
// 		assert.False(t, license_data.AllowUnlimitedConsumptions)
// 		assert.True(t, license_data.ResetConsumption)
// 		assert.Equal(t, "weekly", license_data.ConsumptionPeriod)

// 	})

// 	t.Run("Check Floating Cloud", func(t *testing.T) {
// 		assert.False(t, license_data.IsFloatingCloud)
// 		assert.False(t, license_data.IsFloating)
// 		assert.Equal(t, 120, license_data.FloatingTimeout)
// 		assert.Equal(t, 0, license_data.MaxFloatingUsers)
// 		assert.Equal(t, 0, license_data.MaxBorrowTime)
// 	})

// 	t.Run("check is air-gapped", func(t *testing.T) {
// 		assert.False(t, license_data.IsAirGapped)
// 	})

// 	t.Run("check Is borrowed", func(t *testing.T) {
// 		assert.False(t, license_data.IsBorrowed)
// 		license_data.SetBorrowed(true)
// 		assert.True(t, license_data.IsBorrowed)
// 		license_data.SetBorrowed(false)
// 		assert.False(t, license_data.IsBorrowed)
// 	})

// 	t.Run("Check is offline activated", func(t *testing.T) {
// 		assert.False(t, license_data.IsOfflineActivated)
// 	})

// 	t.Run("Check IsEnabled", func(t *testing.T) {
// 		assert.True(t, license_data.IsEnabled)
// 	})

// 	t.Run("Check IsExpired", func(t *testing.T) {
// 		assert.False(t, license_data.IsExpired)
// 	})

// 	t.Run("Check IsLicensed", func(t *testing.T) {
// 		assert.True(t, license_data.IsLicensed)
// 	})

// 	t.Run("Check IsUnlicensedCopy", func(t *testing.T) {
// 		assert.False(t, license_data.IsUnlicensedCopy)
// 	})

// 	t.Run("Check UpdateActiveFlag", func(t *testing.T) {
// 		license_data.UpdateActiveFlag(false)
// 		assert.False(t, license_data.IsActive)
// 	})

// 	t.Run("Check UpdateActiveFlag", func(t *testing.T) {
// 		license_data.UpdateActiveFlag(true)
// 		assert.True(t, license_data.IsActive)
// 	})

// 	t.Run("Check SetGracePeriodStartDate", func(t *testing.T) {
// 		assert.False(t, license_data.IsGracePeriodStarted())
// 		license_data.ResetGracePeriodStartDate()
// 		assert.False(t, license_data.IsGracePeriodStarted())

// 		startTime := time.Now()

// 		// Update the grace period start date
// 		license_data.UpdateGracePeriodStartDate()

// 		// Capture the current time after updating
// 		endTime := time.Now()

// 		assert.True(t, license_data.IsGracePeriodStarted())

// 		// Check that the updated time is within the acceptable range
// 		assert.True(t, license_data.GracePeriodStartDate.After(startTime) || license_data.GracePeriodStartDate.Equal(startTime), "GracePeriodStartDate should be after or equal to startTime")
// 		assert.True(t, license_data.GracePeriodStartDate.Before(endTime) || license_data.GracePeriodStartDate.Equal(endTime), "GracePeriodStartDate should be before or equal to endTime")
// 	})

// 	t.Run("Check Grace Period End Time", func(t *testing.T) {
// 		gracePeriodHours := license_config.GracePeriod
// 		gracePeriodEnd := license_data.GracePeriodEnd(gracePeriodHours)
// 		assert.Equal(t, gracePeriodEnd, license_data.GracePeriodStartDate.Add(time.Duration(gracePeriodHours)*time.Hour))
// 	})

// 	t.Run("check validity period is nil", func(t *testing.T) {
// 		assert.Nil(t, license_data.ValidityPeriod)
// 		assert.Nil(t, license_data.ValidityWithGracePeriod())
// 	})

// 	t.Run("consumption Updates", func(t *testing.T) {

// 		err := license_data.UpdateConsumption(50)
// 		if err != nil {
// 			t.Errorf("Unexpected error: %v", err)
// 		}

// 		err = license_data.UpdateConsumption(-30)
// 		if err != nil {
// 			t.Errorf("Unexpected error: %v", err)
// 		}

// 		assert.Equal(t, license_data.LocalConsumptions, 20)
// 		// assert.Equal(t, license_data.TotalConsumptions, 0)

// 		err = license_data.UpdateConsumption(-60)
// 		if err != nil {
// 			t.Errorf("Unexpected error: %v", err)
// 		}
// 		assert.Equal(t, license_data.LocalConsumptions, -40)

// 	})

// 	t.Run("Set Consumption", func(t *testing.T) {
// 		license_data.SetConsumption(100, 200, true, 50, false)
// 		assert.Equal(t, license_data.TotalConsumptions, 100)
// 		assert.Equal(t, license_data.LocalConsumptions, 0)
// 		assert.Equal(t, license_data.MaxConsumptions, 200)
// 		assert.True(t, license_data.AllowOverages)
// 		assert.Equal(t, license_data.MaxOverages, 50)
// 		assert.False(t, license_data.AllowUnlimitedConsumptions)
// 	})

// 	t.Run("Set Unlimited Consumption", func(t *testing.T) {
// 		license_data.SetConsumption(500, 1000, false, 0, true)
// 		assert.True(t, license_data.AllowUnlimitedConsumptions)

// 	})

// 	t.Run("Edge Case: Zero Consumption", func(t *testing.T) {
// 		license_data.SetConsumption(0, 0, false, 0, false)
// 		assert.Equal(t, license_data.TotalConsumptions, 0)
// 		assert.Equal(t, license_data.MaxConsumptions, 0)
// 	})
// }
