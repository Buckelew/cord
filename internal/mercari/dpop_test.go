package mercari

import (
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"
)

func TestGenerateDPoP(t *testing.T) {
	key, err := generateKey()
	if err != nil {
		t.Fatalf("generateKey: %v", err)
	}

	token, err := generateDPoP("https://api.mercari.jp/v2/entities:search", "POST", key, "test-uuid-123")
	if err != nil {
		t.Fatalf("generateDPoP: %v", err)
	}

	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		t.Fatalf("expected 3 JWT parts, got %d", len(parts))
	}

	// Decode header
	headerBytes, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		t.Fatalf("decoding header: %v", err)
	}
	var header map[string]any
	if err := json.Unmarshal(headerBytes, &header); err != nil {
		t.Fatalf("parsing header: %v", err)
	}

	if header["typ"] != "dpop+jwt" {
		t.Errorf("expected typ=dpop+jwt, got %v", header["typ"])
	}
	if header["alg"] != "ES256" {
		t.Errorf("expected alg=ES256, got %v", header["alg"])
	}
	jwk, ok := header["jwk"].(map[string]any)
	if !ok {
		t.Fatal("expected jwk in header")
	}
	if jwk["crv"] != "P-256" {
		t.Errorf("expected crv=P-256, got %v", jwk["crv"])
	}
	if jwk["kty"] != "EC" {
		t.Errorf("expected kty=EC, got %v", jwk["kty"])
	}

	// Decode payload
	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		t.Fatalf("decoding payload: %v", err)
	}
	var payload map[string]any
	if err := json.Unmarshal(payloadBytes, &payload); err != nil {
		t.Fatalf("parsing payload: %v", err)
	}

	if payload["htu"] != "https://api.mercari.jp/v2/entities:search" {
		t.Errorf("expected htu to be search URL, got %v", payload["htu"])
	}
	if payload["htm"] != "POST" {
		t.Errorf("expected htm=POST, got %v", payload["htm"])
	}
	if payload["uuid"] != "test-uuid-123" {
		t.Errorf("expected uuid=test-uuid-123, got %v", payload["uuid"])
	}
	if _, ok := payload["iat"]; !ok {
		t.Error("expected iat in payload")
	}
	if _, ok := payload["jti"]; !ok {
		t.Error("expected jti in payload")
	}
}
