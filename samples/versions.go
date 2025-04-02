package samples

import (
	"context"
	"fmt"

	core_request "gitlab.com/l3178/sdk-go/core/models/request"
)

// To be used WITHOUT OAuth.
// This sample uses the deprecated functions for offline license activation.
// These modules were not updated to support OAuth
func ExampleGetVersions(useOAuth bool, productCode string) error {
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

	filter := core_request.InstallationFileFilter{
		Environment: "Linux 64",
		Channel:     "prod",
	}

	versionsList, err := ls.GetVersionList(ctx, filter)
	if err != nil {
		return err
	}
	fmt.Println("Versions obtained for product: ")
	PrintlnModule(versionsList)

	return nil
}
