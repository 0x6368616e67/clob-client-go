package polymarket

import (
	"fmt"

	"github.com/ethereum/go-ethereum/crypto"
)

// Signer represents an Ethereum signer
type Signer struct {
	privateKey string
	publicKey  string
	chainID    int
}

// NewSigner creates a new signer from a private key and chain ID
func NewSigner(privateKey string, chainID int) (*Signer, error) {
	if privateKey == "" {
		return nil, fmt.Errorf("private key cannot be empty")
	}

	// Validate and derive address from private key
	key, err := crypto.HexToECDSA(privateKey)
	if err != nil {
		return nil, fmt.Errorf("invalid private key: %w", err)
	}

	// Get public address
	address := crypto.PubkeyToAddress(key.PublicKey).Hex()

	return &Signer{
		privateKey: privateKey,
		publicKey:  address,
		chainID:    chainID,
	}, nil
}

// Address returns the public address of the signer
func (s *Signer) Address() string {
	return s.publicKey
}

// ChainID returns the chain ID
func (s *Signer) ChainID() int {
	return s.chainID
}

// PrivateKey returns the private key
func (s *Signer) PrivateKey() string {
	return s.privateKey
}

// Sign signs a message hash
func (s *Signer) Sign(messageHash []byte) (string, error) {
	key, err := crypto.HexToECDSA(s.privateKey)
	if err != nil {
		return "", fmt.Errorf("failed to parse private key: %w", err)
	}

	signature, err := crypto.Sign(messageHash, key)
	if err != nil {
		return "", fmt.Errorf("failed to sign: %w", err)
	}

	return fmt.Sprintf("0x%x", signature), nil
}
