package auth

import (
	"crypto/ecdsa"
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/common/math"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/signer/core/apitypes"
	"golang.org/x/crypto/sha3"
)

// ClobAuthDomain is the EIP-712 domain for CLOB authentication
var ClobAuthDomain = apitypes.TypedDataDomain{
	Name:    "ClobAuthDomain",
	Version: "1",
	// ChainId will be set dynamically
}

// ClobAuthMessage is the EIP-712 message type for CLOB authentication
var ClobAuthMessageType = apitypes.TypedDataMessage{
	"address":   "address",
	"timestamp": "string",
	"nonce":     "uint256",
	"message":   "string",
}

// ClobAuthMessage represents the message to sign for CLOB authentication
type ClobAuthMessage struct {
	Address   string `json:"address"`
	Timestamp string `json:"timestamp"`
	Nonce     string `json:"nonce"` // Stored as string for uint256 compatibility
	Message   string `json:"message"`
}

// ClobAuthStaticMessage is the static message used for authentication
const ClobAuthStaticMessage = "This message attests that I control the given wallet"

// SignClobAuth signs a CLOB authentication message
func SignClobAuth(privateKey *ecdsa.PrivateKey, chainID int64, timestamp string, nonce int) (string, error) {
	address := crypto.PubkeyToAddress(privateKey.PublicKey).Hex()

	message := ClobAuthMessage{
		Address:   address,
		Timestamp: timestamp,
		Nonce:     fmt.Sprintf("%d", nonce), // Convert to string for uint256
		Message:   ClobAuthStaticMessage,
	}

	domain := ClobAuthDomain
	domain.ChainId = math.NewHexOrDecimal256(chainID)

	typedData := apitypes.TypedData{
		Types: apitypes.Types{
			"EIP712Domain": {
				{Name: "name", Type: "string"},
				{Name: "version", Type: "string"},
				{Name: "chainId", Type: "uint256"},
			},
			"ClobAuth": {
				{Name: "address", Type: "address"},
				{Name: "timestamp", Type: "string"},
				{Name: "nonce", Type: "uint256"},
				{Name: "message", Type: "string"},
			},
		},
		PrimaryType: "ClobAuth",
		Domain:      domain,
		Message: apitypes.TypedDataMessage{
			"address":   message.Address,
			"timestamp": message.Timestamp,
			"nonce":     message.Nonce,
			"message":   message.Message,
		},
	}

	// Hash the structured data
	typedDataHash, _, err := apitypes.TypedDataAndHash(typedData)
	if err != nil {
		return "", fmt.Errorf("failed to hash typed data: %w", err)
	}

	// Sign the hash
	signature, err := crypto.Sign(typedDataHash, privateKey)
	if err != nil {
		return "", fmt.Errorf("failed to sign: %w", err)
	}

	// Adjust v value for Ethereum
	if signature[64] < 27 {
		signature[64] += 27
	}

	return hexutil.Encode(signature), nil
}

