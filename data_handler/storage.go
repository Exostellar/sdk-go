package data_handler

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"

	core_errors "github.com/exostellar/sdk-go/v2/core/errors"
	"github.com/exostellar/sdk-go/v2/core/models/types"
	"github.com/exostellar/sdk-go/v2/core/models/types/license_file"
	"github.com/exostellar/sdk-go/v2/crypto_provider"
	"github.com/exostellar/sdk-go/v2/logger"
)

// Storage is a generic interface representing a persistent storage layer.
// FileStorage and other storage types should extend this interface.

// Storage is the overall data handler interface
type Storage interface {
	SetCryptoProvider(cryptoProvider crypto_provider.CryptoProvider)
	GetCryptoProvider() crypto_provider.CryptoProvider
}

// FileStorage defines a storage layer based on local files.
// This includes license files, guard files, and encrypted custom data.
type FileStorage interface {
	Storage

	// DataDirectory returns the root directory used to store encrypted files (e.g., license and guard files).
	DataDirectory(productCode string) (string, error)

	// LicenseFileName generates the license file name based on the product code.
	LicenseFileName() string

	// SaveLicense and LoadLicense are defined at this level (instead of the base Storage interface)
	// to avoid requiring generic or variadic input types. File-based and database-based storage
	// differ significantly in their data handling, and it's best to keep their contracts separate.
	SaveLicense(data interface{}) error
	LoadLicense(fileName string) (license_file.LicenseFile, error)

	// ClearLocalLicenseData deletes the locally stored license data for a specific product.
	ClearLocalLicenseData(productCode string) error

	// OfflineGuardPath returns the full path of the offline guard file used for offline and air-gapped flows.
	OfflineGuardPath(productCode string) (string, error)

	// StoreEncryptedData stores arbitrary data securely at the given path.
	StoreEncryptedData(path string, data interface{}) error

	// LoadEncryptedData loads and decrypts arbitrary data from the given path.
	LoadEncryptedData(path string, out interface{}) error

	LoadGuardFile(productCode, password string) (types.OfflineActivationGuard, error)
	SaveGuardFile(productCode string, guard interface{}) error
	RemoveFile(file_path string) error
}

type FileStorageOption func(FileStorage)

func WithCustomCryptoProvider(cp crypto_provider.CryptoProvider) FileStorageOption {
	return func(s FileStorage) {
		ss := s
		ss.SetCryptoProvider(cp)
	}
}

func (d *DefaultFileStorage) SetCryptoProvider(cp crypto_provider.CryptoProvider) {
	d.CryptoProvider = cp
}

func (d *DefaultFileStorage) GetCryptoProvider() crypto_provider.CryptoProvider {
	return d.CryptoProvider
}

func (dh DefaultFileStorage) RemoveFile(file_path string) error {
	err := os.Remove(file_path)
	if err != nil {
		return core_errors.RemoveFileFailed(file_path, err, string(debug.Stack()))
	}
	return nil
}

// DefaultFileStorage is the default implementation of FileStorage,
// which uses the OS-specific user directory to store encrypted license and guard files.
type DefaultFileStorage struct {
	CryptoProvider crypto_provider.CryptoProvider
}

// DataDirectory returns the OS-specific directory used to store license and guard files
// for a specific product.
// The path depends on the operating system:
// - Linux:    /home/<user>/.LicenseSpring/LicenseSpring/<ProductCode>
// - macOS:    /Users/<user>/Library/Application Support/LicenseSpring/<ProductCode>
// - Windows:  C:\Users\<user>\AppData\Local\LicenseSpring\<ProductCode>
//
// This function is used by other methods such as GuardFilePath, SaveLicense, LoadLicense, etc.
func (d DefaultFileStorage) DataDirectory(productCode string) (string, error) {
	switch runtime.GOOS {
	case "windows":
		systemDrive := os.Getenv("SystemDrive")
		if systemDrive == "" {
			return "", core_errors.DefaultDirectoryNotFound(string(debug.Stack()))
		}
		userName := os.Getenv("USERNAME")
		if userName == "" {
			return "", core_errors.DefaultDirectoryNotFound(string(debug.Stack()))
		}
		return filepath.Join(systemDrive, "Users", userName, "AppData", "Local", "LicenseSpring", productCode), nil

	case "linux":
		homeDir := os.Getenv("HOME")
		if homeDir == "" {
			return "", core_errors.DefaultDirectoryNotFound(string(debug.Stack()))
		}
		return filepath.Join(homeDir, ".LicenseSpring", "LicenseSpring", productCode), nil

	case "darwin":
		homeDir := os.Getenv("HOME")
		if homeDir == "" {
			return "", core_errors.DefaultDirectoryNotFound(string(debug.Stack()))
		}
		return filepath.Join(homeDir, "Library", "Application Support", "LicenseSpring", productCode), nil

	default:
		return "", core_errors.UnsupportedOS(runtime.GOOS, string(debug.Stack()))
	}
}

// LicenseFileName generates the full file name for the license, based on the given product code.
// The default format is "<productCode>.json", which is appended to the data directory path.
// This method is used when saving and loading license data.
func (d DefaultFileStorage) LicenseFileName() string {
	return "License.key"
}

// OfflineGuardPath constructs the full file path of the offline activation guard file.
// It combines the DataDirectory with a predefined file name. Used in SaveGuardFile, LoadGuardFile,
// and RemoveOfflineActivationData.
func (d DefaultFileStorage) OfflineGuardPath(productCode string) (string, error) {
	data_dir, err := d.DataDirectory(productCode)
	if err != nil {
		return "", err
	}
	offline_guard_name := "OfflineActivation.guard"
	file_path := filepath.Join(data_dir, offline_guard_name)
	return file_path, nil
}

// SaveGuardFile stores the provided guard data as an encrypted file.
// It resolves the guard path using OfflineGuardPath() and securely writes the file using StoreEncryptedData.
func (dh DefaultFileStorage) SaveGuardFile(productCode string, guard interface{}) error {

	guard_path, err := dh.OfflineGuardPath(productCode)
	if err != nil {
		return err
	}

	err = dh.StoreEncryptedData(guard_path, guard)
	if err != nil {
		return err
	}

	logger.Info("save guard file", "Guard file successfully stored at "+guard_path)

	return nil
}

func (dh DefaultFileStorage) LoadGuardFile(productCode, password string) (types.OfflineActivationGuard, error) {

	guard_path, err := dh.OfflineGuardPath(productCode)
	if err != nil {
		return types.OfflineActivationGuard{}, err
	}

	var encryptedData crypto_provider.EncryptedData
	err = dh.LoadEncryptedData(guard_path, &encryptedData)
	if err != nil {
		return types.OfflineActivationGuard{}, err
	}

	crypto := dh.GetCryptoProvider()

	decryptedData, err := crypto.Decrypt(encryptedData)
	if err != nil {
		return types.OfflineActivationGuard{}, err
	}

	var guardData types.OfflineActivationGuard
	err = json.Unmarshal([]byte(decryptedData.(string)), &guardData)
	if err != nil {
		return guardData, core_errors.UnmarshalDataFailed(err, string(debug.Stack()))
	}

	return guardData, nil
}
