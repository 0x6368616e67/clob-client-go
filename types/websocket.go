package types

// WSSubscriptionMessage represents a WebSocket subscription message
type WSSubscriptionMessage struct {
	Auth       *WSAuthCredentials `json:"auth,omitempty"`
	Type       ChannelType        `json:"type"`
	Markets    []string           `json:"markets,omitempty"`
	AssetIDs   []string           `json:"asset_ids,omitempty"`
	InitialDump bool              `json:"initial_dump,omitempty"`
}

// WSAuthCredentials represents WebSocket authentication credentials
type WSAuthCredentials struct {
	APIKey     string `json:"apiKey"`
	Secret     string `json:"secret"`
	Passphrase string `json:"passphrase"`
}

// WSTradeMessage represents a WebSocket trade message
type WSTradeMessage struct {
	EventType    string      `json:"event_type"`
	ID           string      `json:"id"`
	AssetID      string      `json:"asset_id"`
	LastUpdate   string      `json:"last_update"`
	MakerOrders  []MakerOrder `json:"maker_orders"`
	Market       string      `json:"market"`
	MatchTime    string      `json:"matchtime"`
	Outcome      string      `json:"outcome"`
	Owner        string      `json:"owner"`
	Price        string      `json:"price"`
	Side         Side        `json:"side"`
	Size         string      `json:"size"`
	Status       TradeStatus `json:"status"`
	TakerOrderID string      `json:"taker_order_id"`
	Timestamp    string      `json:"timestamp"`
	TradeOwner   string      `json:"trade_owner"`
	Type         string      `json:"type"`
}

// WSOrderMessage represents a WebSocket order message
type WSOrderMessage struct {
	EventType       string         `json:"event_type"`
	ID              string         `json:"id"`
	AssetID         string         `json:"asset_id"`
	AssociateTrades []string       `json:"associate_trades"`
	Market          string         `json:"market"`
	OriginalSize    string         `json:"original_size"`
	Outcome         string         `json:"outcome"`
	OrderOwner      string         `json:"order_owner"`
	Owner           string         `json:"owner"`
	Price           string         `json:"price"`
	Side            Side           `json:"side"`
	SizeMatched     string         `json:"size_matched"`
	Timestamp       string         `json:"timestamp"`
	Type            OrderEventType `json:"type"`
}

// WSBookMessage represents a WebSocket book message
type WSBookMessage struct {
	EventType string         `json:"event_type"`
	AssetID   string         `json:"asset_id"`
	Market    string         `json:"market"`
	Buys      []OrderSummary `json:"buys"`
	Sells     []OrderSummary `json:"sells"`
	Timestamp string         `json:"timestamp"`
	Hash      string         `json:"hash"`
}

// WSPriceChangeMessage represents a WebSocket price change message
type WSPriceChangeMessage struct {
	EventType string             `json:"event_type"`
	AssetID   string             `json:"asset_id"`
	Market    string             `json:"market"`
	Changes   []PriceChangeLevel `json:"changes"`
	Timestamp string             `json:"timestamp"`
	Hash      string             `json:"hash"`
}

// PriceChangeLevel represents a price level change
type PriceChangeLevel struct {
	Price string `json:"price"`
	Side  Side   `json:"side"`
	Size  string `json:"size"`
}

// WSTickSizeChangeMessage represents a WebSocket tick size change message
type WSTickSizeChangeMessage struct {
	EventType    string `json:"event_type"`
	AssetID      string `json:"asset_id"`
	Market       string `json:"market"`
	OldTickSize  string `json:"old_tick_size"`
	NewTickSize  string `json:"new_tick_size"`
	Timestamp    string `json:"timestamp"`
}
