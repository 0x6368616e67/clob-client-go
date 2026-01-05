package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"strconv"
	"time"
)

// HmacSigner creates HMAC signatures for API key authentication
type HmacSigner struct {
	creds *ApiKeyCreds
}

// NewHmacSigner creates a new HMAC signer
func NewHmacSigner(creds *ApiKeyCreds) *HmacSigner {
	return &HmacSigner{
		creds: creds,
	}
}

// SignRequest signs an HTTP request using HMAC-SHA256
func (s *HmacSigner) SignRequest(method, endpoint string, timestamp int64, body []byte) (string, error) {
	if s.creds == nil {
		return "", fmt.Errorf("credentials not set")
	}

	// Decode the secret from base64
	secret, err := base64.StdEncoding.DecodeString(s.creds.Secret)
	if err != nil {
		return "", fmt.Errorf("failed to decode secret: %w", err)
	}

	// Create the message to sign
	// Format: timestamp + method + endpoint + body
	message := strconv.FormatInt(timestamp, 10) + method + endpoint + string(body)

	// Create HMAC-SHA256 hash
	h := hmac.New(sha256.New, secret)
	h.Write([]byte(message))

	// Return base64 encoded signature
	return base64.StdEncoding.EncodeToString(h.Sum(nil)), nil
}

// GetHeaders returns the headers required for HMAC authenticated requests
func (s *HmacSigner) GetHeaders(method, endpoint string, body []byte) (map[string]string, error) {
	timestamp := time.Now().Unix()

	signature, err := s.SignRequest(method, endpoint, timestamp, body)
	if err != nil {
		return nil, err
	}

	return map[string]string{
		"POLY_ADDRESS":    "", // Will be set by client
		"POLY_SIGNATURE":  signature,
		"POLY_TIMESTAMP":  strconv.FormatInt(timestamp, 10),
		"POLY_API_KEY":    s.creds.Key,
		"POLY_PASSPHRASE": s.creds.Passphrase,
	}, nil
}

// VerifySignature verifies an HMAC signature
func VerifySignature(signature, secret, message string) (bool, error) {
	// Decode the secret from base64
	secretBytes, err := base64.StdEncoding.DecodeString(secret)
	if err != nil {
		return false, fmt.Errorf("failed to decode secret: %w", err)
	}

	// Create HMAC-SHA256 hash
	h := hmac.New(sha256.New, secretBytes)
	h.Write([]byte(message))
	expectedSignature := base64.StdEncoding.EncodeToString(h.Sum(nil))

	// Constant-time comparison to prevent timing attacks
	return hmac.Equal([]byte(signature), []byte(expectedSignature)), nil
}
