package types

// Side represents the order side (buy or sell)
type Side string

const (
	SideBuy  Side = "BUY"
	SideSell Side = "SELL"
)

// OrderType represents the type of order
type OrderType string

const (
	OrderTypeGTC OrderType = "GTC" // Good Till Cancelled
	OrderTypeFOK OrderType = "FOK" // Fill Or Kill
	OrderTypeGTD OrderType = "GTD" // Good Till Date
)

// SignatureType represents the signature type used for signing orders
type SignatureType int

const (
	SignatureTypeEOA           SignatureType = 0 // EIP712 signature signed by an EOA
	SignatureTypePolyProxy     SignatureType = 1 // EIP712 signature signed by a signer associated with a Polymarket proxy wallet
	SignatureTypePolyGnosisSafe SignatureType = 2 // EIP712 signature signed by a signer associated with a Polymarket gnosis safe wallet
)

// TradeStatus represents the status of a trade
type TradeStatus string

const (
	TradeStatusMatched   TradeStatus = "MATCHED"
	TradeStatusMined     TradeStatus = "MINED"
	TradeStatusConfirmed TradeStatus = "CONFIRMED"
	TradeStatusRetrying  TradeStatus = "RETRYING"
	TradeStatusFailed    TradeStatus = "FAILED"
)

// OrderEventType represents the type of order event
type OrderEventType string

const (
	OrderEventTypePlacement    OrderEventType = "PLACEMENT"
	OrderEventTypeUpdate       OrderEventType = "UPDATE"
	OrderEventTypeCancellation OrderEventType = "CANCELLATION"
)

// WebSocketEventType represents the type of WebSocket event
type WebSocketEventType string

const (
	WSEventTypeTrade        WebSocketEventType = "trade"
	WSEventTypeOrder        WebSocketEventType = "order"
	WSEventTypeBook         WebSocketEventType = "book"
	WSEventTypePriceChange  WebSocketEventType = "price_change"
	WSEventTypeTickSizeChange WebSocketEventType = "tick_size_change"
)

// ChannelType represents the WebSocket channel type
type ChannelType string

const (
	ChannelTypeUser   ChannelType = "user"
	ChannelTypeMarket ChannelType = "market"
)
