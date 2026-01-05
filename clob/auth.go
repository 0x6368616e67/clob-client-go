package clob

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"

	"github.com/0x6368616e67/polymarket/auth"
)

// CreateApiKey creates new API key credentials
func (c *Client) CreateApiKey(ctx context.Context, nonce int) (*auth.ApiKeyCreds, error) {
	if c.privateKey == nil {
		return nil, fmt.Errorf("private key required for creating API key")
	}

	resp, err := c.Post(ctx, "/auth/api-key", nil, true)
	if err != nil {
		return nil, fmt.Errorf("failed to create API key: %w", err)
	}

	var result auth.ApiKeyCreds
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	// Update client with new credentials
	c.apiKeyCreds = &result
	c.hmacSigner = auth.NewHmacSigner(&result)

	return &result, nil
}

// DeriveApiKey derives an existing API key for an address and nonce
func (c *Client) DeriveApiKey(ctx context.Context, nonce int) (*auth.ApiKeyCreds, error) {
	if c.privateKey == nil {
		return nil, fmt.Errorf("private key required for deriving API key")
	}

	resp, err := c.Get(ctx, "/auth/derive-api-key", nil)
	if err != nil {
		return nil, fmt.Errorf("failed to derive API key: %w", err)
	}

	var result auth.ApiKeyCreds
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	// Update client with derived credentials
	c.apiKeyCreds = &result
	c.hmacSigner = auth.NewHmacSigner(&result)

	return &result, nil
}

// GetApiKeys retrieves all API keys associated with the address
func (c *Client) GetApiKeys(ctx context.Context) ([]string, error) {
	if c.privateKey == nil {
		return nil, fmt.Errorf("private key required for getting API keys")
	}

	resp, err := c.Get(ctx, "/auth/api-keys", nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get API keys: %w", err)
	}

	var result struct {
		APIKeys []string `json:"apiKeys"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return result.APIKeys, nil
}

// DeleteApiKey deletes the API key used to authenticate the request
func (c *Client) DeleteApiKey(ctx context.Context) (string, error) {
	if c.apiKeyCreds == nil {
		return "", fmt.Errorf("API key credentials required for deletion")
	}

	resp, err := c.Delete(ctx, "/auth/api-key", nil, true)
	if err != nil {
		return "", fmt.Errorf("failed to delete API key: %w", err)
	}

	// The response should be "OK"
	result := string(resp)
	c.apiKeyCreds = nil
	c.hmacSigner = nil

	return result, nil
}

// GetBanStatus checks the ban status for an address
func (c *Client) GetBanStatus(ctx context.Context, address string) (bool, error) {
	resp, err := c.Get(ctx, "/auth/ban-status/cert-required", map[string]string{
		"address": address,
	})
	if err != nil {
		return false, fmt.Errorf("failed to get ban status: %w", err)
	}

	var result struct {
		CertRequired bool `json:"cert_required"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return false, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return result.CertRequired, nil
}

// GetClosedOnlyMode returns the closed only mode status
func (c *Client) GetClosedOnlyMode(ctx context.Context) (bool, error) {
	resp, err := c.Get(ctx, "/auth/ban-status/closed-only", nil)
	if err != nil {
		return false, fmt.Errorf("failed to get closed only mode: %w", err)
	}

	var result struct {
		ClosedOnly bool `json:"closed_only"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return false, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return result.ClosedOnly, nil
}

// generateRandomSalt generates a random salt for orders
func generateRandomSalt() (int, error) {
	b := make([]byte, 8)
	_, err := rand.Read(b)
	if err != nil {
		return 0, err
	}
	salt, err := base64.StdEncoding.DecodeString(base64.StdEncoding.EncodeToString(b))
	if err != nil {
		return 0, err
	}
	return int(salt[0])<<56 | int(salt[1])<<48 | int(salt[2])<<40 | int(salt[3])<<32 |
		int(salt[4])<<24 | int(salt[5])<<16 | int(salt[6])<<8 | int(salt[7]), nil
}
