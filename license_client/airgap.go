package license_client

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"math/big"

	core_models "gitlab.com/l3178/sdk-go/core/models/response"
	"gitlab.com/l3178/sdk-go/license_client/airgap"
)

func (c *AirgapClient) AirgapInitialization(licenseKey, signingKey string) (string, error) {
	decoded, err := base64.StdEncoding.DecodeString(signingKey)
	if err != nil {
		return "", fmt.Errorf("invalid initialization code: %w", err)
	}

	privateKey := airgap.KeyFromBytes(decoded)
	signingString := fmt.Sprintf("%s%s", c.HardwareId, licenseKey)

	return airgap.GenerateSignature(privateKey, signingString)
}

func (c *AirgapClient) AirgapActivation(licensePolicy, confirmationCode, licenseKey, policyId string) (core_models.LicenseResponse, error) {
	lcsJson, err := base64.StdEncoding.DecodeString(licensePolicy)
	if err != nil {
		return core_models.LicenseResponse{}, fmt.Errorf("invalid license policy: %w", err)
	}

	if confirmationCode == "" {
		return core_models.LicenseResponse{}, fmt.Errorf("invalid confirmation code")
	}

	// c.verifyConfirmationCode(confirmationCode)
	c.verifyConfCode2(confirmationCode, licenseKey, policyId)

	var license core_models.LicenseResponse

	err = json.Unmarshal(lcsJson, &license)
	if err != nil {
		return core_models.LicenseResponse{}, fmt.Errorf("invalid license policy: %w", err)
	}

	if string(license.Id) != policyId {
		return core_models.LicenseResponse{}, fmt.Errorf("invalid policy ID: %w", err)
	}

	return license, nil
}

func (c *AirgapClient) verifyConfirmationCode(confirmationCode string) bool {
	key := c.publicKey()

	return ecdsa.VerifyASN1(key, []byte("LicenseSpring"), []byte(confirmationCode))
}

func (c *AirgapClient) publicKey() *ecdsa.PublicKey {
	fullKey := fmt.Sprintf("-----BEGIN PUBLIC KEY-----\n%s\n-----END PUBLIC KEY-----", c.PublicKey)

	decoded, _ := pem.Decode([]byte(fullKey))
	publicKey, _ := x509.ParsePKIXPublicKey(decoded.Bytes)
	return publicKey.(*ecdsa.PublicKey)
}

func (c *AirgapClient) verifyConfCode2(confirmationCodeBase64, licenseKey, policyID string) bool {

	hardwareID := c.HardwareId
	message := hardwareID + licenseKey + policyID
	publicKeyBase64 := c.PublicKey

	hash := sha256.Sum256([]byte(message))

	publicKeyBytes, err := base64.StdEncoding.DecodeString(publicKeyBase64)
	if err != nil {
		fmt.Println("Failed to decode public key:", err)
		return false
	}

	var ecdsaPubKey *ecdsa.PublicKey

	parsedKey, err := x509.ParsePKIXPublicKey(publicKeyBytes)
	if err == nil {
		ecdsaPubKey, _ = parsedKey.(*ecdsa.PublicKey)
	} else if len(publicKeyBytes) == 65 && publicKeyBytes[0] == 0x04 {
		x := new(big.Int).SetBytes(publicKeyBytes[1:33])
		y := new(big.Int).SetBytes(publicKeyBytes[33:])
		ecdsaPubKey = &ecdsa.PublicKey{Curve: elliptic.P256(), X: x, Y: y}
	} else if len(publicKeyBytes) == 64 {
		x := new(big.Int).SetBytes(publicKeyBytes[:32])
		y := new(big.Int).SetBytes(publicKeyBytes[32:])
		ecdsaPubKey = &ecdsa.PublicKey{Curve: elliptic.P256(), X: x, Y: y}
	} else {
		return false
	}

	sigBytes, err := base64.StdEncoding.DecodeString(confirmationCodeBase64)
	if err != nil {
		fmt.Println("Failed to decode signature:", err)
		return false
	}

	if len(sigBytes) != 64 {
		fmt.Println("Invalid signature length")
		return false
	}
	r := new(big.Int).SetBytes(sigBytes[:32])
	s := new(big.Int).SetBytes(sigBytes[32:])

	valid := ecdsa.Verify(ecdsaPubKey, hash[:], r, s)
	if !valid {
		fmt.Println("Signature verification failed")
	} else {
		fmt.Println("Signature verification succeeded")
	}
	return valid
}
