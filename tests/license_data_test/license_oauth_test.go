package license_data_test

// import (
// 	"context"
// 	"testing"

// 	"github.com/stretchr/testify/assert"
// )

// func TestOnlineActivationConsumptionWithOauth(t *testing.T) {
// 	// We are using testConsumption product code becasue we know it
// 	// has been set to accept oauth as its required protocol
// 	productCode := "testConsumption"
// 	ls, _, err := SetupClient(true, productCode)
// 	if err != nil {
// 		t.Fatalf("unexpected error: %v", err)
// 	}

// 	ctx := context.Background()

// 	_, err = ls.ActivateLicense(ctx)
// 	if err != nil {
// 		t.Fatalf("unexpected error: %v", err)
// 	}

// 	dh := ls.DataHandler

// 	licenseFile, _ := dh.LoadLicense(productCode)

// 	initial_consumption := licenseFile.LicenseData.TotalConsumptions

// 	ls.UpdateConsumption(1)

// 	ls.SyncConsumption(ctx, false, 0)

// 	current_consumption := ls.LicenseData.TotalConsumptions
// 	assert.Equal(t, initial_consumption+1, current_consumption)

// 	licenseFile2, _ := dh.LoadLicense("testConsumption")
// 	stored_consumption := licenseFile2.LicenseData.TotalConsumptions

// 	assert.Equal(t, stored_consumption, current_consumption)

// }
