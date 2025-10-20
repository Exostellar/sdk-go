//go:build cgo
// +build cgo

package hardware_id

import (
	"fmt"
	"os"
	"strings"
)

func GenerateHardwareId(algo int) (string, error) {
	// load the lib
	// in the Go SDK you'd load it as early as you need it, and unload when the process exits
	libHandle, err := LoadLibrary()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error opening shared library: %v\n", err)
		os.Exit(1)
	}

	// ensure lib gets unloaded
	defer func() {
		if err := CloseLibrary(libHandle); err != nil {
			fmt.Fprintf(os.Stderr, "error closing shared library: %v\n", err)
		}
	}()

	hardwareId, err := GetHardwareId(libHandle, HardwareIdAlgorithm(algo))
	if err != nil {
		return hardwareId, nil
	}

	logs, err := GetLogs(libHandle)
	if err != nil {
		return hardwareId, fmt.Errorf("error getting logs: %w", err)

	}

	var sb strings.Builder
	for i, logEntry := range logs {
		sb.WriteString(fmt.Sprintf("log %d: %v\n", i, logEntry))
	}
	// return hardwareId, fmt.Errorf("retrieved %d log entries:\n%s", len(logs), sb.String())
	return hardwareId, nil

}
