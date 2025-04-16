package samples

import (
	"context"
	"fmt"
)

// To be used WITHOUT OAuth.
// This sample uses the deprecated functions for offline license activation.
// These modules were not updated to support OAuth
func ExampleGetProductDetails(useOAuth bool, productCode string) error {
	lh, err := SetupLicenseHandler(useOAuth, productCode)

	if err != nil {
		return fmt.Errorf("unexpected error: %v", err)
	}

	ctx := context.Background()

	product_det, err := lh.GetProductDetails(ctx, true, true)
	if err != nil {
		return err
	}
	fmt.Println("product details obtained from server: ")
	PrintlnModule(product_det)

	return nil
}
