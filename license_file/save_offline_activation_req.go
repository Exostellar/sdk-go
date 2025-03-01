package license_file

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"gitlab.com/l3178/sdk-go/core/models/objects"
)

func (ds *DataStorage) SaveOfflineRequest(requestData objects.OfflineActivationData, path string, isActivation bool, password string) (string, error) {

	if path == "" {
		var fileName string
		if isActivation {
			fileName = "ls_activation.req"
		} else {
			fileName = "ls_deactivation.req"
		}
		dl := ds.DataLocation
		data_dir, err := dl.GetDesktopFolder()
		if err != nil {
			return path, fmt.Errorf("failed to save offline request: %w", err)
		}
		path = filepath.Join(data_dir, fileName)
	}

	data := requestData.Data
	err := StoreStringData(path, data)
	if err != nil {
		return path, fmt.Errorf("failed to store offline request string: %w", err)
	}

	if requestData.IsActivation {
		err = ds.SaveGuardFile(requestData.OfflineActivationGuard)
		if err != nil {
			return path, fmt.Errorf("failed to store the guard file: %w", err)
		}
	}
	return path, err
}

func (ds *DataStorage) ReadOfflineResponseFile(path string) (string, error) {
	path = ds.DefaultOfflineResponsePath(path)
	return ReadStringData(path)
}

func (ds *DataStorage) DefaultOfflineResponsePath(path string) string {
	if path == "" {
		dl := ds.DataLocation
		data_dir, err := dl.GetDesktopFolder()
		if err != nil {
			return ""
		}
		path = filepath.Join(data_dir, "ls_activation.lic")
	}
	return path
}

func (ds *DataStorage) SaveGuardFile(guard objects.OfflineActivationGuard) error {

	data_location := ds.DataLocation
	guard_path, err := data_location.OfflineGuardPath()
	if err != nil {
		return fmt.Errorf("failed to find default directory: %v. Define custom directory", err)
	}

	encryptedData, err := ds.CryptoProvider.Encrypt(guard)
	if err != nil {
		return fmt.Errorf("error encrypting JSON: %v", err)
	}

	err = StoreEncryptedData(guard_path, encryptedData)
	if err != nil {
		return fmt.Errorf("error storing encrypted data: %v", err)
	}

	fmt.Println("Guard file successfully stored at", guard_path)

	return nil
}

func (ds *DataStorage) LoadGuardFile(password string) (objects.OfflineActivationGuard, error) {

	data_location := ds.DataLocation
	guard_path, err := data_location.OfflineGuardPath()
	if err != nil {
		return objects.OfflineActivationGuard{}, fmt.Errorf("failed to find default directory: %v. Define custom directory", err)
	}

	var encryptedData EncryptedData
	err = LoadEncryptedData(guard_path, &encryptedData)
	if err != nil {
		return objects.OfflineActivationGuard{}, fmt.Errorf("failed to load encrypted data: %v", err)
	}

	decryptedData, err := ds.CryptoProvider.Decrypt(encryptedData)
	if err != nil {
		return objects.OfflineActivationGuard{}, fmt.Errorf("failed to decrypt data: %v", err)
	}

	var guardData objects.OfflineActivationGuard
	err = json.Unmarshal([]byte(decryptedData.(string)), &guardData)
	if err != nil {
		return guardData, fmt.Errorf("failed to unmarshal decrypted data: %v", err)
	}

	return guardData, nil
}

func (ds *DataStorage) LoadOfflineResponse(filePath string, enabledGuardFile bool, password string) (objects.OfflineActivationData, error) {

	var data objects.OfflineActivationData
	data.IsActivation = true

	dataStr, err := ds.ReadOfflineResponseFile(filePath)
	if err != nil {
		return objects.OfflineActivationData{}, fmt.Errorf("failed to read offline response file at address %s: %w", filePath, err)
	}

	data.Data = dataStr
	data.UseGuard = enabledGuardFile

	if enabledGuardFile {

		guard_data, err := ds.LoadGuardFile(password)
		if err != nil {
			return objects.OfflineActivationData{}, fmt.Errorf("failed to load guard file: %w", err)
		}

		data.OfflineActivationGuard = guard_data

	}
	return data, nil
}

func (ds *DataStorage) LoadOfflineLicense(filePath string) (string, error) {
	return ReadStringData(filePath)
}

func (ds *DataStorage) RemoveOfflineActivationData(responseFilePath string) error {
	data_location := ds.DataLocation
	guard_path, err := data_location.OfflineGuardPath()
	if err != nil {
		return fmt.Errorf("failed to find default directory: %v. Define custom directory", err)
	}
	err = ds.RemoveFile(guard_path)
	if err != nil {
		return fmt.Errorf("failed to remove guard file at adddress %s: %v", guard_path, err)
	}
	responseFilePath = ds.DefaultOfflineResponsePath(responseFilePath)
	err = ds.RemoveFile(responseFilePath)
	if err != nil {
		return fmt.Errorf("failed to remove offline license response file at adddress %s: %v", responseFilePath, err)
	}
	return nil
}

func (ds *DataStorage) RemoveFile(file_path string) error {
	err := os.Remove(file_path)
	if err != nil {
		return fmt.Errorf("error removing file: %w", err)
	}
	return nil
}
