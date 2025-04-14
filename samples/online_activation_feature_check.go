package samples

import (
	"context"
	"fmt"
)

func ExampleOnlineActivationFeatureCheck(useOAuth bool, productCode, featureCode string) error {
	ls, _, err := SetupClient(useOAuth, productCode)
	if err != nil {
		return fmt.Errorf("unexpected error: %v", err)
	}
	ctx := context.Background()
	ld, err := ls.ActivateLicense(ctx)
	if err != nil {
		return err
	}
	fmt.Println("License Data obtained from Activation: ")
	PrintlnModule(ld)

	ld, err = ls.CheckLicenseFeature(ctx, featureCode)
	fmt.Println("error: ", err)

	fmt.Println("License Data After Feature Check: ")
	PrintlnModule(ld)

	return err

}

func ExampleOnlineActivationFeatureRelease(useOAuth bool, productCode, featureCode string) error {
	ls, _, err := SetupClient(useOAuth, productCode)
	if err != nil {
		return fmt.Errorf("unexpected error: %v", err)
	}
	ctx := context.Background()
	ld, err := ls.ActivateLicense(ctx)
	if err != nil {
		return err
	}
	fmt.Println("License Data obtained from Activation: ")
	PrintlnModule(ld)

	ld, err = ls.ReleaseFloatingLicenseFeature(ctx, featureCode)
	fmt.Println("error: ", err)

	fmt.Println("License Data After Feature Release: ")
	PrintlnModule(ld)

	return err

}
