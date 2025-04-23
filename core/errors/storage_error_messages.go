package errors

import (
	"fmt"
	"net/http"
)

func DirectoryCreationFailed(path string, inner error, stack ...string) *Error {
	e := &Error{
		Status:  http.StatusInternalServerError,
		Code:    "directory_creation_failed",
		Message: fmt.Sprintf("failed to create directory %s", path),
		Inner:   inner,
		Details: map[string]interface{}{"path": path},
	}
	if len(stack) > 0 {
		e.StackTrace = stack[0]
	}
	return e
}

func DirectoryCheckFailed(path string, inner error, stack ...string) *Error {
	e := &Error{
		Status:  http.StatusInternalServerError,
		Code:    "directory_check_failed",
		Message: fmt.Sprintf("error checking directory: %s", path),
		Inner:   inner,
		Details: map[string]interface{}{"path": path},
	}
	if len(stack) > 0 {
		e.StackTrace = stack[0]
	}
	return e
}

func DefaultDirectoryNotFound(stack ...string) *Error {
	e := &Error{
		Status:  http.StatusInternalServerError,
		Code:    "default_directory_not_found",
		Message: "failed to find default directory. Define custom directory",
	}
	if len(stack) > 0 {
		e.StackTrace = stack[0]
	}
	return e
}

func EncryptFailed(inner error, stack ...string) *Error {
	e := &Error{
		Status:  http.StatusInternalServerError,
		Code:    "encryption_failed",
		Message: "error encrypting JSON",
		Inner:   inner,
	}
	if len(stack) > 0 {
		e.StackTrace = stack[0]
	}
	return e
}

func StoreEncryptedDataFailed(inner error, stack ...string) *Error {
	e := &Error{
		Status:  http.StatusInternalServerError,
		Code:    "store_encrypted_data_failed",
		Message: "error storing encrypted data",
		Inner:   inner,
	}
	if len(stack) > 0 {
		e.StackTrace = stack[0]
	}
	return e
}

func LoadEncryptedDataFailed(inner error, stack ...string) *Error {
	e := &Error{
		Status:  http.StatusInternalServerError,
		Code:    "load_encrypted_data_failed",
		Message: "failed to load encrypted data",
		Inner:   inner,
	}
	if len(stack) > 0 {
		e.StackTrace = stack[0]
	}
	return e
}

func DecryptDataFailed(inner error, stack ...string) *Error {
	e := &Error{
		Status:  http.StatusInternalServerError,
		Code:    "decrypt_data_failed",
		Message: "failed to decrypt data",
		Inner:   inner,
	}
	if len(stack) > 0 {
		e.StackTrace = stack[0]
	}
	return e
}

func UnmarshalDataFailed(inner error, stack ...string) *Error {
	e := &Error{
		Status:  http.StatusInternalServerError,
		Code:    "unmarshal_data_failed",
		Message: "failed to unmarshal data",
		Inner:   inner,
	}
	if len(stack) > 0 {
		e.StackTrace = stack[0]
	}
	return e
}

func ReadEncryptedFileFailed(inner error, stack ...string) *Error {
	e := &Error{
		Status:  http.StatusInternalServerError,
		Code:    "read_encrypted_file_failed",
		Message: "failed to read encrypted data from file",
		Inner:   inner,
	}
	if len(stack) > 0 {
		e.StackTrace = stack[0]
	}
	return e
}

func ConvertDataToJSONFailed(inner error, stack ...string) *Error {
	e := &Error{
		Status:  http.StatusInternalServerError,
		Code:    "convert_to_json_failed",
		Message: "failed to convert data to JSON",
		Inner:   inner,
	}
	if len(stack) > 0 {
		e.StackTrace = stack[0]
	}
	return e
}

func WriteFileFailed(path string, inner error, stack ...string) *Error {
	e := &Error{
		Status:  http.StatusInternalServerError,
		Code:    "write_file_failed",
		Message: fmt.Sprintf("failed to write to file %s", path),
		Inner:   inner,
		Details: map[string]interface{}{"path": path},
	}
	if len(stack) > 0 {
		e.StackTrace = stack[0]
	}
	return e
}

// crypto provider
func MissingCryptoKey(stack ...string) *Error {
	e := &Error{
		Status:  http.StatusInternalServerError,
		Code:    "missing_encryption_key",
		Message: "no ecryption key is set in crypto provider",
	}
	if len(stack) > 0 {
		e.StackTrace = stack[0]
	}
	return e
}

func EncryptionAlgoFailed(err error, stack ...string) *Error {
	e := &Error{
		Status:  http.StatusInternalServerError,
		Code:    "encryption_failed",
		Message: "failed to encrypt data",
		Inner:   err,
	}
	if len(stack) > 0 {
		e.StackTrace = stack[0]
	}
	return e
}

func DecryptionAlgoFailed(err error, stack ...string) *Error {
	e := &Error{
		Status:  http.StatusInternalServerError,
		Code:    "decryption_failed",
		Message: "failed to decrypt data",
		Inner:   err,
	}
	if len(stack) > 0 {
		e.StackTrace = stack[0]
	}
	return e
}

func DecocdeCipherFailed(err error, stack ...string) *Error {
	e := &Error{
		Status:  http.StatusInternalServerError,
		Code:    "ciphertext_decode_failed",
		Message: "failed to decode ciphertext",
		Inner:   err,
	}
	if len(stack) > 0 {
		e.StackTrace = stack[0]
	}
	return e
}

func LoadFileFailed(inner error, stack ...string) *Error {
	e := &Error{
		Status:  http.StatusInternalServerError,
		Code:    "load_file_failed",
		Message: "failed to load policy file",
		Inner:   inner,
	}
	if len(stack) > 0 {
		e.StackTrace = stack[0]
	}
	return e
}

func DirectoryReadFailed(path string, inner error, stack ...string) *Error {
	e := &Error{
		Status:  http.StatusInternalServerError,
		Code:    "directory_read_failed",
		Message: fmt.Sprintf("error reading directory: %s", path),
		Inner:   inner,
		Details: map[string]interface{}{"path": path},
	}
	if len(stack) > 0 {
		e.StackTrace = stack[0]
	}
	return e
}

// device vars
func NoVarsFound(stack ...string) *Error {
	e := &Error{
		Status:  http.StatusBadRequest,
		Code:    "no_device_variables",
		Message: "no device variables found",
	}
	if len(stack) > 0 {
		e.StackTrace = stack[0]
	}
	return e
}

func EmptyVarName(stack ...string) *Error {
	e := &Error{
		Status:  http.StatusBadRequest,
		Code:    "empty_device_variable",
		Message: "no device variable name found",
	}
	if len(stack) > 0 {
		e.StackTrace = stack[0]
	}
	return e
}

func VarNotFound(name string, stack ...string) *Error {
	e := &Error{
		Status:  http.StatusBadRequest,
		Code:    "device_variable_not_found",
		Message: fmt.Sprintf("device variable with provided name %s was not found", name),
	}
	if len(stack) > 0 {
		e.StackTrace = stack[0]
	}
	return e
}
