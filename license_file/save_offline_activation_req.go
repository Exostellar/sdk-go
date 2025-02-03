package license_file

import (
	"fmt"
	"path/filepath"
)

func (ds *DataStorage) SaveOfflineRequest(data, path string, isActivation bool) (string, error) {
	if path == "" {
		var fileName string
		if isActivation {
			fileName = "ls_activation.req"
		} else {
			fileName = "ls_deactivation.req"
		}
		ddl := DefaultDataLocation{}
		data_dir, err := ddl.DataDirectory()
		if err != nil {
			return path, fmt.Errorf("failed to save offline request: %w", err)
		}
		path = filepath.Join(data_dir, fileName)
	}

	err := StoreStringData(data, path)
	return path, err
}

func (ds *DataStorage) ReadOfflineRequestFile(path string) (string, error) {
	if path == "" {
		ddl := DefaultDataLocation{}
		data_dir, err := ddl.DataDirectory()
		if err != nil {
			return "", fmt.Errorf("failed to save offline request: %w", err)
		}
		path = filepath.Join(data_dir, "ls_activation.lic")
	}

	return ReadStringData(path)
}
