package hardware_id

import (
	"runtime/debug"

	"github.com/denisbrodbeck/machineid"
	"github.com/exostellar/sdk-go/v2/core/configuration"
	core_errors "github.com/exostellar/sdk-go/v2/core/errors"
)

func MachineId() (string, error) {
	hwid, err := machineid.ProtectedID(configuration.SdkName)
	if err != nil {
		return "", core_errors.MachineIdFailed(err, string(debug.Stack()))
	}
	return hwid, nil
}
