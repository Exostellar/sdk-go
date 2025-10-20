package crypto_provider

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"runtime/debug"

	core_errors "github.com/exostellar/sdk-go/v2/core/errors"
	"golang.org/x/crypto/pbkdf2"
)

// Constants for PBKDF2
const (
	iterationCount = 100000        // Number of PBKDF2 iterations
	keyLength      = 32            // AES-256 requires a 32-byte key
	saltSize       = 16            // Salt size in bytes
	ivSize         = aes.BlockSize // IV size in bytes (AES block size is 16 bytes)
)

type EncryptedData struct {
	Salt       string // Base64-encoded salt
	IV         string // Base64-encoded initialization vector
	Ciphertext string // Base64-encoded ciphertext
}

type DefaultCryptoProvider struct {
	Key string
}

// Encrypt method for AES-256-CBC encryption
func (d DefaultCryptoProvider) Encrypt(data interface{}) (interface{}, error) {

	password, err := d.GetKey()
	if err != nil {
		return nil, err
	}
	if password == "" {
		return nil, core_errors.MissingCryptoKey(string(debug.Stack()))
	}

	// generate the string plaintext
	data_json, err := json.Marshal(data)
	if err != nil {
		return nil, core_errors.JSONUnmarshalFailed(err, string(debug.Stack()))
	}
	plaintext := string(data_json)

	// Step 1: Generate a random salt
	salt := make([]byte, saltSize)
	if _, err := io.ReadFull(rand.Reader, salt); err != nil {
		return nil, core_errors.EncryptionAlgoFailed(err, string(debug.Stack()))
	}

	// Step 2: Derive the encryption key using PBKDF2-HMAC-SHA256
	key := pbkdf2.Key([]byte(password), salt, iterationCount, keyLength, sha256.New)

	// Step 3: Generate a random IV
	iv := make([]byte, ivSize)
	if _, err := io.ReadFull(rand.Reader, iv); err != nil {
		return nil, core_errors.EncryptionAlgoFailed(err, string(debug.Stack()))
	}

	// Step 4: Encrypt the plaintext using AES-256-CBC
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, core_errors.EncryptionAlgoFailed(err, string(debug.Stack()))
	}

	paddedData := pad([]byte(plaintext), aes.BlockSize)
	ciphertext := make([]byte, len(paddedData))
	mode := cipher.NewCBCEncrypter(block, iv)
	mode.CryptBlocks(ciphertext, paddedData)

	// Step 5: Encode salt, IV, and ciphertext in base64 and return as EncryptedData struct
	return EncryptedData{
		Salt:       base64.StdEncoding.EncodeToString(salt),
		IV:         base64.StdEncoding.EncodeToString(iv),
		Ciphertext: base64.StdEncoding.EncodeToString(ciphertext),
	}, nil
}

// Decrypt method for AES-256-CBC decryption
func (d DefaultCryptoProvider) Decrypt(data interface{}) (interface{}, error) {

	password, err := d.GetKey()
	if err != nil {
		return nil, err
	}
	if password == "" {
		return nil, core_errors.MissingCryptoKey(string(debug.Stack()))
	}

	// Type assertion to ensure data is of type EncryptedData
	encryptedData, ok := data.(EncryptedData)
	if !ok {
		err := fmt.Errorf("invalid data type for decryption")
		return nil, core_errors.DecryptionAlgoFailed(err, string(debug.Stack()))
	}

	// Step 1: Decode the base64-encoded salt, IV, and ciphertext
	salt, err := base64.StdEncoding.DecodeString(encryptedData.Salt)
	if err != nil {
		return nil, core_errors.DecryptionAlgoFailed(err, string(debug.Stack()))
	}

	iv, err := base64.StdEncoding.DecodeString(encryptedData.IV)
	if err != nil {
		return nil, core_errors.DecryptionAlgoFailed(err, string(debug.Stack()))
	}

	ciphertext, err := base64.StdEncoding.DecodeString(encryptedData.Ciphertext)
	if err != nil {
		return nil, core_errors.DecocdeCipherFailed(err, string(debug.Stack()))
	}

	// Step 2: Derive the decryption key using PBKDF2-HMAC-SHA256
	key := pbkdf2.Key([]byte(password), salt, iterationCount, keyLength, sha256.New)

	// Step 3: Decrypt the ciphertext using AES-256-CBC
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, core_errors.DecryptionAlgoFailed(err, string(debug.Stack()))
	}

	if len(ciphertext)%aes.BlockSize != 0 {
		err = fmt.Errorf("ciphertext is not a multiple of the block size")
		return nil, core_errors.DecryptionAlgoFailed(err, string(debug.Stack()))
	}

	mode := cipher.NewCBCDecrypter(block, iv)
	plaintext := make([]byte, len(ciphertext))
	mode.CryptBlocks(plaintext, ciphertext)

	// Step 4: Unpad the decrypted data
	plaintext, err = unpad(plaintext, aes.BlockSize)
	if err != nil {
		return nil, err
	}

	return string(plaintext), nil
}

// Pads the data to be a multiple of the block size using PKCS#7 padding
func pad(data []byte, blockSize int) []byte {
	padding := blockSize - len(data)%blockSize
	padtext := bytes.Repeat([]byte{byte(padding)}, padding)
	return append(data, padtext...)
}

// Unpads the data using PKCS#7 padding
func unpad(data []byte, blockSize int) ([]byte, error) {
	length := len(data)
	if length == 0 || length%blockSize != 0 {
		err := fmt.Errorf("data is not properly padded")
		return nil, core_errors.DecryptionAlgoFailed(err, string(debug.Stack()))
	}
	padding := int(data[length-1])
	if padding > blockSize || padding == 0 {
		err := fmt.Errorf("invalid padding")
		return nil, core_errors.DecryptionAlgoFailed(err, string(debug.Stack()))
	}
	for _, v := range data[length-padding:] {
		if int(v) != padding {
			err := fmt.Errorf("invalid padding")
			return nil, core_errors.DecryptionAlgoFailed(err, string(debug.Stack()))

		}
	}
	return data[:length-padding], nil
}

func (d *DefaultCryptoProvider) SetKey(password string) {
	d.Key = password
}

func (d DefaultCryptoProvider) GetKey() (string, error) {
	if d.Key == "" {
		return "", core_errors.MissingCryptoKey(string(debug.Stack()))
	} else {
		return d.Key, nil
	}
}
