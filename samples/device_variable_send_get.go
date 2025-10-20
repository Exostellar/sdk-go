package samples

import (
	"context"
	"fmt"

	core_request "github.com/exostellar/sdk-go/v2/core/models/request"
	"github.com/exostellar/sdk-go/v2/core/models/types"
)

func ExampleDeviceVarSendGet(useOAuth bool, productCode string) error {
	lh, err := SetupLicenseHandler(useOAuth, productCode)

	if err != nil {
		return fmt.Errorf("unexpected error: %v", err)
	}

	ctx := context.Background()
	var ld *types.LicenseData
	ld, err = lh.ActivateLicense(ctx)
	if err != nil {
		return err
	}
	fmt.Println("License Data obtained from Activation: ")
	PrintlnModule(ld)

	customFields := []core_request.CustomFields{}
	customFields = append(customFields, core_request.CustomFields{Name: "name", Value: "device1"})
	err = lh.SendDeviceData(ctx, customFields)

	if err != nil {
		fmt.Println("Error occurred while sending device data: %w", err)
		return err
	}

	vars, err := lh.GetDeviceVariables(ctx, true)

	if err != nil {
		fmt.Println("Error occurred getting device vars: %w", err)
		return err
	}
	fmt.Println(vars[1])

	return nil

}
