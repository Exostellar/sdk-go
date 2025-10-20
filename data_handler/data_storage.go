package data_handler

import (
	"encoding/json"
	"io/ioutil"
	"os"
	"path/filepath"
	"runtime/debug"

	core_errors "github.com/exostellar/sdk-go/v2/core/errors"
)

// StoreEncryptedData serializes and writes the given data to a file in JSON format.
//
// This method is used for storing encrypted artifacts such as the guard file and the license file.
// The `data` argument is expected to be a structured object containing encrypted content,
// such as when using DefaultCryptoProvider:
//
//	type EncryptedData struct {
//		Salt       string // Base64-encoded salt
//		IV         string // Base64-encoded initialization vector
//		Ciphertext string // Base64-encoded ciphertext
//	}
//
// The resulting JSON is saved to the specified file path with 0600 permissions for security.
func (s DefaultFileStorage) StoreEncryptedData(filePath string, data interface{}) error {

	dir := filepath.Dir(filePath)
	err := os.MkdirAll(dir, 0700) // 0700 = user rwx only
	if err != nil {
		return core_errors.DirectoryCreationFailed(dir, err, string(debug.Stack()))
	}

	// Convert the data to JSON
	jsonData, err := json.Marshal(data)
	if err != nil {
		return core_errors.ConvertDataToJSONFailed(err, string(debug.Stack()))
	}

	// Write the JSON data to the specified file
	err = ioutil.WriteFile(filePath, jsonData, 0600) // 0600 permissions for security
	if err != nil {
		return core_errors.WriteFileFailed(filePath, err, string(debug.Stack()))
	}

	return nil
}

// LoadEncryptedData reads a JSON-encoded file and unmarshals its contents into the provided output interface.
//
// The `output` parameter must be a pointer to a struct matching the expected format.
// For example, when using DefaultCryptoProvider, the structure may be:
//
//	type EncryptedData struct {
//		Salt       string // Base64-encoded salt
//		IV         string // Base64-encoded initialization vector
//		Ciphertext string // Base64-encoded ciphertext
//	}
//
// This function is used to load encrypted license or guard file data from disk.
func (s DefaultFileStorage) LoadEncryptedData(filePath string, output interface{}) error {
	// Read the JSON data from the file
	jsonData, err := ioutil.ReadFile(filePath)
	if err != nil {
		return core_errors.ReadEncryptedFileFailed(err, string(debug.Stack()))
	}

	// Unmarshal the JSON data into the output interface
	err = json.Unmarshal(jsonData, output)
	if err != nil {
		return core_errors.JSONUnmarshalFailed(err, string(debug.Stack()))
	}

	return nil
}
