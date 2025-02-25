package license_data_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"gitlab.com/l3178/sdk-go/core/models/objects"
)

func TestOnlineActivationConsumptionWithOauth(t *testing.T) {
	// We are using testConsumption product code becasue we know it
	// has been set to accept oauth as its required protocol
	productCode := "testConsumption"
	ls, _, err := SetupClient(productCode)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	ctx := context.Background()
	var ld *objects.LicenseData
	ld, err = ls.ActivateLicense(ctx)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	ds := ls.DataStorage

	licenseFile, _ := ds.LoadLicense(productCode)

	initial_consumption := licenseFile.LicenseData.TotalConsumptions

	ld.UpdateConsumption(1)

	ls.SyncConsumption(ctx, false, 0)

	current_consumption := ls.LicenseData.TotalConsumptions
	assert.Equal(t, initial_consumption+1, current_consumption)

	licenseFile2, _ := ds.LoadLicense("testConsumption")
	stored_consumption := licenseFile2.LicenseData.TotalConsumptions

	assert.Equal(t, stored_consumption, current_consumption)

}
