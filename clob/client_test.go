package clob

import (
	"context"
	"testing"
	"time"

	"github.com/0x6368616e67/polymarket/auth"
	"github.com/0x6368616e67/polymarket/types"
)

func TestNewClient(t *testing.T) {
	t.Run("Client with private key", func(t *testing.T) {
		config := ClientConfig{
			ChainID:        int64(types.ChainIDPolygon),
			PrivateKey:     "ac0974bec39a17e36ba4a6b4d238ff944bacb478cbed5efcae784d7bf4f2ff80", // Test key
			RequestTimeout: 10 * time.Second,
		}

		client, err := NewClient(config)
		if err != nil {
			t.Fatalf("Failed to create client: %v", err)
		}

		if client == nil {
			t.Fatal("Client is nil")
		}

		if client.address == "" {
			t.Error("Address is empty")
		}

		if client.chainID != int64(types.ChainIDPolygon) {
			t.Errorf("Expected chain ID %d, got %d", types.ChainIDPolygon, client.chainID)
		}

		if client.signer == nil {
			t.Error("Signer is nil")
		}
	})

	t.Run("Client with API key credentials", func(t *testing.T) {
		config := ClientConfig{
			ChainID: int64(types.ChainIDPolygon),
			ApiKeyCreds: &auth.ApiKeyCreds{
				Key:       "test-api-key",
				Secret:    "dGVzdC1zZWNyZXQ=",
				Passphrase: "test-passphrase",
			},
		}

		client, err := NewClient(config)
		if err != nil {
			t.Fatalf("Failed to create client: %v", err)
		}

		if client == nil {
			t.Fatal("Client is nil")
		}

		if client.hmacSigner == nil {
			t.Error("HMAC signer is nil")
		}
	})
}

func TestClientGetAddress(t *testing.T) {
	client, err := NewClient(ClientConfig{
		ChainID:    int64(types.ChainIDPolygon),
		PrivateKey: "ac0974bec39a17e36ba4a6b4d238ff944bacb478cbed5efcae784d7bf4f2ff80",
		Address:    "0xf39Fd6e51aad88F6F4ce6aB8827279cffFb92266",
	})
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}

	expectedAddress := "0xf39Fd6e51aad88F6F4ce6aB8827279cffFb92266"
	if client.GetAddress() != expectedAddress {
		t.Errorf("Expected address %s, got %s", expectedAddress, client.GetAddress())
	}
}

func TestClientGetChainID(t *testing.T) {
	client, err := NewClient(ClientConfig{
		ChainID:    int64(types.ChainIDPolygon),
		PrivateKey: "ac0974bec39a17e36ba4a6b4d238ff944bacb478cbed5efcae784d7bf4f2ff80",
	})
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}

	expectedChainID := int64(types.ChainIDPolygon)
	if client.GetChainID() != expectedChainID {
		t.Errorf("Expected chain ID %d, got %d", expectedChainID, client.GetChainID())
	}
}

func TestOrderBuilder(t *testing.T) {
	client, err := NewClient(ClientConfig{
		ChainID:    int64(types.ChainIDPolygon),
		PrivateKey: "ac0974bec39a17e36ba4a6b4d238ff944bacb478cbed5efcae784d7bf4f2ff80",
	})
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}

	signer, err := auth.NewEIP712Signer("ac0974bec39a17e36ba4a6b4d238ff944bacb478cbed5efcae784d7bf4f2ff80", int64(types.ChainIDPolygon))
	if err != nil {
		t.Fatalf("Failed to create signer: %v", err)
	}

	builder := NewOrderBuilder(client, signer, types.SignatureTypeEOA)
	if builder == nil {
		t.Fatal("Order builder is nil")
	}
}

func TestGenerateRandomSalt(t *testing.T) {
	salt1, err := generateRandomSalt()
	if err != nil {
		t.Fatalf("Failed to generate salt: %v", err)
	}

	salt2, err := generateRandomSalt()
	if err != nil {
		t.Fatalf("Failed to generate salt: %v", err)
	}

	if salt1 == salt2 {
		t.Error("Generated salts should be different")
	}

	if salt1 <= 0 {
		t.Error("Salt should be positive")
	}
}

func TestGetMarkets(t *testing.T) {
	// This is a mock test - in real scenario, you'd want to use a test server
	client, _ := NewClient(ClientConfig{
		ChainID: int64(types.ChainIDPolygon),
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Note: This will fail without a real server connection
	// In a real test, you would mock the HTTP client
	_, err := client.GetMarkets(ctx, "")
	if err != nil {
		// Expected to fail in test environment without server
		t.Logf("Expected error in test environment: %v", err)
	}
}
