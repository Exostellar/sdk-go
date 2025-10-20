package samples

import (
	"context"

	core_request "github.com/exostellar/sdk-go/v2/core/models/request"

	"fmt"
)

// To be used WITHOUT OAuth.
// This sample uses the deprecated functions for offline license activation.
// These modules were not updated to support OAuth
func ExampleGetInstallFile(useOAuth bool, productCode string) error {
	lh, err := SetupLicenseHandler(useOAuth, productCode)
	if err != nil {
		return fmt.Errorf("unexpected error: %v", err)
	}

	ctx := context.Background()

	// in versions, specify Linux 64 but here linux64.
	filter := core_request.InstallationFileFilter{
		Environment: "linux64",
		Channel:     "prod",
	}

	InstallationFile, err := lh.GetInstallationFile(ctx, "1.0.0", filter)
	if err != nil {
		return err
	}
	fmt.Println("installation file obtained from Activation: ")
	PrintlnModule(InstallationFile)

	return nil
}
