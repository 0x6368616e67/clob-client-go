package polymarket

import (
	"encoding/json"
	"fmt"
	"log"
	"sync"
)

// ClobClient represents the CLOB client
type ClobClient struct {
	host          string
	chainID       int
	signer        *Signer
	creds         *ApiCreds
	mode          int
	builder       *OrderBuilder
	builderConfig interface{} // BuilderConfig from py-builder-signing-sdk

	// Local caches
	tickSizes   map[string]TickSize
	negRisks    map[string]bool
	feeRates    map[string]int
	cacheMutex  sync.RWMutex

	// RFQ client
	rfq *rfqClientInternal

	// HTTP client
	httpClient *httpClient

	// Logger
	logger *log.Logger
}

// ClobClientOptions represents options for creating a CLOB client
type ClobClientOptions struct {
	Host          string
	ChainID       int
	PrivateKey    string
	Creds         *ApiCreds
	SignatureType SignatureType
	Funder        string
	BuilderConfig interface{}
}

// NewClobClient creates a new CLOB client
func NewClobClient(options ClobClientOptions) (*ClobClient, error) {
	// Clean host
	host := options.Host
	if len(host) > 0 && host[len(host)-1] == '/' {
		host = host[:len(host)-1]
	}

	client := &ClobClient{
		host:       host,
		chainID:    options.ChainID,
		creds:      options.Creds,
		httpClient: newHttpClient(),
		tickSizes:  make(map[string]TickSize),
		negRisks:   make(map[string]bool),
		feeRates:   make(map[string]int),
		logger:     log.Default(),
	}

	// Create signer if private key provided
	if options.PrivateKey != "" {
		signer, err := NewSigner(options.PrivateKey, options.ChainID)
		if err != nil {
			return nil, fmt.Errorf("failed to create signer: %w", err)
		}
		client.signer = signer
	}

	// Determine mode
	client.mode = client.getClientMode()

	// Create order builder if signer available
	if client.signer != nil {
		sigType := options.SignatureType
		if sigType == 0 {
			sigType = SignatureTypeEOA
		}
		client.builder = NewOrderBuilder(client.signer, sigType, options.Funder)
	}

	// Set builder config
	client.builderConfig = options.BuilderConfig

	// Create RFQ client
	if client.signer != nil && client.creds != nil && client.builder != nil {
		client.rfq = newRfqClientInternal(host, options.ChainID, client.signer, client.creds, client.builder)
	}

	return client, nil
}

// getClientMode determines the client mode based on available credentials
func (c *ClobClient) getClientMode() int {
	if c.signer != nil && c.creds != nil {
		return Level2
	}
	if c.signer != nil {
		return Level1
	}
	return Level0
}

// Address returns the public address of the signer
func (c *ClobClient) Address() string {
	if c.signer != nil {
		return c.signer.Address()
	}
	return ""
}

// CollateralAddress returns the collateral token address
func (c *ClobClient) CollateralAddress() (string, error) {
	config, err := GetContractConfig(c.chainID, false)
	if err != nil {
		return "", err
	}
	return config.Collateral, nil
}

// ConditionalAddress returns the conditional token address
func (c *ClobClient) ConditionalAddress() (string, error) {
	config, err := GetContractConfig(c.chainID, false)
	if err != nil {
		return "", err
	}
	return config.ConditionalTokens, nil
}

// ExchangeAddress returns the exchange address
func (c *ClobClient) ExchangeAddress(negRisk bool) (string, error) {
	config, err := GetContractConfig(c.chainID, negRisk)
	if err != nil {
		return "", err
	}
	return config.Exchange, nil
}

// GetOK performs a health check
func (c *ClobClient) GetOK() (map[string]interface{}, error) {
	data, err := c.httpClient.Get(c.host+"/", nil, nil)
	if err != nil {
		return nil, err
	}
	return UnwrapJSONResponse(data)
}

// GetServerTime returns the current server time
func (c *ClobClient) GetServerTime() (map[string]interface{}, error) {
	data, err := c.httpClient.Get(c.host+Time, nil, nil)
	if err != nil {
		return nil, err
	}
	return UnwrapJSONResponse(data)
}

// CreateAPIKey creates a new API key
func (c *ClobClient) CreateAPIKey(nonce int) (*ApiCreds, error) {
	if err := c.assertLevel1Auth(); err != nil {
		return nil, err
	}

	h, err := CreateLevel1Headers(c.signer.PrivateKey(), c.signer.Address(), c.chainID, nonce)
	if err != nil {
		return nil, err
	}

	data, err := c.httpClient.Post(c.host+CreateAPIKey, h, nil)
	if err != nil {
		return nil, err
	}

	var result struct {
		APIKey       string `json:"apiKey"`
		Secret       string `json:"secret"`
		Passphrase   string `json:"passphrase"`
	}
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &ApiCreds{
		APIKey:       result.APIKey,
		APISecret:    result.Secret,
		APIPassphrase: result.Passphrase,
	}, nil
}

