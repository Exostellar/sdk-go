package license_manager

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
	"runtime"

	"gitlab.com/l3178/sdk-go/core/models/types"
	"gitlab.com/l3178/sdk-go/crypto_provider"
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
			return path, fmt.Errorf("failed to save offline request: %w", err)
		}
		path = filepath.Join(data_dir, fileName)
	}

	data := requestData.Data
	err := dh.StoreStringData(path, data)
	if err != nil {
		return path, fmt.Errorf("failed to store offline request string: %w", err)
	}

	if requestData.IsActivation {
		err = dh.SaveGuardFile(requestData.OfflineActivationGuard)
		if err != nil {
			return path, fmt.Errorf("failed to store the guard file: %w", err)
		}
	}
	return path, err
}

func (dh *LicenseManager) ReadOfflineResponseFile(path string) (string, error) {
	path = dh.DefaultOfflineResponsePath(path)
	return dh.ReadStringData(path)
}

func (dh *LicenseManager) SaveGuardFile(guard types.OfflineActivationGuard) error {

	guard_path, err := dh.DataHandler.OfflineGuardPath()
	if err != nil {
		return fmt.Errorf("failed to find default directory: %v. Define custom directory", err)
	}

	encryptedData, err := dh.LicenseClient.CryptoProvider.Encrypt(guard)
	if err != nil {
		return fmt.Errorf("error encrypting JSON: %v", err)
	}

	err = dh.DataHandler.StoreEncryptedData(guard_path, encryptedData)
	if err != nil {
		return fmt.Errorf("error storing encrypted data: %v", err)
	}

	fmt.Println("Guard file successfully stored at", guard_path)

	return nil
}

func (dh *LicenseManager) LoadGuardFile(password string) (types.OfflineActivationGuard, error) {

	guard_path, err := dh.DataHandler.OfflineGuardPath()
	if err != nil {
		return types.OfflineActivationGuard{}, fmt.Errorf("failed to find default directory: %v. Define custom directory", err)
	}

	var encryptedData crypto_provider.EncryptedData
	err = dh.DataHandler.LoadEncryptedData(guard_path, &encryptedData)
	if err != nil {
		return types.OfflineActivationGuard{}, fmt.Errorf("failed to load encrypted data: %v", err)
	}

	decryptedData, err := dh.LicenseClient.CryptoProvider.Decrypt(encryptedData)
	if err != nil {
		return types.OfflineActivationGuard{}, fmt.Errorf("failed to decrypt data: %v", err)
	}

	var guardData types.OfflineActivationGuard
	err = json.Unmarshal([]byte(decryptedData.(string)), &guardData)
	if err != nil {
		return guardData, fmt.Errorf("failed to unmarshal decrypted data: %v", err)
	}

	return guardData, nil
}

func (dh *LicenseManager) LoadOfflineResponse(filePath string, enabledGuardFile bool, password string) (types.OfflineActivationData, error) {

	var data types.OfflineActivationData
	data.IsActivation = true

	dataStr, err := dh.ReadOfflineResponseFile(filePath)
	if err != nil {
		return types.OfflineActivationData{}, fmt.Errorf("failed to read offline response file at address %s: %w", filePath, err)
	}

	data.Data = dataStr
	data.UseGuard = enabledGuardFile

	if enabledGuardFile {

		guard_data, err := dh.LoadGuardFile(password)
		if err != nil {
			return types.OfflineActivationData{}, fmt.Errorf("failed to load guard file: %w", err)
		}

		data.OfflineActivationGuard = guard_data

	}
	return data, nil
}

func (dh *LicenseManager) LoadOfflineLicense(filePath string) (string, error) {
	return dh.ReadStringData(filePath)
}

func (dh *LicenseManager) RemoveOfflineActivationData(responseFilePath string) error {

	guard_path, err := dh.DataHandler.OfflineGuardPath()
	if err != nil {
		return fmt.Errorf("failed to find default directory: %v. Define custom directory", err)
	}
	err = dh.RemoveFile(guard_path)
	if err != nil {
		return fmt.Errorf("failed to remove guard file at adddress %s: %v", guard_path, err)
	}
	responseFilePath = dh.DefaultOfflineResponsePath(responseFilePath)
	err = dh.RemoveFile(responseFilePath)
	if err != nil {
		return fmt.Errorf("failed to remove offline license response file at adddress %s: %v", responseFilePath, err)
	}
	return nil
}

func (dh *LicenseManager) RemoveFile(file_path string) error {
	err := os.Remove(file_path)
	if err != nil {
		return fmt.Errorf("error removing file: %w", err)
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
		return fmt.Errorf("failed to open file %s: %w", filePath, err)
	}
	defer file.Close()

	// Write the data to the file
	_, err = file.WriteString(data)
	if err != nil {
		return fmt.Errorf("failed to write string to file: %w", err)
	}

	return nil
}

// ReadStringData reads the content of the specified file and returns it as a string.
func (dh *LicenseManager) ReadStringData(filePath string) (string, error) {
	// Read the entire file content
	data, err := ioutil.ReadFile(filePath)
	if err != nil {
		return "", fmt.Errorf("failed to read string from file %s: %w", filePath, err)
	}
	return string(data), nil
}

// GetDesktopFolder returns the path to the Desktop folder based on the OS.
func (dh *LicenseManager) GetDesktopFolder() (string, error) {
	switch runtime.GOOS {
	case "windows":
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("failed to get user home directory: %v", err)
		}
		return filepath.Join(home, "Desktop"), nil

	case "linux", "darwin": // Linux & macOS
		home, exists := os.LookupEnv("HOME")
		if !exists {
			return "", fmt.Errorf("HOME environment variable not found")
		}
		return filepath.Join(home, "Desktop"), nil

	default:
		return "", fmt.Errorf("unsupported operating system: %s", runtime.GOOS)
	}
}

func (dh *LicenseManager) DefaultOfflineResponsePath(path string) string {
	if path == "" {
		data_dir, err := dh.GetDesktopFolder()
		if err != nil {
			return ""
		}
		path = filepath.Join(data_dir, "ls_activation.lic")
	}
	return path
}
