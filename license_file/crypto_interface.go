package license_file

// CryptoProvider interface for custom encryption implementations
type CryptoProvider interface {
	Encrypt(license_file interface{}, password string) (interface{}, error)
	Decrypt(data interface{}, password string) (interface{}, error)
}
