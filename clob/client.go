package clob

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/0x6368616e67/polymarket/auth"
	"github.com/0x6368616e67/polymarket/types"
)

// Client is the Polymarket CLOB client
type Client struct {
	httpClient    *http.Client
	clobEndpoint  string
	chainID       int64
	address       string
	apiKeyCreds   *auth.ApiKeyCreds
	signer        auth.OrderSigner
	privateKey    *ecdsa.PrivateKey
	hmacSigner    *auth.HmacSigner
}

// ClientConfig represents the configuration for creating a new client
type ClientConfig struct {
	ChainID         int64
	ClobEndpoint    string
	Address         string
	PrivateKey      string
	ApiKeyCreds     *auth.ApiKeyCreds
	SignatureType   types.SignatureType
	FunderAddress   string
	RequestTimeout  time.Duration
}

// NewClient creates a new CLOB client
func NewClient(config ClientConfig) (*Client, error) {
	if config.ClobEndpoint == "" {
		config.ClobEndpoint = "https://clob.polymarket.com"
	}

	if config.RequestTimeout == 0 {
		config.RequestTimeout = 30 * time.Second
	}

	c := &Client{
		httpClient: &http.Client{
			Timeout: config.RequestTimeout,
		},
		clobEndpoint: config.ClobEndpoint,
		chainID:      config.ChainID,
		address:      config.Address,
		apiKeyCreds:  config.ApiKeyCreds,
	}

	// Initialize signer if private key is provided
	if config.PrivateKey != "" {
		signer, err := auth.NewEIP712Signer(config.PrivateKey, config.ChainID)
		if err != nil {
			return nil, fmt.Errorf("failed to create signer: %w", err)
		}
		c.signer = signer
		c.privateKey = signer.GetPrivateKey()

		// Set address from signer if not provided
		if c.address == "" {
			c.address = signer.GetAddress()
		}
	}

	// Initialize HMAC signer if API key credentials are provided
	if config.ApiKeyCreds != nil {
		c.hmacSigner = auth.NewHmacSigner(config.ApiKeyCreds)
	}

	return c, nil
}

// doRequest performs an HTTP request with authentication
func (c *Client) doRequest(ctx context.Context, method, endpoint string, headers map[string]string, body interface{}, useAuth bool) ([]byte, error) {
	var reqBody io.Reader
	var bodyBytes []byte

	if body != nil {
		var err error
		bodyBytes, err = json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request body: %w", err)
		}
		reqBody = bytes.NewReader(bodyBytes)
	}

	reqURL := c.clobEndpoint + endpoint
	req, err := http.NewRequestWithContext(ctx, method, reqURL, reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Set default headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	// Add custom headers
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	// Add authentication headers
	if useAuth {
		authHeaders, err := c.getAuthHeaders(method, endpoint, bodyBytes)
		if err != nil {
			return nil, fmt.Errorf("failed to get auth headers: %w", err)
		}
		for k, v := range authHeaders {
			req.Header.Set(k, v)
		}
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode >= 400 {
		return respBody, fmt.Errorf("request failed with status %d: %s", resp.StatusCode, string(respBody))
	}

	return respBody, nil
}

// getAuthHeaders returns the authentication headers for a request
func (c *Client) getAuthHeaders(method, endpoint string, body []byte) (map[string]string, error) {
	// Use HMAC authentication if API key credentials are available
	if c.hmacSigner != nil {
		return c.hmacSigner.GetHeaders(method, endpoint, body)
	}

	// Otherwise use EIP-712 signature for authentication
	if c.privateKey != nil {
		timestamp := strconv.FormatInt(time.Now().Unix(), 10)
		signature, err := auth.SignClobAuth(c.privateKey, c.chainID, timestamp, 0)
		if err != nil {
			return nil, fmt.Errorf("failed to sign auth message: %w", err)
		}

		return map[string]string{
			"POLY_ADDRESS":   c.address,
			"POLY_SIGNATURE": signature,
			"POLY_TIMESTAMP": timestamp,
			"POLY_NONCE":     "0",
		}, nil
	}

	return nil, fmt.Errorf("no authentication method available")
}

// Get performs a GET request
func (c *Client) Get(ctx context.Context, endpoint string, params map[string]string) ([]byte, error) {
	if len(params) > 0 {
		query := url.Values{}
		for k, v := range params {
			query.Add(k, v)
		}
		endpoint = endpoint + "?" + query.Encode()
	}

	return c.doRequest(ctx, http.MethodGet, endpoint, nil, nil, false)
}

// Post performs a POST request
func (c *Client) Post(ctx context.Context, endpoint string, body interface{}, useAuth bool) ([]byte, error) {
	return c.doRequest(ctx, http.MethodPost, endpoint, nil, body, useAuth)
}

// Delete performs a DELETE request
func (c *Client) Delete(ctx context.Context, endpoint string, body interface{}, useAuth bool) ([]byte, error) {
	return c.doRequest(ctx, http.MethodDelete, endpoint, nil, body, useAuth)
}

// Put performs a PUT request
func (c *Client) Put(ctx context.Context, endpoint string, body interface{}, useAuth bool) ([]byte, error) {
	return c.doRequest(ctx, http.MethodPut, endpoint, nil, body, useAuth)
}

// GetAddress returns the client's address
func (c *Client) GetAddress() string {
	return c.address
}

// GetChainID returns the client's chain ID
func (c *Client) GetChainID() int64 {
	return c.chainID
}
