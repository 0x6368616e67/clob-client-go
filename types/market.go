package types

import "time"

// Token represents a binary token pair for a market
type Token struct {
	TokenID string `json:"token_id"`
	Outcome string `json:"outcome"`
}

// Rewards represents rewards related data
type Rewards struct {
	MinSize          float64 `json:"min_size"`
	MaxSpread        float64 `json:"max_spread"`
	EventStartDate   string  `json:"event_start_date"`
	EventEndDate     string  `json:"event_end_date"`
	InGameMultiplier float64 `json:"in_game_multiplier"`
	RewardEpoch      float64 `json:"reward_epoch"`
}

// Market represents a CLOB market
type Market struct {
	ConditionID        string    `json:"condition_id"`
	QuestionID         string    `json:"question_id"`
	Tokens             [2]Token  `json:"tokens"`
	Rewards            Rewards   `json:"rewards"`
	MinimumOrderSize   string    `json:"minimum_order_size"`
	MinimumTickSize    string    `json:"minimum_tick_size"`
	Description        string    `json:"description"`
	Category           string    `json:"category"`
	EndDateISO         string    `json:"end_date_iso"`
	GameStartTime      string    `json:"game_start_time"`
	Question           string    `json:"question"`
	MarketSlug         string    `json:"market_slug"`
	MinIncentiveSize   string    `json:"min_incentive_size"`
	MaxIncentiveSpread string    `json:"max_incentive_spread"`
	Active             bool      `json:"active"`
	Closed             bool      `json:"closed"`
	SecondsDelay       int       `json:"seconds_delay"`
	Icon               string    `json:"icon"`
	FPMM               string    `json:"fpmm"`
}

// SimplifiedMarket represents a simplified market object
type SimplifiedMarket struct {
	ConditionID       string  `json:"condition_id"`
	Tokens            [2]Token `json:"tokens"`
	Rewards           Rewards  `json:"rewards"`
	MinIncentiveSize  string  `json:"min_incentive_size"`
	MaxIncentiveSpread string `json:"max_incentive_spread"`
	Active            bool     `json:"active"`
	Closed            bool     `json:"closed"`
}

// MarketsResponse represents a paginated response of markets
type MarketsResponse struct {
	Limit      int      `json:"limit"`
	Count      int      `json:"count"`
	NextCursor string   `json:"next_cursor"`
	Data       []Market `json:"data"`
}

// SimplifiedMarketsResponse represents a paginated response of simplified markets
type SimplifiedMarketsResponse struct {
	Limit      int                `json:"limit"`
	Count      int                `json:"count"`
	NextCursor string             `json:"next_cursor"`
	Data       []SimplifiedMarket `json:"data"`
}

// TradeParams represents the parameters for fetching trades
type TradeParams struct {
	ID          string
	Taker       string
	Maker       string
	Market      string
	Before      *time.Time
	After       *time.Time
	Limit       int
}

// MakerOrder represents a maker order in a trade
type MakerOrder struct {
	OrderID       string `json:"order_id"`
	MakerAddress  string `json:"maker_address"`
	Owner         string `json:"owner"`
	MatchedAmount string `json:"matched_amount"`
	FeeRateBps    string `json:"fee_rate_bps"`
	Price         string `json:"price"`
	AssetID       string `json:"asset_id"`
	Outcome       string `json:"outcome"`
}

// Trade represents a trade
type Trade struct {
	ID              string      `json:"id"`
	TakerOrderID    string      `json:"taker_order_id"`
	Market          string      `json:"market"`
	AssetID         string      `json:"asset_id"`
	Side            Side        `json:"side"`
	Size            string      `json:"size"`
	FeeRateBps      string      `json:"fee_rate_bps"`
	Price           string      `json:"price"`
	Status          TradeStatus `json:"status"`
	MatchTime       string      `json:"match_time"`
	LastUpdate      string      `json:"last_update"`
	Outcome         string      `json:"outcome"`
	MakerAddress    string      `json:"maker_address"`
	Owner           string      `json:"owner"`
	TransactionHash string      `json:"transaction_hash"`
	BucketIndex     int         `json:"bucket_index"`
	MakerOrders     []MakerOrder `json:"maker_orders"`
	Type            string      `json:"type"`
}

// TimeseriesPoint represents a point in price history
type TimeseriesPoint struct {
	T int64   `json:"t"` // timestamp
	P float64 `json:"p"` // price
}

// PriceHistoryResponse represents the response from price history endpoint
type PriceHistoryResponse struct {
	History []TimeseriesPoint `json:"history"`
}
