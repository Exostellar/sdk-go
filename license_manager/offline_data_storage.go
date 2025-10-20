package license_manager

import (
	"io/ioutil"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"

	core_errors "github.com/exostellar/sdk-go/v2/core/errors"
	"github.com/exostellar/sdk-go/v2/core/models/types"
)

func (dh *LicenseManager) SaveOfflineRequest(requestData types.OfflineActivationData, path string, isActivation bool, password string) (string, error) {

	if path == "" {
		var fileName string
		if isActivation {
			fileName = "ls_activation.req"
		} else {
			fileName = "ls_deactivation.req"
		}
		data_dir, err := dh.GetDesktopFolder()
		if err != nil {
			return path, err
		}
		path = filepath.Join(data_dir, fileName)
	}

	data := requestData.Data
	err := dh.StoreStringData(path, data)
	if err != nil {
		return path, err
	}
	return path, err
}

func (dh *LicenseManager) ReadOfflineResponseFile(path string) (string, error) {
	path, err := dh.DefaultOfflineResponsePath(path)
	if err != nil {
		return "", err
	}
	return dh.ReadStringData(path)
}

func (dh *LicenseManager) LoadOfflineResponse(data types.OfflineActivationData, filePath string, enabledGuardFile bool, password string) (types.OfflineActivationData, error) {

	dataStr, err := dh.ReadOfflineResponseFile(filePath)
	if err != nil {
		return types.OfflineActivationData{}, err
	}

	data.Data = dataStr

	return data, nil
}

func (dh *LicenseManager) LoadOfflineLicense(filePath string) (string, error) {
	return dh.ReadStringData(filePath)
}

func (dh *LicenseManager) RemoveOfflineActivationData(responseFilePath string) error {

	responseFilePath, err := dh.DefaultOfflineResponsePath(responseFilePath)
	if err != nil {
		return err
	}
	err = dh.RemoveFile(responseFilePath)
	if err != nil {
		return err
	}
	return nil
}

func (dh *LicenseManager) RemoveFile(file_path string) error {
	err := os.Remove(file_path)
	if err != nil {
		return core_errors.RemoveFileFailed(file_path, err, string(debug.Stack()))
	}
	return nil
}

// StoreStringData writes the given string data to the specified file path.
// This can be used with offline activation requests where we store the request in a
// string format
func (dh *LicenseManager) StoreStringData(filePath string, data string) error {
	// Open the file with write and create permissions, truncating if it exists
	file, err := os.OpenFile(filePath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return core_errors.OpenFileFailed(filePath, err, string(debug.Stack()))
	}
	defer file.Close()

	// Write the data to the file
	_, err = file.WriteString(data)
	if err != nil {
		return core_errors.WriteStringToFileFailed(err, string(debug.Stack()))
	}

	return nil
}

// ReadStringData reads the content of the specified file and returns it as a string.
func (dh *LicenseManager) ReadStringData(filePath string) (string, error) {
	// Read the entire file content
	data, err := ioutil.ReadFile(filePath)
	if err != nil {
		return "", core_errors.ReadStringFromFileFailed(filePath, err, string(debug.Stack()))
	}
	return string(data), nil
}

// GetDesktopFolder returns the path to the Desktop folder based on the OS.
func (dh *LicenseManager) GetDesktopFolder() (string, error) {
	switch runtime.GOOS {
	case "windows":
		home, err := os.UserHomeDir()
		if err != nil {
			return "", core_errors.GetDesktopFolderFailed(err.Error(), string(debug.Stack()))
		}
		return filepath.Join(home, "Desktop"), nil

	case "linux", "darwin": // Linux & macOS
		home, exists := os.LookupEnv("HOME")
		if !exists {
			return "", core_errors.GetDesktopFolderFailed("HOME environment variable not found", string(debug.Stack()))
		}
		return filepath.Join(home, "Desktop"), nil

	default:
		return "", core_errors.UnsupportedOS(runtime.GOOS, string(debug.Stack()))
	}
}

func (dh *LicenseManager) DefaultOfflineResponsePath(path string) (string, error) {
	if path == "" {
		data_dir, err := dh.GetDesktopFolder()
		if err != nil {
			return "", err
		}
		path = filepath.Join(data_dir, "ls_activation.lic")
	}
	return path, nil
}
