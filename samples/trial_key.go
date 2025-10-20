package samples

import (
	"fmt"

	"github.com/exostellar/sdk-go/v2/core/models/types"
)

// To be used WITHOUT OAuth.
// This sample uses the deprecated functions for offline license activation.
// These modules were not updated to support OAuth
func ExampleTrialKey(useOAuth bool, productCode string) error {
	lh, err := SetupLicenseHandler(useOAuth, productCode)
	if err != nil {
		return fmt.Errorf("unexpected error: %v", err)
	}

	customer := types.Customer{
		Email:     "fa.bagheri.a@gmail.com",
		FirstName: "fatemeh",
		City:      "vancouver",
	}

	ld, err := lh.GetTrialKey(customer, "")
	if err != nil {
		return err
	}
	fmt.Println("Auth Data obtained from trial license: ")
	PrintlnModule(ld)

	return nil
}
