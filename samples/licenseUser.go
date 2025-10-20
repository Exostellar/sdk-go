package samples

import (
	"context"
	"fmt"

	"github.com/exostellar/sdk-go/v2/core/models/types"
)

// To be used WITHOUT OAuth.
// This sample uses the deprecated functions for offline license activation.
// These modules were not updated to support OAuth
func ExampleLicenseUser(useOAuth bool, productCode, email string) error {
	lh, err := SetupLicenseHandler(useOAuth, productCode)

	if err != nil {
		return fmt.Errorf("unexpected error: %v", err)
	}

	customer := types.Customer{
		Email: email,
	}

	lu, err := lh.GetLicenseUsers(context.Background(), customer)
	if err != nil {
		return err
	}
	fmt.Println("License Data obtained from Activation: ")
	PrintlnModule(lu)

	return nil
}
