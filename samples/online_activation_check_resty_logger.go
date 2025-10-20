package samples

import (
	"context"
	"fmt"

	"github.com/exostellar/sdk-go/v2/core/models/types"
)

type CustomLogger struct{}

func (fl *CustomLogger) Debugf(format string, v ...interface{}) {}
func (fl *CustomLogger) Errorf(format string, v ...interface{}) {}
func (fl *CustomLogger) Warnf(format string, v ...interface{})  {}

func ExampleOnlineActivationWithCustomLogger(useOAuth bool, productCode string) error {
	lh, err := SetupLicenseHandlerWtithRestyCustom(useOAuth, productCode)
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

	new_ld, err := lh.CheckLicense(ctx)
	fmt.Println("License Data obtained from License Check: ")
	PrintlnModule(new_ld)
	if err != nil {
		fmt.Println("Error occurred while checking licnese: %w", err)
		return err
	}

	ld, local_resp, err := lh.LocalCheck(true)
	fmt.Println("Local Check Response: ", local_resp)

	return nil

}
