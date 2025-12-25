package polymarket

import (
	"fmt"
	"time"
)

const (
	PolyAddress     = "POLY_ADDRESS"
	PolySignature   = "POLY_SIGNATURE"
	PolyTimestamp   = "POLY_TIMESTAMP"
	PolyNonce       = "POLY_NONCE"
	PolyAPIKey      = "POLY_API_KEY"
	PolyPassphrase  = "POLY_PASSPHRASE"
)

// CreateLevel1Headers creates Level 1 Poly headers for a request
func CreateLevel1Headers(privateKey string, address string, chainID int, nonce int) (map[string]string, error) {
	timestamp := time.Now().Unix()

	nonceVal := 0
	if nonce > 0 {
		nonceVal = nonce
	}

	signature, err := SignClobAuthMessageWithChainID(privateKey, address, chainID, timestamp, nonceVal)
	if err != nil {
		return nil, fmt.Errorf("failed to sign clob auth message: %w", err)
	}

	return map[string]string{
		PolyAddress:   address,
		PolySignature: signature,
		PolyTimestamp: fmt.Sprintf("%d", timestamp),
		PolyNonce:     fmt.Sprintf("%d", nonceVal),
	}, nil
}

// CreateLevel2Headers creates Level 2 Poly headers for a request
func CreateLevel2Headers(privateKey string, address string, chainID int, creds ApiCreds, args RequestArgs) (map[string]string, error) {
	timestamp := time.Now().Unix()

	// Prefer pre-serialized body for deterministic signing
	bodyForSig := args.SerializedBody
	if bodyForSig == "" {
		if args.Body != nil {
			bodyForSig = fmt.Sprintf("%v", args.Body)
		}
	}

	hmacSig, err := BuildHMACSignature(creds.APISecret, timestamp, args.Method, args.RequestPath, bodyForSig)
	if err != nil {
		return nil, fmt.Errorf("failed to build hmac signature: %w", err)
	}

	return map[string]string{
		PolyAddress:    address,
		PolySignature:  hmacSig,
		PolyTimestamp:  fmt.Sprintf("%d", timestamp),
		PolyAPIKey:     creds.APIKey,
		PolyPassphrase: creds.APIPassphrase,
	}, nil
}

// EnrichL2HeadersWithBuilderHeaders enriches L2 headers with builder headers
func EnrichL2HeadersWithBuilderHeaders(l2Headers map[string]string, builderHeaders map[string]string) map[string]string {
	result := make(map[string]string)
	for k, v := range l2Headers {
		result[k] = v
	}
	for k, v := range builderHeaders {
		result[k] = v
	}
	return result
}
