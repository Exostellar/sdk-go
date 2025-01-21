package license_file

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"gitlab.com/l3178/sdk-go/core/models/objects"
	core_response "gitlab.com/l3178/sdk-go/core/models/response"
)

type DataStorage struct {
	CryptoProvider CryptoProvider
	DataLocation   DataLocation
}

func (ds *DataStorage) SaveLicense(license interface{}, hardwareId, password string) error {

	var license_file interface{}
	var productCode string
	data_location := ds.DataLocation

	//I have kept both license data and license response, for backward compatibility
	if license_response, ok := license.(core_response.LicenseResponse); ok {
		license_file = objects.LicenseFileOld{
			LicenseResponse: license_response,
			LastUpdatedTime: time.Now().UTC(),
			LicenseEnabled:  true,
		}
		productCode = license_response.ProductDetails.ShortCode
	} else if license_data, ok := license.(objects.LicenseData); ok {
		license_data.UpdateLastUsageDate()
		license_file = objects.LicenseFile{
			LicenseData:     &license_data,
			LastUpdatedTime: time.Now().UTC(),
		}
		productCode = license_data.ProductCode
	} else if license_data, ok := license.(*objects.LicenseData); ok {
		license_data.UpdateLastUsageDate()
		license_file = objects.LicenseFile{
			LicenseData:     license_data,
			LastUpdatedTime: time.Now().UTC(),
		}
		productCode = license_data.ProductCode
	}

	data_dir, err := data_location.DataDirectory()
	CreateDirectory(data_dir)

	if err != nil {
		return fmt.Errorf("failed to find default directory: %v. Define custom directory", err)
	}

	file_path := filepath.Join(data_dir, data_location.LicenseFileName(productCode))

	encryptedData, err := ds.CryptoProvider.Encrypt(license_file, password)
	if err != nil {
		return fmt.Errorf("error encrypting JSON: %v", err)
	}

	err = StoreEncryptedData(file_path, encryptedData)
	if err != nil {
		return fmt.Errorf("error storing encrypted data: %v", err)
	}

	fmt.Println("License successfully stored at", file_path)

	return nil
}

func (ds *DataStorage) LoadLicense(productCode, password string) (objects.LicenseFile, error) {

	data_location := ds.DataLocation

	data_dir, err := data_location.DataDirectory()
	if err != nil {
		return objects.LicenseFile{}, fmt.Errorf("failed to find default directory: %v. Define custom directory", err)
	}
	file_path := filepath.Join(data_dir, data_location.LicenseFileName(productCode))

	// Load encrypted data from file
	var encryptedData EncryptedData
	err = LoadEncryptedData(file_path, &encryptedData)
	if err != nil {
		return objects.LicenseFile{}, fmt.Errorf("failed to load encrypted data: %v", err)
	}

	// Decrypt the license data
	decryptedData, err := ds.CryptoProvider.Decrypt(encryptedData, password)
	if err != nil {
		return objects.LicenseFile{}, fmt.Errorf("failed to decrypt data: %v", err)
	}

	// Unmarshal the decrypted data back into LicenseFile struct
	var licenseFile objects.LicenseFile
	err = json.Unmarshal([]byte(decryptedData.(string)), &licenseFile)
	if err != nil {
		return licenseFile, fmt.Errorf("failed to unmarshal decrypted data: %v", err)
	}

	return licenseFile, nil

}

func (ds *DataStorage) ClearLocalStorage(productCode string) error {
	data_location := ds.DataLocation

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

func (ds *DataStorage) LoadLicenseOld(productCode, password string) (objects.LicenseFileOld, error) {

	data_location := ds.DataLocation

	data_dir, err := data_location.DataDirectory()
	if err != nil {
		return objects.LicenseFileOld{}, fmt.Errorf("failed to find default directory: %v. Define custom directory", err)
	}
	file_path := filepath.Join(data_dir, data_location.LicenseFileName(productCode))

	// Load encrypted data from file
	var encryptedData EncryptedData
	err = LoadEncryptedData(file_path, &encryptedData)
	if err != nil {
		return objects.LicenseFileOld{}, fmt.Errorf("failed to load encrypted data: %v", err)
	}

	// Decrypt the license data
	decryptedData, err := ds.CryptoProvider.Decrypt(encryptedData, password)
	if err != nil {
		return objects.LicenseFileOld{}, fmt.Errorf("failed to decrypt data: %v", err)
	}

	// Unmarshal the decrypted data back into LicenseFile struct
	var licenseFile objects.LicenseFileOld
	err = json.Unmarshal([]byte(decryptedData.(string)), &licenseFile)
	if err != nil {
		return licenseFile, fmt.Errorf("failed to unmarshal decrypted data: %v", err)
	}

	return licenseFile, nil

}

func CreateDirectory(location string) error {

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
