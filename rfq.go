package polymarket

import (
	"fmt"
	"log"
	"strconv"
)

const (
	// CollateralTokenDecimals is the number of decimals for USDC
	CollateralTokenDecimals = 6
)

// RfqClient represents the RFQ client
type RfqClient struct {
	host       string
	chainID    int
	signer     *Signer
	creds      *ApiCreds
	builder    *OrderBuilder
	httpClient *httpClient
	logger     *log.Logger
}

// NewRfqClient creates a new RFQ client
func NewRfqClient(host string, chainID int, signer *Signer, creds *ApiCreds, builder *OrderBuilder) *RfqClient {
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

// ensureL2Auth verifies L2 authentication is available
func (r *RfqClient) ensureL2Auth() error {
	if r.signer == nil || r.creds == nil {
		return NewPolyException(L2AuthUnavailable)
	}
	return nil
}

// getL2Headers creates L2 authentication headers
func (r *RfqClient) getL2Headers(method, endpoint string, body interface{}, serializedBody string) (map[string]string, error) {
	return CreateLevel2Headers(
		r.signer.PrivateKey(),
		r.signer.Address(),
		r.chainID,
		*r.creds,
		RequestArgs{
			Method:         method,
			RequestPath:    endpoint,
			Body:           body,
			SerializedBody: serializedBody,
		},
	)
}

// buildURL builds a full URL from an endpoint
func (r *RfqClient) buildURL(endpoint string) string {
	return r.host + endpoint
}

// resolveTickSize resolves the tick size for a token (TODO: implement properly)
func (r *RfqClient) resolveTickSize(tokenID string, tickSize *TickSize) (TickSize, error) {
	// TODO: Call API to get tick size
	return TickSize001, nil
}

// getTickSizeOption extracts the tick size from options or returns nil
func getTickSizeOptionRfq(options *PartialCreateOrderOptions) *TickSize {
	if options == nil || options.TickSize == nil {
		return nil
	}
	return options.TickSize
}

// CreateRfqRequest creates and posts an RFQ request
func (r *RfqClient) CreateRfqRequest(userRequest RfqUserRequest, options *PartialCreateOrderOptions) (map[string]interface{}, error) {
	tokenID := userRequest.TokenID
	price := userRequest.Price
	side := userRequest.Side
	size := userRequest.Size

	// Resolve tick size
	tickSize, err := r.resolveTickSize(tokenID, getTickSizeOptionRfq(options))
	if err != nil {
		return nil, err
	}

	// Get rounding configuration
	roundConfig := GetRoundingConfig(tickSize)

	// Round price and size
	roundedPrice := RoundNormal(price, roundConfig.Price)
	roundedSize := RoundDown(size, roundConfig.Size)

	// Format with correct decimal places
	priceDecimals := roundConfig.Price
	sizeDecimals := roundConfig.Size
	amountDecimals := roundConfig.Amount

	roundedPriceStr := fmt.Sprintf("%.*f", priceDecimals, roundedPrice)
	roundedSizeStr := fmt.Sprintf("%.*f", sizeDecimals, roundedSize)

	// Parse back to numbers for calculation
	sizeNum, _ := strconv.ParseFloat(roundedSizeStr, 64)
	priceNum, _ := strconv.ParseFloat(roundedPriceStr, 64)

	// Get signature type from parent's order builder
	userType := r.builder.SigType()

	// Calculate amounts based on side
	var amountIn, amountOut int
	var assetIn, assetOut string

	if side == "BUY" {
		// Buying tokens: pay USDC, receive tokens
		amountIn, _ = ParseUnits(roundedSizeStr, CollateralTokenDecimals)

		usdcAmount := sizeNum * priceNum
		usdcAmountStr := fmt.Sprintf("%.*f", amountDecimals, usdcAmount)
		amountOut, _ = ParseUnits(usdcAmountStr, CollateralTokenDecimals)

		assetIn = tokenID
		assetOut = "0" // USDC
	} else {
		// Selling tokens: pay tokens, receive USDC
		usdcAmount := sizeNum * priceNum
		usdcAmountStr := fmt.Sprintf("%.*f", amountDecimals, usdcAmount)
		amountIn, _ = ParseUnits(usdcAmountStr, CollateralTokenDecimals)

		amountOut, _ = ParseUnits(roundedSizeStr, CollateralTokenDecimals)

		assetIn = "0"  // USDC
		assetOut = tokenID
	}

	// Post to server
	body := map[string]interface{}{
		"assetIn":   assetIn,
		"assetOut":  assetOut,
		"amountIn":  fmt.Sprintf("%d", amountIn),
		"amountOut": fmt.Sprintf("%d", amountOut),
		"userType":  int(userType),
	}
	serialized := toJSONString(body)

	if err := r.ensureL2Auth(); err != nil {
		return nil, err
	}

	h, err := r.getL2Headers("POST", CreateRfqRequest, body, serialized)
	if err != nil {
		return nil, err
	}

	data, err := r.httpClient.Post(r.buildURL(CreateRfqRequest), h, serialized)
	if err != nil {
		return nil, err
	}

	return UnwrapJSONResponse(data)
}

// CancelRfqRequest cancels an RFQ request
func (r *RfqClient) CancelRfqRequest(params CancelRfqRequestParams) (map[string]interface{}, error) {
	body := map[string]string{"requestId": params.RequestID}
	serialized := toJSONString(body)

	if err := r.ensureL2Auth(); err != nil {
		return nil, err
	}

	h, err := r.getL2Headers("DELETE", CancelRfqRequest, body, serialized)
	if err != nil {
		return nil, err
	}

	data, err := r.httpClient.Delete(r.buildURL(CancelRfqRequest), h, serialized)
	if err != nil {
		return nil, err
	}

	return UnwrapJSONResponse(data)
}

// GetRfqRequests gets RFQ requests with optional filtering
func (r *RfqClient) GetRfqRequests(params *GetRfqRequestsParams) (map[string]interface{}, error) {
	if err := r.ensureL2Auth(); err != nil {
		return nil, err
	}

	h, err := r.getL2Headers("GET", GetRfqRequests, nil, "")
	if err != nil {
		return nil, err
	}

	url := r.buildURL(GetRfqRequests)
	if params != nil {
		queryParams := parseRfqRequestsParams(params)
		if queryParams != "" {
			url = fmt.Sprintf("%s?%s", url, queryParams)
		}
	}

	data, err := r.httpClient.Get(url, h, nil)
	if err != nil {
		return nil, err
	}

	return UnwrapJSONResponse(data)
}

// parseRfqRequestsParams converts GetRfqRequestsParams to query string
func parseRfqRequestsParams(params *GetRfqRequestsParams) string {
	if params == nil {
		return ""
	}

	parts := []string{}

	if params.UserAddress != "" {
		parts = append(parts, fmt.Sprintf("userAddress=%s", params.UserAddress))
	}
	if params.State != "" {
		parts = append(parts, fmt.Sprintf("state=%s", params.State))
	}
	if params.SortBy != "" {
		parts = append(parts, fmt.Sprintf("sortBy=%s", params.SortBy))
	}
	if params.SortDir != "" {
		parts = append(parts, fmt.Sprintf("sortDir=%s", params.SortDir))
	}
	if params.Offset != "" {
		parts = append(parts, fmt.Sprintf("offset=%s", params.Offset))
	}
	if params.SizeMin != nil {
		parts = append(parts, fmt.Sprintf("sizeMin=%f", *params.SizeMin))
	}
	if params.SizeMax != nil {
		parts = append(parts, fmt.Sprintf("sizeMax=%f", *params.SizeMax))
	}
	if params.SizeUSDCMin != nil {
		parts = append(parts, fmt.Sprintf("sizeUsdcMin=%f", *params.SizeUSDCMin))
	}
	if params.SizeUSDCMax != nil {
		parts = append(parts, fmt.Sprintf("sizeUsdcMax=%f", *params.SizeUSDCMax))
	}
	if params.PriceMin != nil {
		parts = append(parts, fmt.Sprintf("priceMin=%f", *params.PriceMin))
	}
	if params.PriceMax != nil {
		parts = append(parts, fmt.Sprintf("priceMax=%f", *params.PriceMax))
	}
	if params.Limit != nil {
		parts = append(parts, fmt.Sprintf("limit=%d", *params.Limit))
	}
	if len(params.RequestIDs) > 0 {
		parts = append(parts, fmt.Sprintf("requestIds=%s", joinStrings(params.RequestIDs, ",")))
	}
	if len(params.States) > 0 {
		parts = append(parts, fmt.Sprintf("states=%s", joinStrings(params.States, ",")))
	}
	if len(params.Markets) > 0 {
		parts = append(parts, fmt.Sprintf("markets=%s", joinStrings(params.Markets, ",")))
	}

	return joinStrings(parts, "&")
}

// joinStrings joins a slice of strings with a separator
func joinStrings(strs []string, sep string) string {
	if len(strs) == 0 {
		return ""
	}
	result := strs[0]
	for i := 1; i < len(strs); i++ {
		result += sep + strs[i]
	}
	return result
}

// CreateRfqQuote creates and posts an RFQ quote
func (r *RfqClient) CreateRfqQuote(userQuote RfqUserQuote, options *PartialCreateOrderOptions) (map[string]interface{}, error) {
	requestID := userQuote.RequestID
	tokenID := userQuote.TokenID
	price := userQuote.Price
	side := userQuote.Side
	size := userQuote.Size

	// Resolve tick size
	tickSize, err := r.resolveTickSize(tokenID, getTickSizeOptionRfq(options))
	if err != nil {
		return nil, err
	}

	// Get rounding configuration
	roundConfig := GetRoundingConfig(tickSize)

	// Round price and size
	roundedPrice := RoundNormal(price, roundConfig.Price)
	roundedSize := RoundDown(size, roundConfig.Size)

	// Format with correct decimal places
	priceDecimals := roundConfig.Price
	sizeDecimals := roundConfig.Size
	amountDecimals := roundConfig.Amount

	roundedPriceStr := fmt.Sprintf("%.*f", priceDecimals, roundedPrice)
	roundedSizeStr := fmt.Sprintf("%.*f", sizeDecimals, roundedSize)

	// Parse back to numbers for calculation
	sizeNum, _ := strconv.ParseFloat(roundedSizeStr, 64)
	priceNum, _ := strconv.ParseFloat(roundedPriceStr, 64)

	// Get signature type from parent's order builder
	userType := r.builder.SigType()

	// Calculate amounts based on side
	var amountIn, amountOut int
	var assetIn, assetOut string

	if side == "BUY" {
		// Buying tokens: pay USDC, receive tokens
		amountIn, _ = ParseUnits(roundedSizeStr, CollateralTokenDecimals)

		usdcAmount := sizeNum * priceNum
		usdcAmountStr := fmt.Sprintf("%.*f", amountDecimals, usdcAmount)
		amountOut, _ = ParseUnits(usdcAmountStr, CollateralTokenDecimals)

		assetIn = tokenID
		assetOut = "0" // USDC
	} else {
		// Selling tokens: pay tokens, receive USDC
		usdcAmount := sizeNum * priceNum
		usdcAmountStr := fmt.Sprintf("%.*f", amountDecimals, usdcAmount)
		amountIn, _ = ParseUnits(usdcAmountStr, CollateralTokenDecimals)

		amountOut, _ = ParseUnits(roundedSizeStr, CollateralTokenDecimals)

		assetIn = "0"  // USDC
		assetOut = tokenID
	}

	// Post to server
	body := map[string]interface{}{
		"requestId": requestID,
		"assetIn":   assetIn,
		"assetOut":  assetOut,
		"amountIn":  fmt.Sprintf("%d", amountIn),
		"amountOut": fmt.Sprintf("%d", amountOut),
		"userType":  int(userType),
	}
	serialized := toJSONString(body)

	if err := r.ensureL2Auth(); err != nil {
		return nil, err
	}

	h, err := r.getL2Headers("POST", CreateRfqQuote, body, serialized)
	if err != nil {
		return nil, err
	}

	data, err := r.httpClient.Post(r.buildURL(CreateRfqQuote), h, serialized)
	if err != nil {
		return nil, err
	}

	return UnwrapJSONResponse(data)
}

// GetRfqQuotes gets RFQ quotes with optional filtering
func (r *RfqClient) GetRfqQuotes(params *GetRfqQuotesParams) (map[string]interface{}, error) {
	if err := r.ensureL2Auth(); err != nil {
		return nil, err
	}

	h, err := r.getL2Headers("GET", GetRfqQuotes, nil, "")
	if err != nil {
		return nil, err
	}

	url := r.buildURL(GetRfqQuotes)
	if params != nil {
		queryParams := parseRfqQuotesParams(params)
		if queryParams != "" {
			url = fmt.Sprintf("%s?%s", url, queryParams)
		}
	}

	data, err := r.httpClient.Get(url, h, nil)
	if err != nil {
		return nil, err
	}

	return UnwrapJSONResponse(data)
}

// parseRfqQuotesParams converts GetRfqQuotesParams to query string
func parseRfqQuotesParams(params *GetRfqQuotesParams) string {
	if params == nil {
		return ""
	}

	parts := []string{}

	if params.UserAddress != "" {
		parts = append(parts, fmt.Sprintf("userAddress=%s", params.UserAddress))
	}
	if params.State != "" {
		parts = append(parts, fmt.Sprintf("state=%s", params.State))
	}
	if params.SortBy != "" {
		parts = append(parts, fmt.Sprintf("sortBy=%s", params.SortBy))
	}
	if params.SortDir != "" {
		parts = append(parts, fmt.Sprintf("sortDir=%s", params.SortDir))
	}
	if params.Offset != "" {
		parts = append(parts, fmt.Sprintf("offset=%s", params.Offset))
	}
	if params.SizeMin != nil {
		parts = append(parts, fmt.Sprintf("sizeMin=%f", *params.SizeMin))
	}
	if params.SizeMax != nil {
		parts = append(parts, fmt.Sprintf("sizeMax=%f", *params.SizeMax))
	}
	if params.SizeUSDCMin != nil {
		parts = append(parts, fmt.Sprintf("sizeUsdcMin=%f", *params.SizeUSDCMin))
	}
	if params.SizeUSDCMax != nil {
		parts = append(parts, fmt.Sprintf("sizeUsdcMax=%f", *params.SizeUSDCMax))
	}
	if params.PriceMin != nil {
		parts = append(parts, fmt.Sprintf("priceMin=%f", *params.PriceMin))
	}
	if params.PriceMax != nil {
		parts = append(parts, fmt.Sprintf("priceMax=%f", *params.PriceMax))
	}
	if params.Limit != nil {
		parts = append(parts, fmt.Sprintf("limit=%d", *params.Limit))
	}
	if len(params.QuoteIDs) > 0 {
		parts = append(parts, fmt.Sprintf("quoteIds=%s", joinStrings(params.QuoteIDs, ",")))
	}
	if len(params.RequestIDs) > 0 {
		parts = append(parts, fmt.Sprintf("requestIds=%s", joinStrings(params.RequestIDs, ",")))
	}
	if len(params.States) > 0 {
		parts = append(parts, fmt.Sprintf("states=%s", joinStrings(params.States, ",")))
	}
	if len(params.Markets) > 0 {
		parts = append(parts, fmt.Sprintf("markets=%s", joinStrings(params.Markets, ",")))
	}

	return joinStrings(parts, "&")
}

// GetRfqBestQuote gets the best quote for an RFQ request
func (r *RfqClient) GetRfqBestQuote(params *GetRfqBestQuoteParams) (map[string]interface{}, error) {
	if err := r.ensureL2Auth(); err != nil {
		return nil, err
	}

	h, err := r.getL2Headers("GET", GetRfqBestQuote, nil, "")
	if err != nil {
		return nil, err
	}

	url := r.buildURL(GetRfqBestQuote)
	if params != nil && params.RequestID != "" {
		url = fmt.Sprintf("%s?requestId=%s", url, params.RequestID)
	}

	data, err := r.httpClient.Get(url, h, nil)
	if err != nil {
		return nil, err
	}

	return UnwrapJSONResponse(data)
}

// CancelRfqQuote cancels an RFQ quote
func (r *RfqClient) CancelRfqQuote(params CancelRfqQuoteParams) (map[string]interface{}, error) {
	body := map[string]string{"quoteId": params.QuoteID}
	serialized := toJSONString(body)

	if err := r.ensureL2Auth(); err != nil {
		return nil, err
	}

	h, err := r.getL2Headers("DELETE", CancelRfqQuote, body, serialized)
	if err != nil {
		return nil, err
	}

	data, err := r.httpClient.Delete(r.buildURL(CancelRfqQuote), h, serialized)
	if err != nil {
		return nil, err
	}

	return UnwrapJSONResponse(data)
}

// AcceptRfqQuote accepts an RFQ quote (requester side)
func (r *RfqClient) AcceptRfqQuote(params AcceptQuoteParams) (map[string]interface{}, error) {
	if err := r.ensureL2Auth(); err != nil {
		return nil, err
	}

	// TODO: Implement full quote acceptance logic with order creation
	// For now, return a placeholder response

	acceptPayload := map[string]interface{}{
		"requestId": params.RequestID,
		"quoteId":   params.QuoteID,
		// TODO: Add order fields
	}

	serialized := toJSONString(acceptPayload)

	h, err := r.getL2Headers("POST", RfqRequestsAccept, acceptPayload, serialized)
	if err != nil {
		return nil, err
	}

	data, err := r.httpClient.Post(r.buildURL(RfqRequestsAccept), h, serialized)
	if err != nil {
		return nil, err
	}

	return UnwrapJSONResponse(data)
}

// ApproveRfqOrder approves an RFQ order (quoter side)
func (r *RfqClient) ApproveRfqOrder(params ApproveOrderParams) (map[string]interface{}, error) {
	if err := r.ensureL2Auth(); err != nil {
		return nil, err
	}

	// TODO: Implement full order approval logic with order creation
	// For now, return a placeholder response

	approvePayload := map[string]interface{}{
		"requestId": params.RequestID,
		"quoteId":   params.QuoteID,
		// TODO: Add order fields
	}

	serialized := toJSONString(approvePayload)

	h, err := r.getL2Headers("POST", RfqQuoteApprove, approvePayload, serialized)
	if err != nil {
		return nil, err
	}

	data, err := r.httpClient.Post(r.buildURL(RfqQuoteApprove), h, serialized)
	if err != nil {
		return nil, err
	}

	return UnwrapJSONResponse(data)
}

// RfqConfig gets RFQ configuration
func (r *RfqClient) RfqConfig() (map[string]interface{}, error) {
	if err := r.ensureL2Auth(); err != nil {
		return nil, err
	}

	h, err := r.getL2Headers("GET", RfqConfig, nil, "")
	if err != nil {
		return nil, err
	}

	data, err := r.httpClient.Get(r.buildURL(RfqConfig), h, nil)
	if err != nil {
		return nil, err
	}

	return UnwrapJSONResponse(data)
}

// RfqTypes - add the RFQ types to the main polymarket package
// MatchType represents the RFQ match type
type MatchType string

const (
	MatchTypeComplementary MatchType = "COMPLEMENTARY"
	MatchTypeMint          MatchType = "MINT"
	MatchTypeMerge         MatchType = "MERGE"
)

// RfqUserRequest represents simplified user input for creating an RFQ request
type RfqUserRequest struct {
	TokenID string  `json:"token_id"`
	Price   float64 `json:"price"`
	Side    string  `json:"side"`
	Size    float64 `json:"size"`
}

// RfqUserQuote represents simplified user input for creating an RFQ quote
type RfqUserQuote struct {
	RequestID string  `json:"request_id"`
	TokenID   string  `json:"token_id"`
	Price     float64 `json:"price"`
	Side      string  `json:"side"`
	Size      float64 `json:"size"`
}

// CancelRfqRequestParams represents parameters for canceling an RFQ request
type CancelRfqRequestParams struct {
	RequestID string `json:"request_id"`
}

// CancelRfqQuoteParams represents parameters for canceling an RFQ quote
type CancelRfqQuoteParams struct {
	QuoteID string `json:"quote_id"`
}

// AcceptQuoteParams represents parameters for accepting a quote
type AcceptQuoteParams struct {
	RequestID  string `json:"request_id"`
	QuoteID    string `json:"quote_id"`
	Expiration int    `json:"expiration"`
}

// ApproveOrderParams represents parameters for approving an order
type ApproveOrderParams struct {
	RequestID  string `json:"request_id"`
	QuoteID    string `json:"quote_id"`
	Expiration int    `json:"expiration"`
}

// GetRfqRequestsParams represents parameters for fetching RFQ requests
type GetRfqRequestsParams struct {
	RequestIDs    []string  `json:"request_ids,omitempty"`
	UserAddress   string    `json:"user_address,omitempty"`
	States        []string  `json:"states,omitempty"`
	State         string    `json:"state,omitempty"`
	Markets       []string  `json:"markets,omitempty"`
	SizeMin       *float64  `json:"size_min,omitempty"`
	SizeMax       *float64  `json:"size_max,omitempty"`
	SizeUSDCMin   *float64  `json:"size_usdc_min,omitempty"`
	SizeUSDCMax   *float64  `json:"size_usdc_max,omitempty"`
	PriceMin      *float64  `json:"price_min,omitempty"`
	PriceMax      *float64  `json:"price_max,omitempty"`
	SortBy        string    `json:"sort_by,omitempty"`
	SortDir       string    `json:"sort_dir,omitempty"`
	Limit         *int      `json:"limit,omitempty"`
	Offset        string    `json:"offset,omitempty"`
}

// GetRfqQuotesParams represents parameters for fetching RFQ quotes
type GetRfqQuotesParams struct {
	QuoteIDs      []string  `json:"quote_ids,omitempty"`
	RequestIDs    []string  `json:"request_ids,omitempty"`
	UserAddress   string    `json:"user_address,omitempty"`
	States        []string  `json:"states,omitempty"`
	State         string    `json:"state,omitempty"`
	Markets       []string  `json:"markets,omitempty"`
	SizeMin       *float64  `json:"size_min,omitempty"`
	SizeMax       *float64  `json:"size_max,omitempty"`
	SizeUSDCMin   *float64  `json:"size_usdc_min,omitempty"`
	SizeUSDCMax   *float64  `json:"size_usdc_max,omitempty"`
	PriceMin      *float64  `json:"price_min,omitempty"`
	PriceMax      *float64  `json:"price_max,omitempty"`
	SortBy        string    `json:"sort_by,omitempty"`
	SortDir       string    `json:"sort_dir,omitempty"`
	Limit         *int      `json:"limit,omitempty"`
	Offset        string    `json:"offset,omitempty"`
}

// GetRfqBestQuoteParams represents parameters for fetching the best quote
type GetRfqBestQuoteParams struct {
	RequestID string `json:"request_id,omitempty"`
}
