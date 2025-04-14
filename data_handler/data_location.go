package data_handler

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"gitlab.com/l3178/sdk-go/core/models/types"
	"gitlab.com/l3178/sdk-go/core/models/types/license_file"
	"gitlab.com/l3178/sdk-go/crypto_provider"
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
	DataDirectory() (string, error)

	// LicenseFileName generates the license file name based on the product code.
	LicenseFileName(string) string

	// SaveLicense and LoadLicense are defined at this level (instead of the base Storage interface)
	// to avoid requiring generic or variadic input types. File-based and database-based storage
	// differ significantly in their data handling, and it's best to keep their contracts separate.
	SaveLicense(data interface{}) error
	LoadLicense(fileName string) (license_file.LicenseFile, error)

	// ClearLocalLicenseData deletes the locally stored license data for a specific product.
	ClearLocalLicenseData(productCode string) error

	// OfflineGuardPath returns the full path of the offline guard file used for offline and air-gapped flows.
	OfflineGuardPath() (string, error)

	// StoreEncryptedData stores arbitrary data securely at the given path.
	StoreEncryptedData(path string, data interface{}) error

	// LoadEncryptedData loads and decrypts arbitrary data from the given path.
	LoadEncryptedData(path string, out interface{}) error

	LoadGuardFile(password string) (types.OfflineActivationGuard, error)
	SaveGuardFile(guard interface{}) error
	RemoveFile(file_path string) error
}

type FileStorageOption func(FileStorage)

func WithCustomCryptoProvider(cp crypto_provider.CryptoProvider) FileStorageOption {
	return func(s FileStorage) {
		ss := s
		ss.SetCryptoProvider(cp)
	}
}

func (d DefaultFileStorage) SetCryptoProvider(cp crypto_provider.CryptoProvider) {
	d.CryptoProvider = cp
}

func (d DefaultFileStorage) GetCryptoProvider() crypto_provider.CryptoProvider {
	return d.CryptoProvider
}

func (dh DefaultFileStorage) RemoveFile(file_path string) error {
	err := os.Remove(file_path)
	if err != nil {
		return fmt.Errorf("error removing file: %w", err)
	}
	return nil
}

// DefaultFileStorage is the default implementation of FileStorage,
// which uses the OS-specific user directory to store encrypted license and guard files.
type DefaultFileStorage struct {
	CryptoProvider crypto_provider.CryptoProvider
}

// DataDirectory returns the OS-specific directory used to store license and guard files.
// For example:
// - Linux:    /home/<user>/.LicenseSpring/LicenseSpring
// - macOS:    /Users/<user>/Library/Application Support/LicenseSpring
// - Windows:  C:\Users\<user>\AppData\Local\LicenseSpring
// This function is used by other methods such as GuardFilePath, SaveLicense, LoadLicense, etc.
func (d DefaultFileStorage) DataDirectory() (string, error) {
	switch runtime.GOOS {
	case "windows":
		systemDrive := os.Getenv("SystemDrive")
		if systemDrive == "" {
			return "", fmt.Errorf("could not determine system drive on Windows")
		}
		userName := os.Getenv("USERNAME")
		if userName == "" {
			return "", fmt.Errorf("could not determine user name on Windows")
		}
		return filepath.Join(systemDrive, "Users", userName, "AppData", "Local", "LicenseSpring"), nil

	case "linux":
		homeDir := os.Getenv("HOME")
		if homeDir == "" {
			return "", fmt.Errorf("could not determine home directory on Linux")
		}
		return filepath.Join(homeDir, ".LicenseSpring", "LicenseSpring"), nil

	case "darwin":
		homeDir := os.Getenv("HOME")
		if homeDir == "" {
			return "", fmt.Errorf("could not determine home directory on macOS")
		}
		return filepath.Join(homeDir, "Library", "Application Support", "LicenseSpring"), nil

	default:
		return "", fmt.Errorf("unsupported operating system: %s", runtime.GOOS)
	}
}

// LicenseFileName generates the full file name for the license, based on the given product code.
// The default format is "<productCode>.json", which is appended to the data directory path.
// This method is used when saving and loading license data.
func (d DefaultFileStorage) LicenseFileName(productCode string) string {
	return productCode + ".json"
}

// OfflineGuardPath constructs the full file path of the offline activation guard file.
// It combines the DataDirectory with a predefined file name. Used in SaveGuardFile, LoadGuardFile,
// and RemoveOfflineActivationData.
func (d DefaultFileStorage) OfflineGuardPath() (string, error) {
	data_dir, err := d.DataDirectory()
	if err != nil {
		return "", err
	}
	offline_guard_name := "OfflineActivation.guard"
	file_path := filepath.Join(data_dir, offline_guard_name)
	return file_path, nil
}

// SaveGuardFile stores the provided guard data as an encrypted file.
// It resolves the guard path using OfflineGuardPath() and securely writes the file using StoreEncryptedData.
func (dh DefaultFileStorage) SaveGuardFile(guard interface{}) error {

	guard_path, err := dh.OfflineGuardPath()
	if err != nil {
		return fmt.Errorf("failed to find default directory: %v. Define custom directory", err)
	}

	err = dh.StoreEncryptedData(guard_path, guard)
	if err != nil {
		return fmt.Errorf("error storing encrypted data: %v", err)
	}

	fmt.Println("Guard file successfully stored at", guard_path)

	return nil
}

func (dh DefaultFileStorage) LoadGuardFile(password string) (types.OfflineActivationGuard, error) {

	guard_path, err := dh.OfflineGuardPath()
	if err != nil {
		return types.OfflineActivationGuard{}, fmt.Errorf("failed to find default directory: %v. Define custom directory", err)
	}

	var encryptedData crypto_provider.EncryptedData
	err = dh.LoadEncryptedData(guard_path, &encryptedData)
	if err != nil {
		return types.OfflineActivationGuard{}, fmt.Errorf("failed to load encrypted data: %v", err)
	}

	crypto := dh.GetCryptoProvider()

	decryptedData, err := crypto.Decrypt(encryptedData)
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
