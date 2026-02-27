package mercari

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"math/big"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func generateKey() (*ecdsa.PrivateKey, error) {
	return ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
}

func generateDPoP(url, method string, key *ecdsa.PrivateKey, clientUUID string) (string, error) {
	now := time.Now()
	jti, err := randomHex(16)
	if err != nil {
		return "", fmt.Errorf("generating jti: %w", err)
	}

	claims := jwt.MapClaims{
		"iat":  now.Unix(),
		"jti":  jti,
		"htu":  url,
		"htm":  method,
		"uuid": clientUUID,
	}

	token := jwt.NewWithClaims(&jwt.SigningMethodECDSA{
		Name:      "ES256",
		Hash:      4, // crypto.SHA256
		KeySize:   32,
		CurveBits: 256,
	}, claims)

	token.Header["typ"] = "dpop+jwt"
	token.Header["jwk"] = map[string]string{
		"crv": "P-256",
		"kty": "EC",
		"x":   padBase64(key.PublicKey.X),
		"y":   padBase64(key.PublicKey.Y),
	}

	return token.SignedString(key)
}

func padBase64(n *big.Int) string {
	b := n.Bytes()
	// P-256 coordinates must be 32 bytes
	if len(b) < 32 {
		padded := make([]byte, 32)
		copy(padded[32-len(b):], b)
		b = padded
	}
	return base64.RawURLEncoding.EncodeToString(b)
}

func randomHex(n int) (string, error) {
	b := make([]byte, n)
	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", b), nil
}
