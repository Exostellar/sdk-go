package auth

import (
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"fmt"

	"github.com/fatemebagherii/orderedmap"
)

const publicKey = `-----BEGIN PUBLIC KEY-----
MIICIjANBgkqhkiG9w0BAQEFAAOCAg8AMIICCgKCAgEAwEt7ZQWSzeBYNBwyi3KW
+XU/6I+ju90R5ZpTvSE4VWL8KSgVJ6bWKIhaKTL2hbUpIQQgS5ZKfa4SEEMdIm5k
xe0u2F64JFAVQunx/1O/UXsD7ADVt93Q/hxA9Npa16tKepZoyhi79sxpaxyy/WTd
sZKuTLApX7bWX6/XPhaPjNyiWeeK2Naka44B+F+PwN/ey3rZUra3pBltShwy2dmK
IxJVmprf5ttMYBB+ouqPin3VgDw5Jq1FZwpLBiOe+ogR+sHu7QYWwLq6AgC4e3Jq
gryEvqfJr/XkvOnAdcAIZm6tK6DdnLWCy6Onrk7t0VQK5nnGF1CKE+jcAByWopcI
VCwfYrs1UCSY1YibKXNJoyvEhgLyCC+KAgXKf8omcg1Q18XKu5XSrvrCzXLnRnaF
NpFDjcg5AJJab78hX7qGPC+e8PjuBYwh2vtx5mFj7/c+T59JM/vXwwvW9DsnDztD
WEDFhzGanU71NgwrZbRoNSyTW0UjbZsyJVSIX6233Ng0y5L9mDe8p8P+u1B0sXAA
ozEKL/yG4Qu5r4LIw4iv6JVPT1xbWlH4Vc4KaN3toaf4+G0EkFy6ncvBncWifLAR
SoWpQ5YsygDdQNVYdmMsoQ76UTuNxo3eZ0sQJjbQVBqlkcXrAdtUCpuojPRsl/Xs
9zVOJrzZPG0I98E5quNbRkMCAwEAAQ==
-----END PUBLIC KEY-----`

func VerifySignatureV2(signature, json string) error {
	return VerifySignatureV2WithPubKey(publicKey, signature, json)
}

func VerifySignatureV2WithPubKey(publicKey, signature, json string) error {
	key, err := parsePublicKey(publicKey)
	if err != nil {
		return err
	}

	h := sha256.New()
	h.Write([]byte(json))
	hash := h.Sum(nil)

	signatureDecoded, err := base64.StdEncoding.DecodeString(signature)
	if err != nil {
		return err
	}

	return rsa.VerifyPKCS1v15(key, crypto.SHA256, hash[:], signatureDecoded)

}

func VerifySignatureV2Offline(signature string, json []byte) error {
	return VerifySignatureV2OfflineWithPubKey(publicKey, signature, json)
}

func VerifySignatureV2OfflineWithPubKey(publicKey, signature string, json []byte) error {
	modifiedBody, err := RemoveBodySignature(json)
	if err != nil {
		return fmt.Errorf("failed to process response body: %v", err)
	}
	key, err := parsePublicKey(publicKey)
	if err != nil {
		return err
	}

	h := sha256.New()
	h.Write(modifiedBody)
	hash := h.Sum(nil)

	signatureDecoded, err := base64.StdEncoding.DecodeString(signature)
	if err != nil {
		return err
	}

	return rsa.VerifyPKCS1v15(key, crypto.SHA256, hash[:], signatureDecoded)

}

func RemoveBodySignature(body []byte) ([]byte, error) {

	o := orderedmap.New()

	if err := o.UnmarshalJSON(body); err != nil {
		return []byte{}, fmt.Errorf("failed to parse JSON: %v", err)
	}

	o.Delete("license_signature")
	o.Delete("license_signature_v2")

	// Re-serialize the JSON
	modifiedBody, err := o.MarshalJSON()
	if err != nil {
		return []byte{}, fmt.Errorf("failed to marshal JSON: %v", err)
	}

	return modifiedBody, nil
}

func parsePublicKey(key string) (*rsa.PublicKey, error) {
	decoded, _ := pem.Decode([]byte(key))
	publicKey, err := x509.ParsePKIXPublicKey(decoded.Bytes)
	if err != nil {
		return nil, fmt.Errorf("parsing the public key: %w", err)
	}

	return publicKey.(*rsa.PublicKey), nil
}

func VerifySignatureV2OfflineRefresh(signature string, json []byte) error {
	return VerifySignatureV2OfflineWithPubKeyRefresh(publicKey, signature, json)
}

func VerifySignatureV2OfflineWithPubKeyRefresh(publicKey, signature string, json []byte) error {
	modifiedBody, err := RemoveBodySignatureRefresh(json)
	if err != nil {
		return fmt.Errorf("failed to process response body: %v", err)
	}
	key, err := parsePublicKey(publicKey)
	if err != nil {
		return err
	}

	h := sha256.New()
	h.Write(modifiedBody)
	hash := h.Sum(nil)

	signatureDecoded, err := base64.StdEncoding.DecodeString(signature)
	if err != nil {
		return err
	}

	return rsa.VerifyPKCS1v15(key, crypto.SHA256, hash[:], signatureDecoded)

}

func RemoveBodySignatureRefresh(body []byte) ([]byte, error) {

	o := orderedmap.New()

	if err := o.UnmarshalJSON(body); err != nil {
		return []byte{}, fmt.Errorf("failed to parse JSON: %v", err)
	}

	// o.Delete("license_signature")
	o.Delete("license_signature_v2")

	// Re-serialize the JSON
	modifiedBody, err := o.MarshalJSON()
	if err != nil {
		return []byte{}, fmt.Errorf("failed to marshal JSON: %v", err)
	}

	return modifiedBody, nil
}