// DeriveAPIKey derives an existing API key
func (c *ClobClient) DeriveAPIKey(nonce int) (*ApiCreds, error) {
	if err := c.assertLevel1Auth(); err != nil {
		return nil, err
	}

	h, err := CreateLevel1Headers(c.signer.PrivateKey(), c.signer.Address(), c.chainID, nonce)
	if err != nil {
		return nil, err
	}

	data, err := c.httpClient.Get(c.host+DeriveAPIKey, h, nil)
	if err != nil {
		return nil, err
	}

	var result struct {
		APIKey       string `json:"apiKey"`
		Secret       string `json:"secret"`
		Passphrase   string `json:"passphrase"`
	}
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &ApiCreds{
		APIKey:       result.APIKey,
		APISecret:    result.Secret,
		APIPassphrase: result.Passphrase,
	}, nil
}

// CreateOrDeriveAPICreds creates API creds if not already created, otherwise derives them
func (c *ClobClient) CreateOrDeriveAPICreds(nonce int) (*ApiCreds, error) {
	creds, err := c.CreateAPIKey(nonce)
	if err != nil {
		return c.DeriveAPIKey(nonce)
	}
	return creds, nil
}

// SetAPICreds sets API credentials
func (c *ClobClient) SetAPICreds(creds *ApiCreds) {
	c.creds = creds
	c.mode = c.getClientMode()
}

// GetAPIKeys gets available API keys
func (c *ClobClient) GetAPIKeys() (map[string]interface{}, error) {
	if err := c.assertLevel2Auth(); err != nil {
		return nil, err
	}

	args := RequestArgs{
		Method:      "GET",
		RequestPath: GetAPIKeys,
	}
	h, err := CreateLevel2Headers(c.signer.PrivateKey(), c.signer.Address(), c.chainID, *c.creds, args)
	if err != nil {
		return nil, err
	}

	data, err := c.httpClient.Get(c.host+GetAPIKeys, h, nil)
	if err != nil {
		return nil, err
	}
	return UnwrapJSONResponse(data)
}

// GetClosedOnlyMode gets the closed only mode flag
func (c *ClobClient) GetClosedOnlyMode() (map[string]interface{}, error) {
	if err := c.assertLevel2Auth(); err != nil {
		return nil, err
	}

	args := RequestArgs{
		Method:      "GET",
		RequestPath: ClosedOnly,
	}
	h, err := CreateLevel2Headers(c.signer.PrivateKey(), c.signer.Address(), c.chainID, *c.creds, args)
	if err != nil {
		return nil, err
	}

	data, err := c.httpClient.Get(c.host+ClosedOnly, h, nil)
	if err != nil {
		return nil, err
	}
	return UnwrapJSONResponse(data)
}

// DeleteAPIKey deletes an API key
func (c *ClobClient) DeleteAPIKey() (map[string]interface{}, error) {
	if err := c.assertLevel2Auth(); err != nil {
		return nil, err
	}

	args := RequestArgs{
		Method:      "DELETE",
		RequestPath: DeleteAPIKey,
	}
	h, err := CreateLevel2Headers(c.signer.PrivateKey(), c.signer.Address(), c.chainID, *c.creds, args)
	if err != nil {
		return nil, err
	}

	data, err := c.httpClient.Delete(c.host+DeleteAPIKey, h, nil)
	if err != nil {
		return nil, err
	}
	return UnwrapJSONResponse(data)
}

// CreateReadonlyAPIKey creates a readonly API key
func (c *ClobClient) CreateReadonlyAPIKey() (*ReadonlyApiKeyResponse, error) {
	if err := c.assertLevel2Auth(); err != nil {
		return nil, err
	}

	args := RequestArgs{
		Method:      "POST",
		RequestPath: CreateReadonlyAPIKey,
	}
	h, err := CreateLevel2Headers(c.signer.PrivateKey(), c.signer.Address(), c.chainID, *c.creds, args)
	if err != nil {
		return nil, err
	}

	data, err := c.httpClient.Post(c.host+CreateReadonlyAPIKey, h, nil)
	if err != nil {
		return nil, err
	}

	var result ReadonlyApiKeyResponse
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}
	return &result, nil
}

// GetReadonlyAPIKeys gets readonly API keys
func (c *ClobClient) GetReadonlyAPIKeys() ([]string, error) {
	if err := c.assertLevel2Auth(); err != nil {
		return nil, err
	}

	args := RequestArgs{
		Method:      "GET",
		RequestPath: GetReadonlyAPIKeys,
	}
	h, err := CreateLevel2Headers(c.signer.PrivateKey(), c.signer.Address(), c.chainID, *c.creds, args)
	if err != nil {
		return nil, err
	}

	data, err := c.httpClient.Get(c.host+GetReadonlyAPIKeys, h, nil)
	if err != nil {
		return nil, err
	}

	var keys []string
	if err := json.Unmarshal(data, &keys); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}
	return keys, nil
}

// DeleteReadonlyAPIKey deletes a readonly API key
func (c *ClobClient) DeleteReadonlyAPIKey(key string) (map[string]interface{}, error) {
	if err := c.assertLevel2Auth(); err != nil {
		return nil, err
	}

	body := map[string]string{"key": key}
	serialized := toJSONString(body)

	args := RequestArgs{
		Method:         "DELETE",
		RequestPath:    DeleteReadonlyAPIKey,
		Body:           body,
		SerializedBody: serialized,
	}
	h, err := CreateLevel2Headers(c.signer.PrivateKey(), c.signer.Address(), c.chainID, *c.creds, args)
	if err != nil {
		return nil, err
	}

	data, err := c.httpClient.Delete(c.host+DeleteReadonlyAPIKey, h, serialized)
	if err != nil {
		return nil, err
	}
	return UnwrapJSONResponse(data)
}

