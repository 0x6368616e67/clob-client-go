package types

// OrderArgs represents the arguments for creating an order
type OrderArgs struct {
	TokenID     string
	Price       float64
	Size        float64
	Side        Side
	FeeRateBps  int
	Nonce       int
	Expiration  *int
	Optimistic  bool
	Taker       string
}

// MarketOrderArgs represents the arguments for creating a market order
type MarketOrderArgs struct {
	TokenID    string
	Amount     float64
	Side       Side
	FeeRateBps int
	Nonce      int
	Price      float64
}

// Order represents a signed order
type Order struct {
	Salt         string      `json:"salt"`
	Maker        string      `json:"maker"`
	Signer       string      `json:"signer"`
	Taker        string      `json:"taker"`
	TokenID      string      `json:"tokenId"`
	MakerAmount  string      `json:"makerAmount"`
	TakerAmount  string      `json:"takerAmount"`
	Expiration   string      `json:"expiration"`
	Nonce        string      `json:"nonce"`
	FeeRateBps   string      `json:"feeRateBps"`
	Side         Side        `json:"side"`
	SigType      SignatureType `json:"signatureType"`
	Signature    string      `json:"signature"`
}

// PostOrderRequest represents the request to post an order
type PostOrderRequest struct {
	Order     Order     `json:"order"`
	OrderType OrderType `json:"orderType"`
	Owner     string    `json:"owner,omitempty"`
}

// PostOrderResponse represents the response from posting an order
type PostOrderResponse struct {
	Success           bool     `json:"success"`
	ErrorMsg          string   `json:"errorMsg"`
	OrderID           string   `json:"orderId"`
	TransactionHashes []string `json:"transactionsHashes"`
	Status            string   `json:"status"`
}

// CancelOrderRequest represents the request to cancel an order
type CancelOrderRequest struct {
	OrderID string `json:"orderID"`
}

// CancelOrdersRequest represents the request to cancel multiple orders
type CancelOrdersRequest struct {
	OrderIDs []string `json:"order_ids"`
}

// CancelMarketOrdersRequest represents the request to cancel orders for a market
type CancelMarketOrdersRequest struct {
	Market  string `json:"market,omitempty"`
	AssetID string `json:"asset_id,omitempty"`
}

// CancelResponse represents the response from canceling orders
type CancelResponse struct {
	Canceled     []string           `json:"canceled"`
	NotCanceled  map[string]string  `json:"not_canceled"`
}

// OpenOrder represents an open order
type OpenOrder struct {
	ID             string   `json:"id"`
	Status         string   `json:"status"`
	Market         string   `json:"market"`
	OriginalSize   string   `json:"original_size"`
	Outcome        string   `json:"outcome"`
	MakerAddress   string   `json:"maker_address"`
	Owner          string   `json:"owner"`
	Price          string   `json:"price"`
	Side           Side     `json:"side"`
	SizeMatched    string   `json:"size_matched"`
	AssetID        string   `json:"asset_id"`
	Expiration     string   `json:"expiration"`
	Type           string   `json:"type"`
	CreatedAt      string   `json:"created_at"`
	AssociateTrades []string `json:"associate_trades"`
}

// GetOrdersParams represents the parameters for fetching orders
type GetOrdersParams struct {
	ID      string
	Market  string
	AssetID string
}

// OrderScoringParams represents the parameters for checking if an order is scoring
type OrderScoringParams struct {
	OrderID string `json:"order_id"`
}

// OrderScoring represents the scoring status of an order
type OrderScoring struct {
	Scoring bool `json:"scoring"`
}

// OrdersScoringParams represents the parameters for checking if multiple orders are scoring
type OrdersScoringParams struct {
	OrderIDs []string `json:"order_ids"`
}

// OrderSummary represents a price level in an order book
type OrderSummary struct {
	Price string `json:"price"`
	Size  string `json:"size"`
}

// OrderBook represents an order book for a market
type OrderBook struct {
	Market    string         `json:"market"`
	AssetID   string         `json:"asset_id"`
	Hash      string         `json:"hash"`
	Timestamp string         `json:"timestamp"`
	Bids      []OrderSummary `json:"bids"`
	Asks      []OrderSummary `json:"asks"`
}

// BookParams represents the parameters for fetching an order book
type BookParams struct {
	TokenID string `json:"token_id"`
	Side    Side   `json:"side,omitempty"`
}

// PriceResponse represents a price response
type PriceResponse struct {
	Price string `json:"price"`
}

// MidpointResponse represents a midpoint price response
type MidpointResponse struct {
	Mid string `json:"mid"`
}

// SpreadResponse represents a spread response
type SpreadResponse struct {
	Spread string `json:"spread"`
}
