package hardware_id

import (
	"runtime/debug"

	"github.com/denisbrodbeck/machineid"
	"gitlab.com/l3178/sdk-go/v2/core/configuration"
	core_errors "gitlab.com/l3178/sdk-go/v2/core/errors"
)

func MachineId() (string, error) {
	hwid, err := machineid.ProtectedID(configuration.SdkName)
	if err != nil {
		return "", core_errors.MachineIdFailed(err, string(debug.Stack()))
	}
	return hwid, nil
}