// ValidateReadonlyAPIKey validates a readonly API key
func (c *ClobClient) ValidateReadonlyAPIKey(address, key string) (map[string]interface{}, error) {
	url := fmt.Sprintf("%s%s?address=%s&key=%s", c.host, ValidateReadonlyAPIKey, address, key)
	data, err := c.httpClient.Get(url, nil, nil)
	if err != nil {
		return nil, err
	}
	return UnwrapJSONResponse(data)
}

// GetMidpoint gets the midpoint for a token
func (c *ClobClient) GetMidpoint(tokenID string) (map[string]interface{}, error) {
	url := fmt.Sprintf("%s%s?token_id=%s", c.host, MidPoint, tokenID)
	data, err := c.httpClient.Get(url, nil, nil)
	if err != nil {
		return nil, err
	}
	return UnwrapJSONResponse(data)
}

// GetMidpoints gets midpoints for multiple tokens
func (c *ClobClient) GetMidpoints(params []BookParams) (map[string]interface{}, error) {
	body := make([]map[string]string, len(params))
	for i, p := range params {
		body[i] = map[string]string{"token_id": p.TokenID}
	}
	data, err := c.httpClient.Post(c.host+MidPoints, nil, body)
	if err != nil {
		return nil, err
	}
	return UnwrapJSONResponse(data)
}

// GetPrice gets the price for a token
func (c *ClobClient) GetPrice(tokenID, side string) (map[string]interface{}, error) {
	url := fmt.Sprintf("%s%s?token_id=%s&side=%s", c.host, Price, tokenID, side)
	data, err := c.httpClient.Get(url, nil, nil)
	if err != nil {
		return nil, err
	}
	return UnwrapJSONResponse(data)
}

// GetPrices gets prices for multiple tokens
func (c *ClobClient) GetPrices(params []BookParams) (map[string]interface{}, error) {
	body := make([]map[string]string, len(params))
	for i, p := range params {
		body[i] = map[string]string{"token_id": p.TokenID, "side": p.Side}
	}
	data, err := c.httpClient.Post(c.host+GetPrices, nil, body)
	if err != nil {
		return nil, err
	}
	return UnwrapJSONResponse(data)
}

// GetSpread gets the spread for a token
func (c *ClobClient) GetSpread(tokenID string) (map[string]interface{}, error) {
	url := fmt.Sprintf("%s%s?token_id=%s", c.host, GetSpread, tokenID)
	data, err := c.httpClient.Get(url, nil, nil)
	if err != nil {
		return nil, err
	}
	return UnwrapJSONResponse(data)
}

// GetSpreads gets spreads for multiple tokens
func (c *ClobClient) GetSpreads(params []BookParams) (map[string]interface{}, error) {
	body := make([]map[string]string, len(params))
	for i, p := range params {
		body[i] = map[string]string{"token_id": p.TokenID}
	}
	data, err := c.httpClient.Post(c.host+GetSpreads, nil, body)
	if err != nil {
		return nil, err
	}
	return UnwrapJSONResponse(data)
}

// GetTickSize gets the tick size for a token (cached)
func (c *ClobClient) GetTickSize(tokenID string) (TickSize, error) {
	c.cacheMutex.RLock()
	if ts, ok := c.tickSizes[tokenID]; ok {
		c.cacheMutex.RUnlock()
		return ts, nil
	}
	c.cacheMutex.RUnlock()

	url := fmt.Sprintf("%s%s?token_id=%s", c.host, GetTickSize, tokenID)
	data, err := c.httpClient.Get(url, nil, nil)
	if err != nil {
		return "", err
	}

	var result struct {
		MinimumTickSize string `json:"minimum_tick_size"`
	}
	if err := json.Unmarshal(data, &result); err != nil {
		return "", fmt.Errorf("failed to parse response: %w", err)
	}

	tickSize := TickSize(result.MinimumTickSize)

	c.cacheMutex.Lock()
	c.tickSizes[tokenID] = tickSize
	c.cacheMutex.Unlock()

	return tickSize, nil
}

// GetNegRisk gets the neg risk flag for a token (cached)
func (c *ClobClient) GetNegRisk(tokenID string) (bool, error) {
	c.cacheMutex.RLock()
	if nr, ok := c.negRisks[tokenID]; ok {
		c.cacheMutex.RUnlock()
		return nr, nil
	}
	c.cacheMutex.RUnlock()

	url := fmt.Sprintf("%s%s?token_id=%s", c.host, GetNegRisk, tokenID)
	data, err := c.httpClient.Get(url, nil, nil)
	if err != nil {
		return false, err
	}

	var result struct {
		NegRisk bool `json:"neg_risk"`
	}
	if err := json.Unmarshal(data, &result); err != nil {
		return false, fmt.Errorf("failed to parse response: %w", err)
	}

	c.cacheMutex.Lock()
	c.negRisks[tokenID] = result.NegRisk
	c.cacheMutex.Unlock()

	return result.NegRisk, nil
}

