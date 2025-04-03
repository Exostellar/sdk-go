package data_handler

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"gitlab.com/l3178/sdk-go/crypto_provider"
	"gitlab.com/l3178/sdk-go/data_location"

	core_response "gitlab.com/l3178/sdk-go/core/models/response"
	"gitlab.com/l3178/sdk-go/core/models/types"
	"gitlab.com/l3178/sdk-go/core/models/types/license_file"
)

type DataHandler struct {
	CryptoProvider crypto_provider.CryptoProvider
	DataLocation   data_location.DataLocation
	Storage        StorageHandler
}

func (dh *DataHandler) Save(license interface{}) error {

	var lcs_file interface{}
	var productCode string
	data_location := dh.DataLocation

	//I have kept both license data and license response, for backward compatibility
	if license_response, ok := license.(core_response.LicenseResponse); ok {
		lcs_file = license_file.LicenseFileOld{
			LicenseResponse: license_response,
			LastUpdatedTime: time.Now().UTC(),
			LicenseEnabled:  true,
		}
		productCode = license_response.ProductDetails.ShortCode
	} else if license_data, ok := license.(types.LicenseData); ok {
		license_data.UpdateLastUsageDate()
		lcs_file = license_file.LicenseFile{
			LicenseData:     &license_data,
			LastUpdatedTime: time.Now().UTC(),
		}
		productCode = license_data.ProductCode
	} else if license_data, ok := license.(*types.LicenseData); ok {
		license_data.UpdateLastUsageDate()
		lcs_file = license_file.LicenseFile{
			LicenseData:     license_data,
			LastUpdatedTime: time.Now().UTC(),
		}
		productCode = license_data.ProductCode
	}

	data_dir, err := data_location.DataDirectory()
	if err != nil {
		return fmt.Errorf("failed to find default directory: %v. Define custom directory", err)
	}
	err = dh.CreateDirectory(data_dir)

	if err != nil {
		return fmt.Errorf("failed to find or create default directory: %v. Define custom directory", err)
	}

	file_path := filepath.Join(data_dir, data_location.LicenseFileName(productCode))

	encryptedData, err := dh.CryptoProvider.Encrypt(lcs_file)
	if err != nil {
		return fmt.Errorf("error encrypting JSON: %v", err)
	}

	err = dh.Storage.StoreEncryptedData(file_path, encryptedData)
	if err != nil {
		return fmt.Errorf("error storing encrypted data: %v", err)
	}

	fmt.Println("License successfully stored at", file_path)

	return nil
}

func (dh *DataHandler) Load(productCode string) (license_file.LicenseFile, error) {

	data_location := dh.DataLocation

	data_dir, err := data_location.DataDirectory()
	if err != nil {
		return license_file.LicenseFile{}, fmt.Errorf("failed to find default directory: %v. Define custom directory", err)
	}
	file_path := filepath.Join(data_dir, data_location.LicenseFileName(productCode))

	// Load encrypted data from file
	var encryptedData crypto_provider.EncryptedData
	err = dh.Storage.LoadEncryptedData(file_path, &encryptedData)
	if err != nil {
		return license_file.LicenseFile{}, fmt.Errorf("failed to load encrypted data: %v", err)
	}

	// Decrypt the license data
	decryptedData, err := dh.CryptoProvider.Decrypt(encryptedData)
	if err != nil {
		return license_file.LicenseFile{}, fmt.Errorf("failed to decrypt data: %v", err)
	}

	// Unmarshal the decrypted data back into license_file.LicenseFile struct
	var licenseFile license_file.LicenseFile
	err = json.Unmarshal([]byte(decryptedData.(string)), &licenseFile)
	if err != nil {
		return licenseFile, fmt.Errorf("failed to unmarshal decrypted data: %v", err)
	}

	return licenseFile, nil

}

func (dh *DataHandler) ClearLocalLicenseData(productCode string) error {
	data_location := dh.DataLocation

	data_dir, err := data_location.DataDirectory()
	if err != nil {
		return fmt.Errorf("failed to find default directory: %v. Define custom directory", err)
	}
	file_path := filepath.Join(data_dir, data_location.LicenseFileName(productCode))
	err = os.Remove(file_path)
	if err != nil {
		return fmt.Errorf("error removing file: %w", err)
	}
	return nil
}

func (dh *DataHandler) LoadLicenseOld(productCode, password string) (license_file.LicenseFileOld, error) {

	data_location := dh.DataLocation

	data_dir, err := data_location.DataDirectory()
	if err != nil {
		return license_file.LicenseFileOld{}, fmt.Errorf("failed to find default directory: %v. Define custom directory", err)
	}
	file_path := filepath.Join(data_dir, data_location.LicenseFileName(productCode))

	// Load encrypted data from file
	var encryptedData crypto_provider.EncryptedData
	err = dh.Storage.LoadEncryptedData(file_path, &encryptedData)
	if err != nil {
		return license_file.LicenseFileOld{}, fmt.Errorf("failed to load encrypted data: %v", err)
	}

	// Decrypt the license data
	decryptedData, err := dh.CryptoProvider.Decrypt(encryptedData)
	if err != nil {
		return license_file.LicenseFileOld{}, fmt.Errorf("failed to decrypt data: %v", err)
	}

	// Unmarshal the decrypted data back into license_file.LicenseFile struct
	var licenseFile license_file.LicenseFileOld
	err = json.Unmarshal([]byte(decryptedData.(string)), &licenseFile)
	if err != nil {
		return licenseFile, fmt.Errorf("failed to unmarshal decrypted data: %v", err)
	}

	return licenseFile, nil

}

func (dh *DataHandler) CreateDirectory(location string) error {

	if _, err := os.Stat(location); err == nil {
		return nil
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("error checking directory: %w", err)
	}

	err := os.MkdirAll(location, os.ModePerm)
	if err != nil {
		return fmt.Errorf("failed to create directory %s: %w", location, err)
	}

	return nil
}
