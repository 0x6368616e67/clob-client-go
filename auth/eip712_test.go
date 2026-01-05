package auth

import (
	"testing"

	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/crypto"
)

func TestSignClobAuth(t *testing.T) {
	privateKey, err := crypto.GenerateKey() // Generate random key
	if err != nil {
		t.Fatalf("Failed to create private key: %v", err)
	}

	chainID := int64(137)
	timestamp := "1234567890"
	nonce := 0 // Must be uint256 compatible

	signature, err := SignClobAuth(privateKey, chainID, timestamp, nonce)
	if err != nil {
		t.Fatalf("Failed to sign: %v", err)
	}

	if signature == "" {
		t.Fatal("Signature is empty")
	}

	// Signature should be 65 bytes encoded as hex (130 chars + 0x prefix)
	sigBytes, err := hexutil.Decode(signature)
	if err != nil {
		t.Fatalf("Failed to decode signature: %v", err)
	}

	if len(sigBytes) != 65 {
		t.Errorf("Expected signature length 65, got %d", len(sigBytes))
	}
}

func TestRecoverAddressFromClobAuth(t *testing.T) {
	privateKey, err := crypto.GenerateKey()
	if err != nil {
		t.Fatalf("Failed to generate private key: %v", err)
	}

	chainID := int64(137)
	timestamp := "1234567890"
	nonce := 0 // Must be uint256 compatible

	signature, err := SignClobAuth(privateKey, chainID, timestamp, nonce)
	if err != nil {
		t.Fatalf("Failed to sign: %v", err)
	}

	// Get the address that signed the message
	address := crypto.PubkeyToAddress(privateKey.PublicKey).Hex()

	recoveredAddress, err := RecoverAddressFromClobAuth(signature, chainID, timestamp, nonce, address)
	if err != nil {
		t.Fatalf("Failed to recover address: %v", err)
	}

	expectedAddress := crypto.PubkeyToAddress(privateKey.PublicKey)
	if recoveredAddress != expectedAddress {
		t.Errorf("Expected address %s, got %s", expectedAddress.Hex(), recoveredAddress.Hex())
	}
}

func TestComputeOrderHash(t *testing.T) {
	order := map[string]interface{}{
		"salt":         "12345",
		"maker":        "0x742d35Cc6634C0532925a3b844Bc9e7595f0bEb",
		"signer":       "0x742d35Cc6634C0532925a3b844Bc9e7595f0bEb",
		"taker":        "0x0000000000000000000000000000000000000000",
		"tokenId":      "12345",
		"makerAmount":  "1000000",
		"takerAmount":  "500000000000000000",
		"expiration":   "1234567890",
		"nonce":        "0",
		"feeRateBps":   "0",
		"side":         "BUY",
		"signatureType": 0,
	}

	hash, err := ComputeOrderHash(order)
	if err != nil {
		t.Fatalf("Failed to compute order hash: %v", err)
	}

	if len(hash) != 32 {
		t.Errorf("Expected hash length 32, got %d", len(hash))
	}
}

func TestEIP712Signer(t *testing.T) {
	privateKeyHex := "ac0974bec39a17e36ba4a6b4d238ff944bacb478cbed5efcae784d7bf4f2ff80"
	chainID := int64(137)

	signer, err := NewEIP712Signer(privateKeyHex, chainID)
	if err != nil {
		t.Fatalf("Failed to create signer: %v", err)
	}

	expectedAddress := "0xf39Fd6e51aad88F6F4ce6aB8827279cffFb92266"
	if signer.GetAddress() != expectedAddress {
		t.Errorf("Expected address %s, got %s", expectedAddress, signer.GetAddress())
	}

	if signer.GetChainID() != chainID {
		t.Errorf("Expected chain ID %d, got %d", chainID, signer.GetChainID())
	}
}