// GetFeeRateBPS gets the fee rate in basis points for a token (cached)
func (c *ClobClient) GetFeeRateBPS(tokenID string) (int, error) {
	c.cacheMutex.RLock()
	if fr, ok := c.feeRates[tokenID]; ok {
		c.cacheMutex.RUnlock()
		return fr, nil
	}
	c.cacheMutex.RUnlock()

	url := fmt.Sprintf("%s%s?token_id=%s", c.host, GetFeeRate, tokenID)
	data, err := c.httpClient.Get(url, nil, nil)
	if err != nil {
		return 0, err
	}

	var result struct {
		BaseFee *int `json:"base_fee"`
	}
	if err := json.Unmarshal(data, &result); err != nil {
		return 0, fmt.Errorf("failed to parse response: %w", err)
	}

	feeRate := 0
	if result.BaseFee != nil {
		feeRate = *result.BaseFee
	}

	c.cacheMutex.Lock()
	c.feeRates[tokenID] = feeRate
	c.cacheMutex.Unlock()

	return feeRate, nil
}

// resolveTickSize resolves the tick size for a token
func (c *ClobClient) resolveTickSize(tokenID string, tickSize *TickSize) (TickSize, error) {
	minTickSize, err := c.GetTickSize(tokenID)
	if err != nil {
		return "", err
	}

	if tickSize != nil {
		if IsTickSizeSmaller(*tickSize, minTickSize) {
			return "", fmt.Errorf("invalid tick size (%s), minimum for the market is %s", *tickSize, minTickSize)
		}
		return *tickSize, nil
	}

	return minTickSize, nil
}

// getTickSizeOption extracts the tick size from options or returns nil
func getTickSizeOption(options *PartialCreateOrderOptions) *TickSize {
	if options == nil || options.TickSize == nil {
		return nil
	}
	return options.TickSize
}

// resolveFeeRate resolves the fee rate for a token
func (c *ClobClient) resolveFeeRate(tokenID string, userFeeRate int) (int, error) {
	marketFeeRate, err := c.GetFeeRateBPS(tokenID)
	if err != nil {
		return 0, err
	}

	if marketFeeRate > 0 && userFeeRate > 0 && userFeeRate != marketFeeRate {
		return 0, fmt.Errorf("invalid user provided fee rate: (%d), fee rate for the market must be %d", userFeeRate, marketFeeRate)
	}

	return marketFeeRate, nil
}

// CreateOrder creates and signs a limit order
func (c *ClobClient) CreateOrder(args OrderArgs, options *PartialCreateOrderOptions) (*SignedOrder, error) {
	if err := c.assertLevel1Auth(); err != nil {
		return nil, err
	}

	tickSize, err := c.resolveTickSize(args.TokenID, getTickSizeOption(options))
	if err != nil {
		return nil, err
	}

	if !PriceValid(args.Price, tickSize) {
		return nil, fmt.Errorf("price (%f), min: %s - max: %f", args.Price, tickSize, 1.0-parseFloat(string(tickSize)))
	}

	negRisk := false
	if options != nil && options.NegRisk != nil {
		negRisk = *options.NegRisk
	} else {
		negRisk, err = c.GetNegRisk(args.TokenID)
		if err != nil {
			return nil, err
		}
	}

	feeRate, err := c.resolveFeeRate(args.TokenID, args.FeeRateBPS)
	if err != nil {
		return nil, err
	}
	args.FeeRateBPS = feeRate

	createOptions := CreateOrderOptions{
		TickSize: tickSize,
		NegRisk:  negRisk,
	}

	return c.builder.CreateOrder(args, createOptions)
}

// CreateMarketOrder creates and signs a market order
func (c *ClobClient) CreateMarketOrder(args MarketOrderArgs, options *PartialCreateOrderOptions) (*SignedOrder, error) {
	if err := c.assertLevel1Auth(); err != nil {
		return nil, err
	}

	tickSize, err := c.resolveTickSize(args.TokenID, getTickSizeOption(options))
	if err != nil {
		return nil, err
	}

	if args.Price <= 0 {
		args.Price, err = c.CalculateMarketPrice(args.TokenID, string(args.Side), args.Amount, args.OrderType)
		if err != nil {
			return nil, err
		}
	}

	if !PriceValid(args.Price, tickSize) {
		return nil, fmt.Errorf("price (%f), min: %s - max: %f", args.Price, tickSize, 1.0-parseFloat(string(tickSize)))
	}

	negRisk := false
	if options != nil && options.NegRisk != nil {
		negRisk = *options.NegRisk
	} else {
		negRisk, err = c.GetNegRisk(args.TokenID)
		if err != nil {
			return nil, err
		}
	}

	feeRate, err := c.resolveFeeRate(args.TokenID, args.FeeRateBPS)
	if err != nil {
		return nil, err
	}
	args.FeeRateBPS = feeRate

	createOptions := CreateOrderOptions{
		TickSize: tickSize,
		NegRisk:  negRisk,
	}

	return c.builder.CreateMarketOrder(args, createOptions)
}

