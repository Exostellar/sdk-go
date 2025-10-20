//go:build !cgo
// +build !cgo

package hardware_id

// enum for hardware ID algorithms 
type HardwareIdAlgorithm int

const (
	Default HardwareIdAlgorithm = iota
)

func GenerateHardwareId(algo int) (string, error) {
	return "ERROR-DEVICE-ID-NOT-SET", nil
}
