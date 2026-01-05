package auth

import (
	"testing"
)

func TestHmacSigner(t *testing.T) {
	creds := &ApiKeyCreds{
		Key:       "test-api-key",
		Secret:    "dGVzdC1zZWNyZXQ=", // base64 encoded "test-secret"
		Passphrase: "test-passphrase",
	}

	signer := NewHmacSigner(creds)

	t.Run("SignRequest", func(t *testing.T) {
		signature, err := signer.SignRequest("POST", "/order", 1234567890, []byte(`{"test":"data"}`))
		if err != nil {
			t.Fatalf("Failed to sign request: %v", err)
		}

		if signature == "" {
			t.Fatal("Signature is empty")
		}
	})

	t.Run("GetHeaders", func(t *testing.T) {
		headers, err := signer.GetHeaders("POST", "/order", []byte(`{"test":"data"}`))
		if err != nil {
			t.Fatalf("Failed to get headers: %v", err)
		}

		if headers["POLY_API_KEY"] != creds.Key {
			t.Errorf("Expected API key %s, got %s", creds.Key, headers["POLY_API_KEY"])
		}

		if headers["POLY_PASSPHRASE"] != creds.Passphrase {
			t.Errorf("Expected passphrase %s, got %s", creds.Passphrase, headers["POLY_PASSPHRASE"])
		}

		if headers["POLY_SIGNATURE"] == "" {
			t.Error("Signature header is empty")
		}

		if headers["POLY_TIMESTAMP"] == "" {
			t.Error("Timestamp header is empty")
		}
	})
}

func TestVerifySignature(t *testing.T) {
	secret := "dGVzdC1zZWNyZXQ=" // base64 encoded "test-secret"
	message := "1234567890POST/order{\"test\":\"data\"}"

	// Create a valid signature
	signer := NewHmacSigner(&ApiKeyCreds{
		Key:    "test-key",
		Secret: secret,
	})

	signature, err := signer.SignRequest("POST", "/order", 1234567890, []byte(`{"test":"data"}`))
	if err != nil {
		t.Fatalf("Failed to sign: %v", err)
	}

	// Verify the signature
	valid, err := VerifySignature(signature, secret, message)
	if err != nil {
		t.Fatalf("Failed to verify signature: %v", err)
	}

	if !valid {
		t.Error("Signature verification failed for valid signature")
	}

	// Test invalid signature
	valid, err = VerifySignature("invalid-signature", secret, message)
	if err != nil {
		t.Fatalf("Failed to verify signature: %v", err)
	}

	if valid {
		t.Error("Signature verification passed for invalid signature")
	}
}