// PostOrders posts orders
func (c *ClobClient) PostOrders(args []PostOrdersArgs) (map[string]interface{}, error) {
	if err := c.assertLevel2Auth(); err != nil {
		return nil, err
	}

	body := make([]map[string]interface{}, len(args))
	for i, arg := range args {
		body[i] = OrderToJSON(arg.Order, c.creds.APIKey, arg.OrderType)
	}
	serialized := toJSONString(body)

	reqArgs := RequestArgs{
		Method:         "POST",
		RequestPath:    PostOrders,
		Body:           body,
		SerializedBody: serialized,
	}
	h, err := CreateLevel2Headers(c.signer.PrivateKey(), c.signer.Address(), c.chainID, *c.creds, reqArgs)
	if err != nil {
		return nil, err
	}

	// Builder auth check
	if c.canBuilderAuth() {
		builderHeaders := c.generateBuilderHeaders(reqArgs, h)
		if builderHeaders != nil {
			data, err := c.httpClient.Post(c.host+PostOrders, builderHeaders, serialized)
			if err != nil {
				return nil, err
			}
			return UnwrapJSONResponse(data)
		}
	}

	data, err := c.httpClient.Post(c.host+PostOrders, h, serialized)
	if err != nil {
		return nil, err
	}
	return UnwrapJSONResponse(data)
}

// PostOrder posts an order
func (c *ClobClient) PostOrder(order SignedOrder, orderType OrderType) (map[string]interface{}, error) {
	if err := c.assertLevel2Auth(); err != nil {
		return nil, err
	}

	body := OrderToJSON(order, c.creds.APIKey, orderType)
	serialized := toJSONString(body)

	reqArgs := RequestArgs{
		Method:         "POST",
		RequestPath:    PostOrder,
		Body:           body,
		SerializedBody: serialized,
	}
	h, err := CreateLevel2Headers(c.signer.PrivateKey(), c.signer.Address(), c.chainID, *c.creds, reqArgs)
	if err != nil {
		return nil, err
	}

	// Builder auth check
	if c.canBuilderAuth() {
		builderHeaders := c.generateBuilderHeaders(reqArgs, h)
		if builderHeaders != nil {
			data, err := c.httpClient.Post(c.host+PostOrder, builderHeaders, serialized)
			if err != nil {
				return nil, err
			}
			return UnwrapJSONResponse(data)
		}
	}

	data, err := c.httpClient.Post(c.host+PostOrder, h, serialized)
	if err != nil {
		return nil, err
	}
	return UnwrapJSONResponse(data)
}

// CreateAndPostOrder creates and posts an order
func (c *ClobClient) CreateAndPostOrder(args OrderArgs, options *PartialCreateOrderOptions) (map[string]interface{}, error) {
	order, err := c.CreateOrder(args, options)
	if err != nil {
		return nil, err
	}
	return c.PostOrder(*order, OrderTypeGTC)
}

// Cancel cancels an order
func (c *ClobClient) Cancel(orderID string) (map[string]interface{}, error) {
	if err := c.assertLevel2Auth(); err != nil {
		return nil, err
	}

	body := map[string]string{"orderID": orderID}
	serialized := toJSONString(body)

	reqArgs := RequestArgs{
		Method:         "DELETE",
		RequestPath:    Cancel,
		Body:           body,
		SerializedBody: serialized,
	}
	h, err := CreateLevel2Headers(c.signer.PrivateKey(), c.signer.Address(), c.chainID, *c.creds, reqArgs)
	if err != nil {
		return nil, err
	}

	data, err := c.httpClient.Delete(c.host+Cancel, h, serialized)
	if err != nil {
		return nil, err
	}
	return UnwrapJSONResponse(data)
}

// CancelOrders cancels orders
func (c *ClobClient) CancelOrders(orderIDs []string) (map[string]interface{}, error) {
	if err := c.assertLevel2Auth(); err != nil {
		return nil, err
	}

	serialized := toJSONString(orderIDs)

	reqArgs := RequestArgs{
		Method:         "DELETE",
		RequestPath:    CancelOrders,
		Body:           orderIDs,
		SerializedBody: serialized,
	}
	h, err := CreateLevel2Headers(c.signer.PrivateKey(), c.signer.Address(), c.chainID, *c.creds, reqArgs)
	if err != nil {
		return nil, err
	}

	data, err := c.httpClient.Delete(c.host+CancelOrders, h, serialized)
	if err != nil {
		return nil, err
	}
	return UnwrapJSONResponse(data)
}

// CancelAll cancels all orders
func (c *ClobClient) CancelAll() (map[string]interface{}, error) {
	if err := c.assertLevel2Auth(); err != nil {
		return nil, err
	}

	reqArgs := RequestArgs{
		Method:      "DELETE",
		RequestPath: CancelAll,
	}
	h, err := CreateLevel2Headers(c.signer.PrivateKey(), c.signer.Address(), c.chainID, *c.creds, reqArgs)
	if err != nil {
		return nil, err
	}

	data, err := c.httpClient.Delete(c.host+CancelAll, h, nil)
	if err != nil {
		return nil, err
	}
	return UnwrapJSONResponse(data)
}

// CancelMarketOrders cancels orders for a market
func (c *ClobClient) CancelMarketOrders(market, assetID string) (map[string]interface{}, error) {
	if err := c.assertLevel2Auth(); err != nil {
		return nil, err
	}

	body := map[string]string{"market": market, "asset_id": assetID}
	serialized := toJSONString(body)

	reqArgs := RequestArgs{
		Method:         "DELETE",
		RequestPath:    CancelMarketOrders,
		Body:           body,
		SerializedBody: serialized,
	}
	h, err := CreateLevel2Headers(c.signer.PrivateKey(), c.signer.Address(), c.chainID, *c.creds, reqArgs)
	if err != nil {
		return nil, err
	}

	data, err := c.httpClient.Delete(c.host+CancelMarketOrders, h, serialized)
	if err != nil {
		return nil, err
	}
	return UnwrapJSONResponse(data)
}

