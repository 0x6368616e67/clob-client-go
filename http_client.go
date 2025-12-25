package polymarket

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// httpClient represents an HTTP client
type httpClient struct {
	client *http.Client
}

// newHttpClient creates a new HTTP client
func newHttpClient() *httpClient {
	return &httpClient{
		client: &http.Client{},
	}
}

// Request makes an HTTP request
func (c *httpClient) Request(endpoint, method string, headers map[string]string, data interface{}) ([]byte, error) {
	var bodyReader io.Reader

	// Serialize body if provided
	if data != nil {
		if dataStr, ok := data.(string); ok {
			// Pre-serialized body: send exact bytes
			bodyReader = bytes.NewBufferString(dataStr)
		} else {
			// JSON body
			jsonData, err := json.Marshal(data)
			if err != nil {
				return nil, fmt.Errorf("failed to marshal body: %w", err)
			}
			bodyReader = bytes.NewBuffer(jsonData)
		}
	}

	// Create request
	req, err := http.NewRequest(method, endpoint, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Set headers
	c.overloadHeaders(req, method, headers)
	for key, value := range headers {
		req.Header.Set(key, value)
	}

	// Send request
	resp, err := c.client.Do(req)
	if err != nil {
		return nil, NewPolyApiExceptionFromError(fmt.Sprintf("Request exception: %v", err))
	}
	defer resp.Body.Close()

	// Read response
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	// Check status code
	if resp.StatusCode != 200 {
		return nil, NewPolyApiException(resp.StatusCode, respBody)
	}

	return respBody, nil
}

// Post makes a POST request
func (c *httpClient) Post(endpoint string, headers map[string]string, data interface{}) ([]byte, error) {
	return c.Request(endpoint, "POST", headers, data)
}

// Get makes a GET request
func (c *httpClient) Get(endpoint string, headers map[string]string, data interface{}) ([]byte, error) {
	return c.Request(endpoint, "GET", headers, data)
}

// Delete makes a DELETE request
func (c *httpClient) Delete(endpoint string, headers map[string]string, data interface{}) ([]byte, error) {
	return c.Request(endpoint, "DELETE", headers, data)
}

// Put makes a PUT request
func (c *httpClient) Put(endpoint string, headers map[string]string, data interface{}) ([]byte, error) {
	return c.Request(endpoint, "PUT", headers, data)
}

// overloadHeaders sets default headers
func (c *httpClient) overloadHeaders(req *http.Request, method string, customHeaders map[string]string) {
	headers := req.Header

	// Set User-Agent if not provided
	if customHeaders == nil || customHeaders["User-Agent"] == "" {
		headers.Set("User-Agent", "polymarket-go")
	}

	headers.Set("Accept", "*/*")
	headers.Set("Connection", "keep-alive")
	headers.Set("Content-Type", "application/json")

	if method == "GET" {
		headers.Set("Accept-Encoding", "gzip")
	}
}

// BuildQueryParams builds query parameters for a URL
func BuildQueryParams(url, param, val string) string {
	if len(url) > 0 && url[len(url)-1] == '?' {
		return fmt.Sprintf("%s%s=%s", url, param, val)
	}
	return fmt.Sprintf("%s&%s=%s", url, param, val)
}

// AddTradeQueryParams adds trade query parameters to a URL
func AddTradeQueryParams(baseURL string, params *TradeParams, nextCursor string) string {
	url := baseURL

	hasQuery := nextCursor != "" || (params != nil && (
		params.Market != "" ||
		params.AssetID != "" ||
		params.Before != nil ||
		params.After != nil ||
		params.MakerAddress != "" ||
		params.ID != ""))

	if hasQuery {
		url += "?"
	}

	if params != nil {
		if params.Market != "" {
			url = BuildQueryParams(url, "market", params.Market)
		}
		if params.AssetID != "" {
			url = BuildQueryParams(url, "asset_id", params.AssetID)
		}
		if params.After != nil {
			url = BuildQueryParams(url, "after", fmt.Sprintf("%d", *params.After))
		}
		if params.Before != nil {
			url = BuildQueryParams(url, "before", fmt.Sprintf("%d", *params.Before))
		}
		if params.MakerAddress != "" {
			url = BuildQueryParams(url, "maker_address", params.MakerAddress)
		}
		if params.ID != "" {
			url = BuildQueryParams(url, "id", params.ID)
		}
	}

	if nextCursor != "" {
		url = BuildQueryParams(url, "next_cursor", nextCursor)
	}

	return url
}

// AddOpenOrdersQueryParams adds open order query parameters to a URL
func AddOpenOrdersQueryParams(baseURL string, params *OpenOrderParams, nextCursor string) string {
	url := baseURL

	hasQuery := nextCursor != "" || (params != nil && (
		params.Market != "" ||
		params.AssetID != "" ||
		params.ID != ""))

	if hasQuery {
		url += "?"
	}

	if params != nil {
		if params.Market != "" {
			url = BuildQueryParams(url, "market", params.Market)
		}
		if params.AssetID != "" {
			url = BuildQueryParams(url, "asset_id", params.AssetID)
		}
		if params.ID != "" {
			url = BuildQueryParams(url, "id", params.ID)
		}
	}

	if nextCursor != "" {
		url = BuildQueryParams(url, "next_cursor", nextCursor)
	}

	return url
}

// AddDropNotificationsQueryParams adds drop notifications query parameters to a URL
func AddDropNotificationsQueryParams(baseURL string, params *DropNotificationParams) string {
	url := baseURL
	if params != nil && len(params.IDs) > 0 {
		url += "?"
		idsStr := ""
		for i, id := range params.IDs {
			if i > 0 {
				idsStr += ","
			}
			idsStr += id
		}
		url = BuildQueryParams(url, "ids", idsStr)
	}
	return url
}

// AddBalanceAllowanceQueryParams adds balance allowance query parameters to a URL
func AddBalanceAllowanceQueryParams(baseURL string, params *BalanceAllowanceParams) string {
	url := baseURL
	if params != nil {
		url += "?"
		if params.AssetType != "" {
			url = BuildQueryParams(url, "asset_type", string(params.AssetType))
		}
		if params.TokenID != "" {
			url = BuildQueryParams(url, "token_id", params.TokenID)
		}
		if params.SignatureType != -1 {
			url = BuildQueryParams(url, "signature_type", fmt.Sprintf("%d", params.SignatureType))
		}
	}
	return url
}

// AddOrderScoringQueryParams adds order scoring query parameters to a URL
func AddOrderScoringQueryParams(baseURL string, params *OrderScoringParams) string {
	url := baseURL
	if params != nil {
		url += "?"
		url = BuildQueryParams(url, "order_id", params.OrderID)
	}
	return url
}

// AddOrdersScoringQueryParams adds orders scoring query parameters to a URL
func AddOrdersScoringQueryParams(baseURL string, params *OrdersScoringParams) string {
	url := baseURL
	if params != nil {
		url += "?"
		idsStr := ""
		for i, id := range params.OrderIDs {
			if i > 0 {
				idsStr += ","
			}
			idsStr += id
		}
		url = BuildQueryParams(url, "order_ids", idsStr)
	}
	return url
}
