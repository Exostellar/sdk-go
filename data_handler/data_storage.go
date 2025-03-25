package data_handler

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"os"
)

// StoreEncryptedData writes any data to a file in JSON format.
// Used for storing the guard file and the license file; the two files that need to be encrypted.
func StoreEncryptedData(filePath string, data interface{}) error {
	// Convert the data to JSON
	jsonData, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("failed to convert data to JSON: %v", err)
	}

	// Write the JSON data to the specified file
	err = ioutil.WriteFile(filePath, jsonData, 0600) // 0600 permissions for security
	if err != nil {
		return fmt.Errorf("failed to write encrypted data to file: %v", err)
	}

	return nil
}

// LoadEncryptedData reads data from a file and unmarshals it into the provided output interface.
func LoadEncryptedData(filePath string, output interface{}) error {
	// Read the JSON data from the file
	jsonData, err := ioutil.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("failed to read encrypted data from file: %v", err)
	}

	// Unmarshal the JSON data into the output interface
	err = json.Unmarshal(jsonData, output)
	if err != nil {
		return fmt.Errorf("failed to unmarshal JSON data: %v", err)
	}

	return nil
}

// StoreStringData writes the given string data to the specified file path.
// This can be used with offline activation requests where we store the request in a
// string format
func StoreStringData(filePath string, data string) error {
	// Open the file with write and create permissions, truncating if it exists
	file, err := os.OpenFile(filePath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return fmt.Errorf("failed to open file %s: %w", filePath, err)
	}
	defer file.Close()

	// Write the data to the file
	_, err = file.WriteString(data)
	if err != nil {
		return fmt.Errorf("failed to write string to file: %w", err)
	}

	return nil
}

// ReadStringData reads the content of the specified file and returns it as a string.
func ReadStringData(filePath string) (string, error) {
	// Read the entire file content
	data, err := ioutil.ReadFile(filePath)
	if err != nil {
		return "", fmt.Errorf("failed to read string from file %s: %w", filePath, err)
	}
	return string(data), nil
}
