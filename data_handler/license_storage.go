package data_handler

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"gitlab.com/l3178/sdk-go/crypto_provider"

	core_response "gitlab.com/l3178/sdk-go/core/models/response"
	"gitlab.com/l3178/sdk-go/core/models/types"
	"gitlab.com/l3178/sdk-go/core/models/types/license_file"
)

// SaveLicense stores the provided license data on disk.
// It determines the file path using DataDirectory and LicenseFileName,
// creates the directory if it doesn't exist using CreateDirectory,
// encrypts the data using CryptoProvider.Encrypt, and writes the result
// to disk using StoreEncryptedData.
//
// The input can be either a LicenseData object (new format) or a LicenseResponse (legacy format).
// Backward compatibility is maintained by handling both types.
func (dh DefaultFileStorage) SaveLicense(license interface{}) error {

	var lcs_file interface{}
	var productCode string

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

	data_dir, err := dh.DataDirectory()
	if err != nil {
		return fmt.Errorf("failed to find default directory: %v. Define custom directory", err)
	}
	err = dh.CreateDirectory(data_dir)

	if err != nil {
		return fmt.Errorf("failed to find or create default directory: %v. Define custom directory", err)
	}

	file_path := filepath.Join(data_dir, dh.LicenseFileName(productCode))

	crypto := dh.GetCryptoProvider()

	encryptedData, err := crypto.Encrypt(lcs_file)
	if err != nil {
		return fmt.Errorf("error encrypting JSON: %v", err)
	}

	err = dh.StoreEncryptedData(file_path, encryptedData)
	if err != nil {
		return fmt.Errorf("error storing encrypted data: %v", err)
	}

	fmt.Println("License successfully stored at", file_path)

	return nil
}

// LoadLicense retrieves a license file based on the given product code.
// It constructs the file path using DataDirectory and LicenseFileName,
// reads the encrypted data from disk using LoadEncryptedData,
// decrypts it using CryptoProvider.Decrypt, and unmarshals it into a LicenseFile.
func (dh DefaultFileStorage) LoadLicense(productCode string) (license_file.LicenseFile, error) {

	data_dir, err := dh.DataDirectory()
	if err != nil {
		return license_file.LicenseFile{}, fmt.Errorf("failed to find default directory: %v. Define custom directory", err)
	}
	file_path := filepath.Join(data_dir, dh.LicenseFileName(productCode))

	// Load encrypted data from file
	var encryptedData crypto_provider.EncryptedData
	err = dh.LoadEncryptedData(file_path, &encryptedData)
	if err != nil {
		return license_file.LicenseFile{}, fmt.Errorf("failed to load encrypted data: %v", err)
	}

	crypto := dh.GetCryptoProvider()

	// Decrypt the license data
	decryptedData, err := crypto.Decrypt(encryptedData)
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

// ClearLocalLicenseData deletes the locally stored license file for the given product code.
// It uses DataDirectory and LicenseFileName to determine the file path, then removes it from disk.
func (dh DefaultFileStorage) ClearLocalLicenseData(productCode string) error {

	data_dir, err := dh.DataDirectory()
	if err != nil {
		return fmt.Errorf("failed to find default directory: %v. Define custom directory", err)
	}
	file_path := filepath.Join(data_dir, dh.LicenseFileName(productCode))
	err = os.Remove(file_path)
	if err != nil {
		return fmt.Errorf("error removing file: %w", err)
	}
	return nil
}

// LoadLicenseOld supports backward compatibility for older versions of the SDK,
// which stored license data in the legacy LicenseFileOld format using a LicenseResponse.
//
// It reads the encrypted file, decrypts the data using CryptoProvider, and unmarshals
// the result into a LicenseFileOld struct.
func (dh DefaultFileStorage) LoadLicenseOld(productCode, password string) (license_file.LicenseFileOld, error) {

	data_dir, err := dh.DataDirectory()
	if err != nil {
		return license_file.LicenseFileOld{}, fmt.Errorf("failed to find default directory: %v. Define custom directory", err)
	}
	file_path := filepath.Join(data_dir, dh.LicenseFileName(productCode))

	// Load encrypted data from file
	var encryptedData crypto_provider.EncryptedData
	err = dh.LoadEncryptedData(file_path, &encryptedData)
	if err != nil {
		return license_file.LicenseFileOld{}, fmt.Errorf("failed to load encrypted data: %v", err)
	}

	crypto := dh.GetCryptoProvider()

	// Decrypt the license data
	decryptedData, err := crypto.Decrypt(encryptedData)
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

// CreateDirectory ensures that the given path exists.
// If the directory does not exist, it attempts to create it.
// If the directory already exists, the function returns nil.
func (dh DefaultFileStorage) CreateDirectory(location string) error {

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