// GetOrders gets orders with pagination
func (c *ClobClient) GetOrders(params *OpenOrderParams, nextCursor string) ([]interface{}, error) {
	if err := c.assertLevel2Auth(); err != nil {
		return nil, err
	}

	reqArgs := RequestArgs{
		Method:      "GET",
		RequestPath: Orders,
	}
	h, err := CreateLevel2Headers(c.signer.PrivateKey(), c.signer.Address(), c.chainID, *c.creds, reqArgs)
	if err != nil {
		return nil, err
	}

	results := make([]interface{}, 0)
	cursor := nextCursor
	if cursor == "" {
		cursor = "MA=="
	}

	for cursor != EndCursor {
		url := AddOpenOrdersQueryParams(c.host+Orders, params, cursor)
		data, err := c.httpClient.Get(url, h, nil)
		if err != nil {
			return nil, err
		}

		var response struct {
			NextCursor string        `json:"next_cursor"`
			Data       []interface{} `json:"data"`
		}
		if err := json.Unmarshal(data, &response); err != nil {
			return nil, fmt.Errorf("failed to parse response: %w", err)
		}

		cursor = response.NextCursor
		results = append(results, response.Data...)
	}

	return results, nil
}

// GetOrderBook gets the order book for a token
func (c *ClobClient) GetOrderBook(tokenID string) (*OrderBookSummary, error) {
	url := fmt.Sprintf("%s%s?token_id=%s", c.host, GetOrderBook, tokenID)
	data, err := c.httpClient.Get(url, nil, nil)
	if err != nil {
		return nil, err
	}

	var raw map[string]interface{}
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return ParseRawOrderbookSummary(raw)
}

// GetOrderBooks gets order books for multiple tokens
func (c *ClobClient) GetOrderBooks(params []BookParams) ([]*OrderBookSummary, error) {
	body := make([]map[string]string, len(params))
	for i, p := range params {
		body[i] = map[string]string{"token_id": p.TokenID}
	}
	data, err := c.httpClient.Post(c.host+GetOrderBooks, nil, body)
	if err != nil {
		return nil, err
	}

	var raw []map[string]interface{}
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	summaries := make([]*OrderBookSummary, len(raw))
	for i, r := range raw {
		summary, err := ParseRawOrderbookSummary(r)
		if err != nil {
			return nil, err
		}
		summaries[i] = summary
	}

	return summaries, nil
}

// GetOrderBookHash generates a hash for the orderbook
func (c *ClobClient) GetOrderBookHash(orderbook *OrderBookSummary) (string, error) {
	return GenerateOrderbookSummaryHash(orderbook)
}

// GetOrder gets an order by ID
func (c *ClobClient) GetOrder(orderID string) (map[string]interface{}, error) {
	if err := c.assertLevel2Auth(); err != nil {
		return nil, err
	}

	endpoint := GetOrder + orderID
	reqArgs := RequestArgs{
		Method:      "GET",
		RequestPath: endpoint,
	}
	h, err := CreateLevel2Headers(c.signer.PrivateKey(), c.signer.Address(), c.chainID, *c.creds, reqArgs)
	if err != nil {
		return nil, err
	}

	data, err := c.httpClient.Get(c.host+endpoint, h, nil)
	if err != nil {
		return nil, err
	}
	return UnwrapJSONResponse(data)
}

// GetTrades gets trades with pagination
func (c *ClobClient) GetTrades(params *TradeParams, nextCursor string) ([]interface{}, error) {
	if err := c.assertLevel2Auth(); err != nil {
		return nil, err
	}

	reqArgs := RequestArgs{
		Method:      "GET",
		RequestPath: Trades,
	}
	h, err := CreateLevel2Headers(c.signer.PrivateKey(), c.signer.Address(), c.chainID, *c.creds, reqArgs)
	if err != nil {
		return nil, err
	}

	results := make([]interface{}, 0)
	cursor := nextCursor
	if cursor == "" {
		cursor = "MA=="
	}

	for cursor != EndCursor {
		url := AddTradeQueryParams(c.host+Trades, params, cursor)
		data, err := c.httpClient.Get(url, h, nil)
		if err != nil {
			return nil, err
		}

		var response struct {
			NextCursor string        `json:"next_cursor"`
			Data       []interface{} `json:"data"`
		}
		if err := json.Unmarshal(data, &response); err != nil {
			return nil, fmt.Errorf("failed to parse response: %w", err)
		}

		cursor = response.NextCursor
		results = append(results, response.Data...)
	}

	return results, nil
}

// GetLastTradePrice gets the last trade price for a token
func (c *ClobClient) GetLastTradePrice(tokenID string) (map[string]interface{}, error) {
	url := fmt.Sprintf("%s%s?token_id=%s", c.host, GetLastTradePrice, tokenID)
	data, err := c.httpClient.Get(url, nil, nil)
	if err != nil {
		return nil, err
	}
	return UnwrapJSONResponse(data)
}

