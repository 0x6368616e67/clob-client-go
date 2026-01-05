package auth

import (
	"crypto/ecdsa"
	"fmt"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/crypto"
)

// OrderSigner is an interface for signing orders
type OrderSigner interface {
	SignOrder(order OrderSignable) (string, error)
	GetAddress() string
	GetChainID() int64
}

// OrderSignable represents an order that can be signed
type OrderSignable interface {
	GetSalt() string
	GetMaker() string
	GetSigner() string
	GetTaker() string
	GetTokenID() string
	GetMakerAmount() string
	GetTakerAmount() string
	GetExpiration() string
	GetNonce() string
	GetFeeRateBps() string
	GetSide() string
	GetSignatureType() int
}

// EIP712Signer implements order signing using EIP-712
type EIP712Signer struct {
	privateKey *ecdsa.PrivateKey
	chainID    int64
	address    common.Address
}

// NewEIP712Signer creates a new EIP-712 signer
func NewEIP712Signer(privateKeyHex string, chainID int64) (*EIP712Signer, error) {
	if privateKeyHex[:2] == "0x" {
		privateKeyHex = privateKeyHex[2:]
	}

	privateKey, err := crypto.HexToECDSA(privateKeyHex)
	if err != nil {
		return nil, fmt.Errorf("invalid private key: %w", err)
	}

	return &EIP712Signer{
		privateKey: privateKey,
		chainID:    chainID,
		address:    crypto.PubkeyToAddress(privateKey.PublicKey),
	}, nil
}

// SignOrder signs an order using EIP-712
func (s *EIP712Signer) SignOrder(order OrderSignable) (string, error) {
	orderMap := map[string]interface{}{
		"salt":         order.GetSalt(),
		"maker":        order.GetMaker(),
		"signer":       order.GetSigner(),
		"taker":        order.GetTaker(),
		"tokenId":      order.GetTokenID(),
		"makerAmount":  order.GetMakerAmount(),
		"takerAmount":  order.GetTakerAmount(),
		"expiration":   order.GetExpiration(),
		"nonce":        order.GetNonce(),
		"feeRateBps":   order.GetFeeRateBps(),
		"side":         order.GetSide(),
		"signatureType": order.GetSignatureType(),
	}

	orderHash, err := ComputeOrderHash(orderMap)
	if err != nil {
		return "", fmt.Errorf("failed to compute order hash: %w", err)
	}

	signature, err := crypto.Sign(orderHash, s.privateKey)
	if err != nil {
		return "", fmt.Errorf("failed to sign order: %w", err)
	}

	// Adjust v value for Ethereum
	if signature[64] < 27 {
		signature[64] += 27
	}

	return hexutil.Encode(signature), nil
}

// GetAddress returns the signer's address
func (s *EIP712Signer) GetAddress() string {
	return s.address.Hex()
}

// GetChainID returns the chain ID
func (s *EIP712Signer) GetChainID() int64 {
	return s.chainID
}

// GetPrivateKey returns the private key (use with caution)
func (s *EIP712Signer) GetPrivateKey() *ecdsa.PrivateKey {
	return s.privateKey
}
