package polymarket

import (
	"encoding/json"
	"fmt"
)

// OrderType represents the type of order
type OrderType string

const (
	OrderTypeGTC OrderType = "GTC" // Good Till Cancelled
	OrderTypeFOK OrderType = "FOK" // Fill Or Kill
	OrderTypeGTD OrderType = "GTD" // Good Till Date
	OrderTypeFAK OrderType = "FAK" // Fill And Kill
)

// Side represents buy or sell side
type Side string

const (
	SideBuy  Side = "BUY"
	SideSell Side = "SELL"
)

// AssetType represents the type of asset
type AssetType string

const (
	AssetTypeCollateral   AssetType = "COLLATERAL"
	AssetTypeConditional  AssetType = "CONDITIONAL"
)

// ApiCreds represents API credentials
type ApiCreds struct {
	APIKey       string `json:"apiKey"`
	APISecret    string `json:"secret"`
	APIPassphrase string `json:"passphrase"`
}

// ReadonlyApiKeyResponse represents a readonly API key response
type ReadonlyApiKeyResponse struct {
	APIKey string `json:"apiKey"`
}

// OrderArgs represents the arguments for creating a limit order
type OrderArgs struct {
	TokenID    string  `json:"token_id"`
	Price      float64 `json:"price"`
	Size       float64 `json:"size"`
	Side       Side    `json:"side"`
	FeeRateBPS int     `json:"fee_rate_bps,omitempty"`
	Nonce      int     `json:"nonce,omitempty"`
	Expiration int     `json:"expiration,omitempty"`
	Taker      string  `json:"taker,omitempty"`
}

// MarketOrderArgs represents the arguments for creating a market order
type MarketOrderArgs struct {
	TokenID    string    `json:"token_id"`
	Amount     float64   `json:"amount"`
	Side       Side      `json:"side"`
	Price      float64   `json:"price,omitempty"`
	FeeRateBPS int       `json:"fee_rate_bps,omitempty"`
	Nonce      int       `json:"nonce,omitempty"`
	Taker      string    `json:"taker,omitempty"`
	OrderType  OrderType `json:"order_type,omitempty"`
}

// TickSize represents the minimum tick size for price
type TickSize string

const (
	TickSize01    TickSize = "0.1"
	TickSize001   TickSize = "0.01"
	TickSize0001  TickSize = "0.001"
	TickSize00001 TickSize = "0.0001"
)

// CreateOrderOptions represents options for creating an order
type CreateOrderOptions struct {
	TickSize TickSize `json:"tick_size"`
	NegRisk  bool     `json:"neg_risk"`
}

// PartialCreateOrderOptions represents partial options for creating an order
type PartialCreateOrderOptions struct {
	TickSize *TickSize `json:"tick_size,omitempty"`
	NegRisk  *bool     `json:"neg_risk,omitempty"`
}

// RoundConfig represents rounding configuration for a tick size
type RoundConfig struct {
	Price  int `json:"price"`
	Size   int `json:"size"`
	Amount int `json:"amount"`
}

// BookParams represents parameters for book queries
type BookParams struct {
	TokenID string `json:"token_id"`
	Side    string `json:"side,omitempty"`
}

// TradeParams represents parameters for trade queries
type TradeParams struct {
	ID            string `json:"id,omitempty"`
	MakerAddress  string `json:"maker_address,omitempty"`
	Market        string `json:"market,omitempty"`
	AssetID       string `json:"asset_id,omitempty"`
	Before        *int   `json:"before,omitempty"`
	After         *int   `json:"after,omitempty"`
}

// OpenOrderParams represents parameters for open order queries
type OpenOrderParams struct {
	ID       string `json:"id,omitempty"`
	Market   string `json:"market,omitempty"`
	AssetID  string `json:"asset_id,omitempty"`
}

// DropNotificationParams represents parameters for dropping notifications
type DropNotificationParams struct {
	IDs []string `json:"ids,omitempty"`
}

// BalanceAllowanceParams represents parameters for balance allowance queries
type BalanceAllowanceParams struct {
	AssetType     AssetType `json:"asset_type,omitempty"`
	TokenID       string    `json:"token_id,omitempty"`
	SignatureType int       `json:"signature_type,omitempty"`
}

// OrderScoringParams represents parameters for checking if an order is scoring
type OrderScoringParams struct {
	OrderID string `json:"order_id"`
}