// GetLastTradesPrices gets last trade prices for multiple tokens
func (c *ClobClient) GetLastTradesPrices(params []BookParams) (map[string]interface{}, error) {
	body := make([]map[string]string, len(params))
	for i, p := range params {
		body[i] = map[string]string{"token_id": p.TokenID}
	}
	data, err := c.httpClient.Post(c.host+GetLastTradesPrices, nil, body)
	if err != nil {
		return nil, err
	}
	return UnwrapJSONResponse(data)
}

// assertLevel1Auth checks if Level 1 auth is available
func (c *ClobClient) assertLevel1Auth() error {
	if c.mode < Level1 {
		return NewPolyException(L1AuthUnavailable)
	}
	return nil
}

// assertLevel2Auth checks if Level 2 auth is available
func (c *ClobClient) assertLevel2Auth() error {
	if c.mode < Level2 {
		return NewPolyException(L2AuthUnavailable)
	}
	return nil
}

// assertBuilderAuth checks if Builder auth is available
func (c *ClobClient) assertBuilderAuth() error {
	if !c.canBuilderAuth() {
		return NewPolyException(BuilderAuthUnavailable)
	}
	return nil
}

// canBuilderAuth checks if builder auth is available
func (c *ClobClient) canBuilderAuth() bool {
	// TODO: implement builder config check
	return c.builderConfig != nil
}

// generateBuilderHeaders generates builder headers
func (c *ClobClient) generateBuilderHeaders(args RequestArgs, l2Headers map[string]string) map[string]string {
	// TODO: implement builder header generation
	return nil
}

// GetNotifications gets notifications
func (c *ClobClient) GetNotifications() (map[string]interface{}, error) {
	if err := c.assertLevel2Auth(); err != nil {
		return nil, err
	}

	reqArgs := RequestArgs{
		Method:      "GET",
		RequestPath: GetNotifications,
	}
	h, err := CreateLevel2Headers(c.signer.PrivateKey(), c.signer.Address(), c.chainID, *c.creds, reqArgs)
	if err != nil {
		return nil, err
	}

	url := fmt.Sprintf("%s%s?signature_type=%d", c.host, GetNotifications, c.builder.SigType())
	data, err := c.httpClient.Get(url, h, nil)
	if err != nil {
		return nil, err
	}
	return UnwrapJSONResponse(data)
}

// DropNotifications drops notifications
func (c *ClobClient) DropNotifications(params *DropNotificationParams) (map[string]interface{}, error) {
	if err := c.assertLevel2Auth(); err != nil {
		return nil, err
	}

	reqArgs := RequestArgs{
		Method:      "DELETE",
		RequestPath: DropNotifications,
	}
	h, err := CreateLevel2Headers(c.signer.PrivateKey(), c.signer.Address(), c.chainID, *c.creds, reqArgs)
	if err != nil {
		return nil, err
	}

	url := AddDropNotificationsQueryParams(c.host+DropNotifications, params)
	data, err := c.httpClient.Delete(url, h, nil)
	if err != nil {
		return nil, err
	}
	return UnwrapJSONResponse(data)
}

// GetBalanceAllowance gets balance and allowance
func (c *ClobClient) GetBalanceAllowance(params *BalanceAllowanceParams) (map[string]interface{}, error) {
	if err := c.assertLevel2Auth(); err != nil {
		return nil, err
	}

	reqArgs := RequestArgs{
		Method:      "GET",
		RequestPath: GetBalanceAllowance,
	}
	h, err := CreateLevel2Headers(c.signer.PrivateKey(), c.signer.Address(), c.chainID, *c.creds, reqArgs)
	if err != nil {
		return nil, err
	}

	if params.SignatureType == -1 {
		params.SignatureType = int(c.builder.SigType())
	}

	url := AddBalanceAllowanceQueryParams(c.host+GetBalanceAllowance, params)
	data, err := c.httpClient.Get(url, h, nil)
	if err != nil {
		return nil, err
	}
	return UnwrapJSONResponse(data)
}

// UpdateBalanceAllowance updates balance and allowance
func (c *ClobClient) UpdateBalanceAllowance(params *BalanceAllowanceParams) (map[string]interface{}, error) {
	if err := c.assertLevel2Auth(); err != nil {
		return nil, err
	}

	reqArgs := RequestArgs{
		Method:      "GET",
		RequestPath: UpdateBalanceAllowance,
	}
	h, err := CreateLevel2Headers(c.signer.PrivateKey(), c.signer.Address(), c.chainID, *c.creds, reqArgs)
	if err != nil {
		return nil, err
	}

	if params.SignatureType == -1 {
		params.SignatureType = int(c.builder.SigType())
	}

	url := AddBalanceAllowanceQueryParams(c.host+UpdateBalanceAllowance, params)
	data, err := c.httpClient.Get(url, h, nil)
	if err != nil {
		return nil, err
	}
	return UnwrapJSONResponse(data)
}

// IsOrderScoring checks if an order is scoring
func (c *ClobClient) IsOrderScoring(params OrderScoringParams) (map[string]interface{}, error) {
	if err := c.assertLevel2Auth(); err != nil {
		return nil, err
	}

	reqArgs := RequestArgs{
		Method:      "GET",
		RequestPath: IsOrderScoring,
	}
	h, err := CreateLevel2Headers(c.signer.PrivateKey(), c.signer.Address(), c.chainID, *c.creds, reqArgs)
	if err != nil {
		return nil, err
	}

	url := AddOrderScoringQueryParams(c.host+IsOrderScoring, &params)
	data, err := c.httpClient.Get(url, h, nil)
	if err != nil {
		return nil, err
	}
	return UnwrapJSONResponse(data)
}

