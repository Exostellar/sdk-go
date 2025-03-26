package hardware_id

import (
	"github.com/denisbrodbeck/machineid"
	"gitlab.com/l3178/sdk-go/core/configuration"
)

func DefaultHardwareId() (string, error) {
	return machineid.ProtectedID(configuration.SdkName)
}
