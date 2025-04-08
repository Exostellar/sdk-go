package data_handler

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"gitlab.com/l3178/sdk-go/core/models/types/license_file"
	"gitlab.com/l3178/sdk-go/crypto_provider"
)

type Storage interface {
}

type FileStorage interface {
	Storage
	DataDirectory() (string, error)
	LicenseFileName(string) string

	// I would prefer not to put these inside this layer because doing so would require defining concrete input types.
	// The input types differ between database and file-based storage, and I’d rather avoid using generics or variadic arguments.
	SaveLicense(data interface{}) error
	LoadLicense(fileName string) (license_file.LicenseFile, error)
	// Delete()

	ClearLocalLicenseData(string) error

	OfflineGuardPath() (string, error)
	StoreEncryptedData(string, interface{}) error
	LoadEncryptedData(string, interface{}) error
}

// type DataLocation interface {
// 	DataDirectory() (string, error)
// 	LicenseFileName(string) string
// OfflineGuardPath() (string, error)
// GetDesktopFolder() (string, error)
// DefaultOfflineResponsePath(string) string
// }

type DefaultFileStorage struct {
	CryptoProvider crypto_provider.CryptoProvider
}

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

func (d DefaultFileStorage) LicenseFileName(productCode string) string {
	return productCode + ".json"
}

func (d DefaultFileStorage) OfflineGuardPath() (string, error) {
	data_dir, err := d.DataDirectory()
	if err != nil {
		return "", err
	}
	offline_guard_name := "OfflineActivation.guard"
	file_path := filepath.Join(data_dir, offline_guard_name)
	return file_path, nil
}

func (dh *DefaultFileStorage) SaveGuardFile(guard interface{}) error {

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

// // GetDesktopFolder returns the path to the Desktop folder based on the OS.
// func (d DefaultDataLocation) GetDesktopFolder() (string, error) {
// 	switch runtime.GOOS {
// 	case "windows":
// 		home, err := os.UserHomeDir()
// 		if err != nil {
// 			return "", fmt.Errorf("failed to get user home directory: %v", err)
// 		}
// 		return filepath.Join(home, "Desktop"), nil

// 	case "linux", "darwin": // Linux & macOS
// 		home, exists := os.LookupEnv("HOME")
// 		if !exists {
// 			return "", fmt.Errorf("HOME environment variable not found")
// 		}
// 		return filepath.Join(home, "Desktop"), nil

// 	default:
// 		return "", fmt.Errorf("unsupported operating system: %s", runtime.GOOS)
// 	}
// }

// func (d DefaultDataLocation) DefaultOfflineResponsePath(path string) string {
// 	if path == "" {
// 		data_dir, err := d.GetDesktopFolder()
// 		if err != nil {
// 			return ""
// 		}
// 		path = filepath.Join(data_dir, "ls_activation.lic")
// 	}
// 	return path
// }
