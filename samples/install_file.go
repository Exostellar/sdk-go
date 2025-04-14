package samples

import (
	"context"

	core_request "gitlab.com/l3178/sdk-go/core/models/request"

	"fmt"
)

// To be used WITHOUT OAuth.
// This sample uses the deprecated functions for offline license activation.
// These modules were not updated to support OAuth
func ExampleGetInstallFile(useOAuth bool, productCode string) error {
	ls, _, err := SetupClient(useOAuth, productCode)
	if err != nil {
		return fmt.Errorf("unexpected error: %v", err)
	}

	ctx := context.Background()

	// in versions, specify Linux 64 but here linux64.
	filter := core_request.InstallationFileFilter{
		Environment: "linux64",
		Channel:     "prod",
	}

	InstallationFile, err := ls.GetInstallationFile(ctx, "1.0.0", filter)
	if err != nil {
		return err
	}
	fmt.Println("installation file obtained from Activation: ")
	PrintlnModule(InstallationFile)

	return nil
}
