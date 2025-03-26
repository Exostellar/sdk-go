package samples

import (
	"context"
	"fmt"

	"gitlab.com/l3178/sdk-go/core/models/types"
)

func ExampleOnlineActivationBorrow(useOAuth bool, productCode string) error {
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

	new_ld, err := ls.CheckLicense(ctx)

	if err != nil {
		fmt.Println("Error occurred while checking licnese: %w", err)
		return err
	}

	fmt.Println("License Data after license check: ")
	PrintlnModule(new_ld)

	err = ls.BorrowHoursAndDays(ctx, 3, 0)

	// t := time.Now().Add(time.Duration(3 * time.Hour)).UTC()
	// err = ls.Borrow(ctx, &t)

	if err != nil {
		fmt.Println("Error occurred while checking licnese: %w", err)
		return err
	}

	fmt.Println("License Data after borrow: ")
	PrintlnModule(new_ld)

	return nil

}
