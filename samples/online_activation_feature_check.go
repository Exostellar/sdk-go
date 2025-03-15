package samples

import (
	"context"
	"fmt"
)

func ExampleOnlineActivationFeatureCheck(useOAuth bool, productCode, featureCode string) error {
	ls, _, err := SetupClient(useOAuth, productCode)
	if err != nil {
		return fmt.Errorf("unexpected error: %v", err) // Logs the error and stops the test if err is not nil
	}
	ctx := context.Background()
	// _, err = ls.ActivateLicense(ctx)
	// if err != nil {
	// 	return err
	// }

	_, err = ls.GetCurrentLicense(productCode)
	if err != nil {
		return err
	}

	err = ls.CheckLicenseFeature(ctx, featureCode)
	// err = ls.ReleaseFloatingLicenseFeature(ctx, featureCode)
	fmt.Println("error: ", err)

	return nil

}
