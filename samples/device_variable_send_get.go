package samples

import (
	"context"
	"fmt"

	core_request "gitlab.com/l3178/sdk-go/core/models/request"
	"gitlab.com/l3178/sdk-go/core/models/types"
)

func ExampleDeviceVarSendGet(useOAuth bool, productCode string) error {
	ls, _, err := SetupClient(useOAuth, productCode)
	if err != nil {
		return fmt.Errorf("unexpected error: %v", err)
	}

	ctx := context.Background()
	var ld *types.LicenseData
	ld, err = ls.ActivateLicense(ctx)
	if err != nil {
		return err
	}
	fmt.Println("License Data obtained from Activation: ")
	PrintlnModule(ld)

	customFields := []core_request.CustomFields{}
	customFields = append(customFields, core_request.CustomFields{Name: "name", Value: "device1"})
	err = ls.SendDeviceData(ctx, customFields)

	if err != nil {
		fmt.Println("Error occurred while sending device data: %w", err)
		return err
	}

	vars, err := ls.GetDeviceVariables(ctx, true)

	if err != nil {
		fmt.Println("Error occurred getting device vars: %w", err)
		return err
	}
	fmt.Println(vars[1])

	return nil

}