// OrdersScoringParams represents parameters for checking if orders are scoring
type OrdersScoringParams struct {
	OrderIDs []string `json:"order_ids"`
}

// OrderSummary represents a summary of an order
type OrderSummary struct {
	Price string `json:"price"`
	Size  string `json:"size"`
}

// OrderBookSummary represents a summary of an order book
type OrderBookSummary struct {
	Market        string          `json:"market"`
	AssetID       string          `json:"asset_id"`
	Timestamp     string          `json:"timestamp"`
	Bids          []OrderSummary  `json:"bids"`
	Asks          []OrderSummary  `json:"asks"`
	MinOrderSize  string          `json:"min_order_size"`
	NegRisk       bool            `json:"neg_risk"`
	TickSize      string          `json:"tick_size"`
	Hash          string          `json:"hash"`
}

// Dict returns the orderbook summary as a dictionary
func (o *OrderBookSummary) Dict() map[string]interface{} {
	return map[string]interface{}{
		"market":         o.Market,
		"asset_id":       o.AssetID,
		"timestamp":      o.Timestamp,
		"bids":           o.Bids,
		"asks":           o.Asks,
		"min_order_size": o.MinOrderSize,
		"neg_risk":       o.NegRisk,
		"tick_size":      o.TickSize,
		"hash":           o.Hash,
	}
}

// JSON returns the orderbook summary as a JSON string
func (o *OrderBookSummary) JSON() (string, error) {
	b, err := json.Marshal(o.Dict())
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// ContractConfig represents contract configuration
type ContractConfig struct {
	Exchange           string `json:"exchange"`
	Collateral         string `json:"collateral"`
	ConditionalTokens  string `json:"conditional_tokens"`
}

// RequestArgs represents arguments for a request
type RequestArgs struct {
	Method          string      `json:"method"`
	RequestPath     string      `json:"request_path"`
	Body            interface{} `json:"body,omitempty"`
	SerializedBody  string      `json:"serialized_body,omitempty"`
}

// SignedOrder represents a signed order (from py-order-utils)
type SignedOrder struct {
	Salt          string      `json:"salt"`
	Maker         string      `json:"maker"`
	Taker         string      `json:"taker"`
	TokenID       string      `json:"tokenId"`
	MakerAmount   string      `json:"makerAmount"`
	TakerAmount   string      `json:"takerAmount"`
	Side          Side        `json:"side"`
	Expiration    string      `json:"expiration"`
	Nonce         string      `json:"nonce"`
	FeeRateBPS    string      `json:"feeRateBps"`
	Signer        string      `json:"signer"`
	Signature     string      `json:"signature"`
	SignatureType int         `json:"signatureType"`
}

// Dict returns the signed order as a dictionary
func (s *SignedOrder) Dict() map[string]interface{} {
	return map[string]interface{}{
		"salt":           s.Salt,
		"maker":          s.Maker,
		"taker":          s.Taker,
		"tokenId":        s.TokenID,
		"makerAmount":    s.MakerAmount,
		"takerAmount":    s.TakerAmount,
		"side":           s.Side,
		"expiration":     s.Expiration,
		"nonce":          s.Nonce,
		"feeRateBps":     s.FeeRateBPS,
		"signer":         s.Signer,
		"signature":      s.Signature,
		"signatureType":  s.SignatureType,
	}
}

// PostOrdersArgs represents arguments for posting orders
type PostOrdersArgs struct {
	Order     SignedOrder `json:"order"`
	OrderType OrderType   `json:"orderType"`
}

// OrderToJSON converts an order to JSON format for posting
func OrderToJSON(order SignedOrder, owner string, orderType OrderType) map[string]interface{} {
	return map[string]interface{}{
		"order":     order.Dict(),
		"owner":     owner,
		"orderType": orderType,
	}
}

// IsTickSizeSmaller checks if tick size a is smaller than tick size b
func IsTickSizeSmaller(a, b TickSize) bool {
	aFloat := parseFloat(string(a))
	bFloat := parseFloat(string(b))
	return aFloat < bFloat
}

// parseFloat is a helper to parse float64
func parseFloat(s string) float64 {
	var f float64
	fmt.Sscanf(s, "%f", &f)
	return f
}

// PriceValid checks if a price is valid for a given tick size
func PriceValid(price float64, tickSize TickSize) bool {
	ts := parseFloat(string(tickSize))
	return price >= ts && price <= (1-ts)
}
