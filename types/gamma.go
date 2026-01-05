package types

import "time"

// GammaMarket represents a market from the Gamma API
type GammaMarket struct {
	ID                   int                `json:"id"`
	ConditionID          string             `json:"condition_id"`
	QuestionID           string             `json:"question_id"`
	Slug                 string             `json:"slug"`
	OutcomePrices        []float64          `json:"outcome_prices"`
	Active               bool               `json:"active"`
	Closed               bool               `json:"closed"`
	Archived             bool               `json:"archived"`
	EnableOrderBook      bool               `json:"enableOrderBook"`
	TransactionsCount    int                `json:"transactions_count"`
	Volume               float64            `json:"volume"`
	Tokens               [2]GammaToken      `json:"tokens"`
	MarketMakerAddress   string             `json:"market_maker_address"`
	Description          string             `json:"description"`
	EndDate              *time.Time         `json:"end_date"`
	Image                string             `json:"image"`
	Resolved             bool               `json:"resolved"`
	ClobTokenIDs         []string           `json:"clob_token_ids"`
	StartTime            *time.Time         `json:"start_time"`
	Question             string             `json:"question"`
	CTFVersion           int                `json:"ctf_version"`
	MinPrice             float64            `json:"min_price"`
	MaxPrice             float64            `json:"max_price"`
	ParentID             int                `json:"parent_id"`
	IsNegativeRisk       bool               `json:"is_neg_risk"`
	NegRiskAugmented     bool               `json:"neg_risk_augmented"`
	Forking              bool               `json:"forking"`
	Icon                 string             `json:"icon"`
	Liquidity            float64            `json:"liquidity"`
	TagID                int                `json:"tag_id"`
	LastUpdated          *time.Time         `json:"last_updated"`
	OrderPriceWhiteList  []float64          `json:"order_price_whitelist"`
	Featured             bool               `json:"featured"`
	VolumeByOutcome       []float64          `json:"volume_by_outcome"`
	DisplayOrder         int                `json:"display_order"`
	Category             string             `json:"category"`
	Resolution           string             `json:"resolution"`
	Outcome              string             `json:"outcome"`
	Terms                string             `json:"terms"`
	ResolutionSource     string             `json:"resolution_source"`
	SourceLink           string             `json:"source_link"`
	InitialPoolSize      float64            `json:"initial_pool_size"`
	EnableOrderBookAt    *time.Time         `json:"enable_order_book_at"`
	Notes                string             `json:"notes"`
	ShortURL             string             `json:"short_url"`
	GameID              string             `json:"game_id"`
	SportID             string             `json:"sport_id"`
	LeagueID            string             `json:"league_id"`
	TeamAID             string             `json:"team_a_id"`
	TeamBID             string             `json:"team_b_id"`
	SeriesID            string             `json:"series_id"`
	StartDate           *time.Time         `json:"start_date"`
	GameStartTime       *time.Time         `json:"game_start_time"`
	SecondsDelay        int                `json:"seconds_delay"`
	PendingResolution   bool               `json:"pending_resolution"`
	ClosedAndFinalized  bool               `json:"closed_and_finalized"`
	Fpmm                string             `json:"fpmm"`
}

// GammaToken represents a token from the Gamma API
type GammaToken struct {
	TokenID   string  `json:"token_id"`
	Outcome   string  `json:"outcome"`
	Price     float64 `json:"price"`
}

// GammaEvent represents an event from the Gamma API
type GammaEvent struct {
	ID                  int                `json:"id"`
	Slug                string             `json:"slug"`
	Description         string             `json:"description"`
	StartDate           *time.Time         `json:"start_date"`
	EndDate             *time.Time         `json:"end_date"`
	StartDateIso        string             `json:"start_date_iso"`
	EndDateIso          string             `json:"end_date_iso"`
	Image               string             `json:"image"`
	Volume              float64            `json:"volume"`
	Active              bool               `json:"active"`
	Archived            bool               `json:"archived"`
	Closed              bool               `json:"closed"`
	OrderBookActive     bool               `json:"order_book_active"`
	Liquidity           float64            `json:"liquidity"`
	LastUpdated         *time.Time         `json:"last_updated"`
	Featured            bool               `json:"featured"`
	Rank                int                `json:"rank"`
	Markets             []GammaMarket      `json:"markets"`
	IsNegativeRisk      bool               `json:"is_neg_risk"`
	NegRiskAugmented    bool               `json:"neg_risk_augmented"`
	Tags                []GammaTag         `json:"tags"`
	ParentID            int                `json:"parent_id"`
	SportID             string             `json:"sport_id"`
	LeagueID            string             `json:"league_id"`
	SeriesID            string             `json:"series_id"`
	Category            string             `json:"category"`
	DisplayOrder        int                `json:"display_order"`
}

// GammaTag represents a tag from the Gamma API
type GammaTag struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Slug     string `json:"slug"`
	Priority bool   `json:"priority"`
}

// MarketsQueryParams represents query parameters for fetching markets from Gamma API
type MarketsQueryParams struct {
	Limit               int
	Offset              int
	Order               string
	Ascending           bool
	IDs                 []int
	Slugs               []string
	Archived            *bool
	Active              *bool
	Closed              *bool
	ClobTokenIDs        []string
	ConditionIDs        []string
	LiquidityNumMin     *float64
	LiquidityNumMax     *float64
	VolumeNumMin        *float64
	VolumeNumMax        *float64
	StartDateMin        *time.Time
	StartDateMax        *time.Time
	EndDateMin          *time.Time
	EndDateMax          *time.Time
	TagID               *int
	RelatedTags         *bool
}

// EventsQueryParams represents query parameters for fetching events from Gamma API
type EventsQueryParams struct {
	Limit           int
	Offset          int
	Order           string
	Ascending       bool
	IDs             []int
	Slugs           []string
	Archived        *bool
	Active          *bool
	Closed          *bool
	LiquidityMin    *float64
	LiquidityMax    *float64
	VolumeMin       *float64
	VolumeMax       *float64
	StartDateMin    *time.Time
	StartDateMax    *time.Time
	EndDateMin      *time.Time
	EndDateMax      *time.Time
	Tag             string
	TagID           *int
	RelatedTags     *bool
	TagSlug         string
}

// GammaMarketsResponse represents the response from Gamma markets endpoint
type GammaMarketsResponse struct {
	Markets []GammaMarket `json:"markets"`
}

// GammaEventsResponse represents the response from Gamma events endpoint
type GammaEventsResponse struct {
	Events []GammaEvent `json:"events"`
}
