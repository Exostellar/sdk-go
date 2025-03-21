package samples

import (
	"context"
	"fmt"

	"gitlab.com/l3178/sdk-go/core/models/objects"
)

func ExampleCheckCurrentLicense(useOAuth bool, productCode string) error {
	ls, _, err := SetupClient(useOAuth, productCode)
	if err != nil {
		return fmt.Errorf("unexpected error: %v", err) // Logs the error and stops the test if err is not nil
	}
	ctx := context.Background()
	var ld *objects.LicenseData
	ld, err = ls.GetCurrentLicense()
	if err != nil {
		return fmt.Errorf("failed to get current licnse: %w", err)
	}
	fmt.Println("License Data obtained from Current License File: ")
	PrintlnModule(ld)

	new_ld, err := ls.CheckLicense(ctx)

	if err != nil {
		return fmt.Errorf("error occurred while checking licnese: %w", err)
	}

	fmt.Println("License Data obtained from License Check: ")
	PrintlnModule(new_ld)

	return nil

}