// RecoverAddressFromClobAuth recovers the address from a CLOB auth signature
// Note: The address in the message must match the signer's address for recovery to work
func RecoverAddressFromClobAuth(signatureHex string, chainID int64, timestamp string, nonce int, address string) (common.Address, error) {
	signature, err := hexutil.Decode(signatureHex)
	if err != nil {
		return common.Address{}, fmt.Errorf("invalid signature hex: %w", err)
	}

	if len(signature) != 65 {
		return common.Address{}, fmt.Errorf("invalid signature length: %d", len(signature))
	}

	// Adjust v value if needed
	if signature[64] >= 27 {
		signature[64] -= 27
	}

	// Reconstruct the message with the provided address
	message := ClobAuthMessage{
		Address:   address,
		Timestamp: timestamp,
		Nonce:     fmt.Sprintf("%d", nonce),
		Message:   ClobAuthStaticMessage,
	}

	domain := ClobAuthDomain
	domain.ChainId = math.NewHexOrDecimal256(chainID)

	typedData := apitypes.TypedData{
		Types: apitypes.Types{
			"EIP712Domain": {
				{Name: "name", Type: "string"},
				{Name: "version", Type: "string"},
				{Name: "chainId", Type: "uint256"},
			},
			"ClobAuth": {
				{Name: "address", Type: "address"},
				{Name: "timestamp", Type: "string"},
				{Name: "nonce", Type: "uint256"},
				{Name: "message", Type: "string"},
			},
		},
		PrimaryType: "ClobAuth",
		Domain:      domain,
		Message: apitypes.TypedDataMessage{
			"address":   message.Address,
			"timestamp": message.Timestamp,
			"nonce":     message.Nonce,
			"message":   message.Message,
		},
	}

	typedDataHash, _, err := apitypes.TypedDataAndHash(typedData)
	if err != nil {
		return common.Address{}, fmt.Errorf("failed to hash typed data: %w", err)
	}

	pubkey, err := crypto.SigToPub(typedDataHash, signature)
	if err != nil {
		return common.Address{}, fmt.Errorf("failed to recover public key: %w", err)
	}

	return crypto.PubkeyToAddress(*pubkey), nil
}

// ComputeOrderHash computes the hash of an order for signing
func ComputeOrderHash(order map[string]interface{}) ([]byte, error) {
	hasher := sha3.NewLegacyKeccak256()

	// Salt
	if salt, ok := order["salt"].(string); ok {
		hasher.Write(common.FromHex(salt))
	}

	// Maker
	if maker, ok := order["maker"].(string); ok {
		hasher.Write(common.HexToHash(maker).Bytes())
	}

	// Signer
	if signer, ok := order["signer"].(string); ok {
		hasher.Write(common.HexToHash(signer).Bytes())
	}

	// Taker
	if taker, ok := order["taker"].(string); ok {
		hasher.Write(common.HexToHash(taker).Bytes())
	}

	// TokenId
	if tokenID, ok := order["tokenId"].(string); ok {
		id := new(big.Int)
		id.SetString(tokenID, 10)
		hasher.Write(common.LeftPadBytes(id.Bytes(), 32))
	}

	// MakerAmount
	if makerAmount, ok := order["makerAmount"].(string); ok {
		amount := new(big.Int)
		amount.SetString(makerAmount, 10)
		hasher.Write(common.LeftPadBytes(amount.Bytes(), 32))
	}

	// TakerAmount
	if takerAmount, ok := order["takerAmount"].(string); ok {
		amount := new(big.Int)
		amount.SetString(takerAmount, 10)
		hasher.Write(common.LeftPadBytes(amount.Bytes(), 32))
	}

	// Expiration
	if expiration, ok := order["expiration"].(string); ok {
		exp := new(big.Int)
		exp.SetString(expiration, 10)
		hasher.Write(common.LeftPadBytes(exp.Bytes(), 32))
	}

	// Nonce
	if nonce, ok := order["nonce"].(string); ok {
		n := new(big.Int)
		n.SetString(nonce, 10)
		hasher.Write(common.LeftPadBytes(n.Bytes(), 32))
	}

	// FeeRateBps
	if feeRateBps, ok := order["feeRateBps"].(string); ok {
		fee := new(big.Int)
		fee.SetString(feeRateBps, 10)
		hasher.Write(common.LeftPadBytes(fee.Bytes(), 32))
	}

	// Side (encoded as uint256)
	if side, ok := order["side"].(string); ok {
		sideValue := big.NewInt(0)
		if side == "BUY" {
			sideValue = big.NewInt(0)
		} else if side == "SELL" {
			sideValue = big.NewInt(1)
		}
		hasher.Write(common.LeftPadBytes(sideValue.Bytes(), 32))
	}

	// SignatureType (encoded as uint256)
	if sigType, ok := order["signatureType"].(int); ok {
		hasher.Write(common.LeftPadBytes(big.NewInt(int64(sigType)).Bytes(), 32))
	}

	return hasher.Sum(nil), nil
}
