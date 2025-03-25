package data_handler

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"gitlab.com/l3178/sdk-go/core/models/types"
	"gitlab.com/l3178/sdk-go/crypto_provider"
)

func (dh *DataHandler) SaveOfflineRequest(requestData types.OfflineActivationData, path string, isActivation bool, password string) (string, error) {

	if path == "" {
		var fileName string
		if isActivation {
			fileName = "ls_activation.req"
		} else {
			fileName = "ls_deactivation.req"
		}
		dl := dh.DataLocation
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
		err = dh.SaveGuardFile(requestData.OfflineActivationGuard)
		if err != nil {
			return path, fmt.Errorf("failed to store the guard file: %w", err)
		}
	}
	return path, err
}

func (dh *DataHandler) ReadOfflineResponseFile(path string) (string, error) {
	path = dh.DefaultOfflineResponsePath(path)
	return ReadStringData(path)
}

func (dh *DataHandler) DefaultOfflineResponsePath(path string) string {
	if path == "" {
		dl := dh.DataLocation
		data_dir, err := dl.GetDesktopFolder()
		if err != nil {
			return ""
		}
		path = filepath.Join(data_dir, "ls_activation.lic")
	}
	return path
}

func (dh *DataHandler) SaveGuardFile(guard types.OfflineActivationGuard) error {

	data_location := dh.DataLocation
	guard_path, err := data_location.OfflineGuardPath()
	if err != nil {
		return fmt.Errorf("failed to find default directory: %v. Define custom directory", err)
	}

	encryptedData, err := dh.CryptoProvider.Encrypt(guard)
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

func (dh *DataHandler) LoadGuardFile(password string) (types.OfflineActivationGuard, error) {

	data_location := dh.DataLocation
	guard_path, err := data_location.OfflineGuardPath()
	if err != nil {
		return types.OfflineActivationGuard{}, fmt.Errorf("failed to find default directory: %v. Define custom directory", err)
	}

	var encryptedData crypto_provider.EncryptedData
	err = LoadEncryptedData(guard_path, &encryptedData)
	if err != nil {
		return types.OfflineActivationGuard{}, fmt.Errorf("failed to load encrypted data: %v", err)
	}

	decryptedData, err := dh.CryptoProvider.Decrypt(encryptedData)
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

func (dh *DataHandler) LoadOfflineResponse(filePath string, enabledGuardFile bool, password string) (types.OfflineActivationData, error) {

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

func (dh *DataHandler) LoadOfflineLicense(filePath string) (string, error) {
	return ReadStringData(filePath)
}

func (dh *DataHandler) RemoveOfflineActivationData(responseFilePath string) error {
	data_location := dh.DataLocation
	guard_path, err := data_location.OfflineGuardPath()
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

func (dh *DataHandler) RemoveFile(file_path string) error {
	err := os.Remove(file_path)
	if err != nil {
		return fmt.Errorf("error removing file: %w", err)
	}
	return nil
}
