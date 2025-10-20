package data_handler

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime/debug"
	"time"

	"github.com/exostellar/sdk-go/v2/crypto_provider"
	"github.com/exostellar/sdk-go/v2/logger"

	core_errors "github.com/exostellar/sdk-go/v2/core/errors"
	"github.com/exostellar/sdk-go/v2/core/models/types"
	"github.com/exostellar/sdk-go/v2/core/models/types/license_file"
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

	if license_data, ok := license.(types.LicenseData); ok {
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

	data_dir, err := dh.DataDirectory(productCode)
	if err != nil {
		return err
	}
	err = dh.CreateDirectory(data_dir)

	if err != nil {
		return err
	}

	file_path := filepath.Join(data_dir, dh.LicenseFileName())

	crypto := dh.GetCryptoProvider()

	encryptedData, err := crypto.Encrypt(lcs_file)
	if err != nil {
		return err
	}

	err = dh.StoreEncryptedData(file_path, encryptedData)
	if err != nil {
		return err
	}

	logger.Info("save license", "License successfully stored at "+file_path)

	return nil
}

// LoadLicense retrieves a license file based on the given product code.
// It constructs the file path using DataDirectory and LicenseFileName,
// reads the encrypted data from disk using LoadEncryptedData,
// decrypts it using CryptoProvider.Decrypt, and unmarshals it into a LicenseFile.
func (dh DefaultFileStorage) LoadLicense(productCode string) (license_file.LicenseFile, error) {

	data_dir, err := dh.DataDirectory(productCode)
	if err != nil {
		return license_file.LicenseFile{}, err
	}
	file_path := filepath.Join(data_dir, dh.LicenseFileName())

	// Load encrypted data from file
	var encryptedData crypto_provider.EncryptedData
	err = dh.LoadEncryptedData(file_path, &encryptedData)
	if err != nil {
		return license_file.LicenseFile{}, err
	}

	crypto := dh.GetCryptoProvider()

	// Decrypt the license data
	decryptedData, err := crypto.Decrypt(encryptedData)
	if err != nil {
		return license_file.LicenseFile{}, err
	}

	// Unmarshal the decrypted data back into license_file.LicenseFile struct
	var licenseFile license_file.LicenseFile
	err = json.Unmarshal([]byte(decryptedData.(string)), &licenseFile)
	if err != nil {
		return licenseFile, core_errors.UnmarshalDataFailed(err, string(debug.Stack()))
	}

	return licenseFile, nil

}

// ClearLocalLicenseData deletes the locally stored license file for the given product code.
// It uses DataDirectory and LicenseFileName to determine the file path, then removes it from disk.
func (dh DefaultFileStorage) ClearLocalLicenseData(productCode string) error {

	data_dir, err := dh.DataDirectory(productCode)
	if err != nil {
		return err
	}
	file_path := filepath.Join(data_dir, dh.LicenseFileName())
	err = os.Remove(file_path)
	if err != nil {
		return core_errors.RemoveFileFailed(file_path, err, string(debug.Stack()))
	}
	return nil
}

// CreateDirectory ensures that the given path exists.
// If the directory does not exist, it attempts to create it.
// If the directory already exists, the function returns nil.
func (dh DefaultFileStorage) CreateDirectory(location string) error {

	if _, err := os.Stat(location); err == nil {
		return nil
	} else if !os.IsNotExist(err) {
		return core_errors.DirectoryCheckFailed(location, err, string(debug.Stack()))
	}

	err := os.MkdirAll(location, os.ModePerm)
	if err != nil {
		return core_errors.DirectoryCreationFailed(location, err, string(debug.Stack()))
	}

	return nil
}
