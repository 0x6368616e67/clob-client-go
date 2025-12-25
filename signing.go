package polymarket

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"strings"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/math"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/signer/core/apitypes"
)

const (
	ClobDomainName = "ClobAuthDomain"
	ClobVersion    = "1"
	MsgToSign      = "This message attests that I control the given wallet"
)

// BuildHMACSignature creates an HMAC signature by signing a payload with the secret
func BuildHMACSignature(secret string, timestamp int64, method string, requestPath string, body interface{}) (string, error) {
	// Decode base64 secret
	base64Secret, err := base64.URLEncoding.DecodeString(secret)
	if err != nil {
		return "", fmt.Errorf("failed to decode secret: %w", err)
	}

	// Build message
	message := fmt.Sprintf("%d%s%s", timestamp, method, requestPath)

	// Add body if present
	if body != nil {
		bodyStr := fmt.Sprintf("%v", body)
		// Replace single quotes with double quotes (necessary for compatibility with Python/TS)
		bodyStr = strings.ReplaceAll(bodyStr, "'", "\"")
		message += bodyStr
	}

	// Create HMAC
	h := hmac.New(sha256.New, base64Secret)
	h.Write([]byte(message))

	// Encode to base64
	signature := base64.URLEncoding.EncodeToString(h.Sum(nil))

	return signature, nil
}

// SignClobAuthMessageWithChainID signs a CLOB authentication message with an explicit chain ID
func SignClobAuthMessageWithChainID(privateKey string, address string, chainID int, timestamp int64, nonce int) (string, error) {
	// Get private key
	key, err := crypto.HexToECDSA(privateKey)
	if err != nil {
		return "", fmt.Errorf("failed to parse private key: %w", err)
	}

	// Create typed data
	typedData := apitypes.TypedData{
		Types: apitypes.Types{
			"EIP712Domain": []apitypes.Type{
				{Name: "name", Type: "string"},
				{Name: "version", Type: "string"},
				{Name: "chainId", Type: "string"},
			},
			"ClobAuth": []apitypes.Type{
				{Name: "address", Type: "address"},
				{Name: "timestamp", Type: "string"},
				{Name: "nonce", Type: "uint256"},
				{Name: "message", Type: "string"},
			},
		},
		PrimaryType: "ClobAuth",
		Domain: apitypes.TypedDataDomain{
			Name:    ClobDomainName,
			Version: ClobVersion,
			ChainId: math.NewHexOrDecimal256(int64(chainID)),
		},
		Message: apitypes.TypedDataMessage{
			"address":   address,
			"timestamp": fmt.Sprintf("%d", timestamp),
			"nonce":     nonce,
			"message":   MsgToSign,
		},
	}

	// Hash the typed data
	hash, _, err := apitypes.TypedDataAndHash(typedData)
	if err != nil {
		return "", fmt.Errorf("failed to hash typed data: %w", err)
	}

	// Sign the hash
	signature, err := crypto.Sign(hash, key)
	if err != nil {
		return "", fmt.Errorf("failed to sign: %w", err)
	}

	// Add 0x prefix
	return fmt.Sprintf("0x%x", signature), nil
}

// GetClobAuthDomain returns the EIP-712 domain for CLOB authentication
func GetClobAuthDomain(chainID int) apitypes.TypedDataDomain {
	return apitypes.TypedDataDomain{
		Name:    ClobDomainName,
		Version: ClobVersion,
		ChainId: math.NewHexOrDecimal256(int64(chainID)),
	}
}

// Keccak256 computes the Ethereum Keccak256 hash of data
func Keccak256(data []byte) []byte {
	return crypto.Keccak256(data)
}

// HexToAddress converts a hex string to an Ethereum address
func HexToAddress(s string) common.Address {
	return common.HexToAddress(s)
}
