package license_client

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math/big"
	"runtime/debug"

	core_errors "github.com/exostellar/sdk-go/v2/core/errors"
	core_models "github.com/exostellar/sdk-go/v2/core/models/response"
	"github.com/exostellar/sdk-go/v2/license_client/airgap"
	"github.com/exostellar/sdk-go/v2/logger"
)

func (c *LicenseClient) AirgapInitialization(signingKey, licenseKey string) (string, error) {
	decoded, err := base64.StdEncoding.DecodeString(signingKey)
	if err != nil {
		return "", core_errors.InValidAirGapInitCode(err, string(debug.Stack()))
	}

	privateKey := airgap.KeyFromBytes(decoded)
	signingString := fmt.Sprintf("%s%s", c.HardwareId, licenseKey)

	return airgap.GenerateSignature(privateKey, signingString)
}

func (c *LicenseClient) AirgapActivation(licensePolicy, confirmationCode, licenseKey, policyId string) (core_models.LicenseResponse, error) {
	lcsJson, err := base64.StdEncoding.DecodeString(licensePolicy)
	if err != nil {
		return core_models.LicenseResponse{}, core_errors.InvalidLicensePolicy(err, string(debug.Stack()))
	}

	if confirmationCode == "" {
		return core_models.LicenseResponse{}, core_errors.InvalidConfirmationCode(fmt.Errorf("empty confirmation code"), string(debug.Stack()))
	}

	// c.verifyConfirmationCode(confirmationCode)
	err = c.VerifyConfirmationCode(confirmationCode, licenseKey, policyId)
	if err != nil {
		return core_models.LicenseResponse{}, err
	}

	var license core_models.LicenseResponse

	err = json.Unmarshal(lcsJson, &license)
	if err != nil {
		return core_models.LicenseResponse{}, core_errors.InvalidLicensePolicy(err, string(debug.Stack()))
	}

	if string(license.Id) != policyId {
		return core_models.LicenseResponse{}, core_errors.InvalidLicensePolicyID(string(debug.Stack()))
	}

	return license, nil
}

func (c *LicenseClient) VerifyConfirmationCode(confirmationCodeBase64, licenseKey, policyID string) error {

	hardwareID := c.HardwareId
	message := hardwareID + licenseKey + policyID
	publicKeyBase64 := c.AirGapPublicKey

	hash := sha256.Sum256([]byte(message))

	publicKeyBytes, err := base64.StdEncoding.DecodeString(publicKeyBase64)
	if err != nil {
		return core_errors.InvalidConfirmationCode(err, string(debug.Stack()))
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
		return core_errors.InvalidConfirmationCode(err, string(debug.Stack()))
	}

	sigBytes, err := base64.StdEncoding.DecodeString(confirmationCodeBase64)
	if err != nil {
		return core_errors.InvalidConfirmationCode(err, string(debug.Stack()))

	}

	if len(sigBytes) != 64 {
		return core_errors.InvalidConfirmationCode(err, string(debug.Stack()))

	}
	r := new(big.Int).SetBytes(sigBytes[:32])
	s := new(big.Int).SetBytes(sigBytes[32:])

	valid := ecdsa.Verify(ecdsaPubKey, hash[:], r, s)
	if !valid {
		return core_errors.InvalidConfirmationCode(fmt.Errorf("Signature verification failed"), string(debug.Stack()))
	} else {
		logger.Info("", "AirGap Signature verification succeeded")
		return nil
	}
}
