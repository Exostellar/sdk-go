package hardware_id

import (
	"runtime/debug"

	"github.com/denisbrodbeck/machineid"
	"gitlab.com/l3178/sdk-go/core/configuration"
	core_errors "gitlab.com/l3178/sdk-go/core/errors"
)

func DefaultHardwareId() (string, error) {
	hwid, err := machineid.ProtectedID(configuration.SdkName)
	if err != nil {
		return "", core_errors.DefaultHWIdFailed(err, string(debug.Stack()))
	}
	return hwid, nil
}