// AreOrdersScoring checks if orders are scoring
func (c *ClobClient) AreOrdersScoring(params OrdersScoringParams) (map[string]interface{}, error) {
	if err := c.assertLevel2Auth(); err != nil {
		return nil, err
	}

	serialized := toJSONString(params.OrderIDs)

	reqArgs := RequestArgs{
		Method:         "POST",
		RequestPath:    AreOrdersScoring,
		Body:           params.OrderIDs,
		SerializedBody: serialized,
	}
	h, err := CreateLevel2Headers(c.signer.PrivateKey(), c.signer.Address(), c.chainID, *c.creds, reqArgs)
	if err != nil {
		return nil, err
	}

	data, err := c.httpClient.Post(c.host+AreOrdersScoring, h, serialized)
	if err != nil {
		return nil, err
	}
	return UnwrapJSONResponse(data)
}

// GetSamplingMarkets gets sampling markets
func (c *ClobClient) GetSamplingMarkets(nextCursor string) (map[string]interface{}, error) {
	url := fmt.Sprintf("%s%s?next_cursor=%s", c.host, GetSamplingMarkets, nextCursor)
	data, err := c.httpClient.Get(url, nil, nil)
	if err != nil {
		return nil, err
	}
	return UnwrapJSONResponse(data)
}

// GetSamplingSimplifiedMarkets gets sampling simplified markets
func (c *ClobClient) GetSamplingSimplifiedMarkets(nextCursor string) (map[string]interface{}, error) {
	url := fmt.Sprintf("%s%s?next_cursor=%s", c.host, GetSamplingSimplifiedMarkets, nextCursor)
	data, err := c.httpClient.Get(url, nil, nil)
	if err != nil {
		return nil, err
	}
	return UnwrapJSONResponse(data)
}

// GetMarkets gets markets
func (c *ClobClient) GetMarkets(nextCursor string) (map[string]interface{}, error) {
	url := fmt.Sprintf("%s%s?next_cursor=%s", c.host, GetMarkets, nextCursor)
	data, err := c.httpClient.Get(url, nil, nil)
	if err != nil {
		return nil, err
	}
	return UnwrapJSONResponse(data)
}

// GetSimplifiedMarkets gets simplified markets
func (c *ClobClient) GetSimplifiedMarkets(nextCursor string) (map[string]interface{}, error) {
	url := fmt.Sprintf("%s%s?next_cursor=%s", c.host, GetSimplifiedMarkets, nextCursor)
	data, err := c.httpClient.Get(url, nil, nil)
	if err != nil {
		return nil, err
	}
	return UnwrapJSONResponse(data)
}

// GetMarket gets a market by condition ID
func (c *ClobClient) GetMarket(conditionID string) (map[string]interface{}, error) {
	url := c.host + GetMarket + conditionID
	data, err := c.httpClient.Get(url, nil, nil)
	if err != nil {
		return nil, err
	}
	return UnwrapJSONResponse(data)
}

// GetMarketTradesEvents gets market trades events
func (c *ClobClient) GetMarketTradesEvents(conditionID string) (map[string]interface{}, error) {
	url := c.host + GetMarketTradesEvents + conditionID
	data, err := c.httpClient.Get(url, nil, nil)
	if err != nil {
		return nil, err
	}
	return UnwrapJSONResponse(data)
}

// CalculateMarketPrice calculates the market price based on orderbook
func (c *ClobClient) CalculateMarketPrice(tokenID, side string, amount float64, orderType OrderType) (float64, error) {
	book, err := c.GetOrderBook(tokenID)
	if err != nil {
		return 0, err
	}

	if side == "BUY" {
		if len(book.Asks) == 0 {
			return 0, fmt.Errorf("no match")
		}
		return c.builder.CalculateBuyMarketPrice(book.Asks, amount, orderType)
	}

	if len(book.Bids) == 0 {
		return 0, fmt.Errorf("no match")
	}
	return c.builder.CalculateSellMarketPrice(book.Bids, amount, orderType)
}

// Rfq returns the RFQ client
func (c *ClobClient) Rfq() *RfqClient {
	return &RfqClient{
		host:       c.host,
		chainID:    c.chainID,
		signer:     c.signer,
		creds:      c.creds,
		builder:    c.builder,
		httpClient: c.httpClient,
		logger:     c.logger,
	}
}

// rfqClientInternal is the internal RFQ client type
type rfqClientInternal = RfqClient

// newRfqClientInternal creates a new internal RFQ client
func newRfqClientInternal(host string, chainID int, signer *Signer, creds *ApiCreds, builder *OrderBuilder) *RfqClient {
	return &RfqClient{
		host:       host,
		chainID:    chainID,
		signer:     signer,
		creds:      creds,
		builder:    builder,
		httpClient: newHttpClient(),
		logger:     log.Default(),
	}
}

// toJSONString converts a value to a compact JSON string
func toJSONString(v interface{}) string {
	data, _ := json.Marshal(v)
	return string(data)
}
