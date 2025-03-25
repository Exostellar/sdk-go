package crypto_provider

// CryptoProvider interface for custom encryption implementations
type CryptoProvider interface {
	Encrypt(license_file interface{}) (interface{}, error)
	Decrypt(data interface{}) (interface{}, error)
	SetKey(password string)
	GetKey() (string, error)
}
