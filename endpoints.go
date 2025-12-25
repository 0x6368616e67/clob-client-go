package polymarket

const (
	// Time
	Time = "/time"

	// Auth endpoints
	CreateAPIKey      = "/auth/api-key"
	GetAPIKeys        = "/auth/api-keys"
	DeleteAPIKey      = "/auth/api-key"
	DeriveAPIKey      = "/auth/derive-api-key"
	ClosedOnly        = "/auth/ban-status/closed-only"

	// Readonly API Key endpoints
	CreateReadonlyAPIKey     = "/auth/readonly-api-key"
	GetReadonlyAPIKeys       = "/auth/readonly-api-keys"
	DeleteReadonlyAPIKey     = "/auth/readonly-api-key"
	ValidateReadonlyAPIKey   = "/auth/validate-readonly-api-key"

	// Data endpoints
	Trades          = "/data/trades"
	GetOrderBook    = "/book"
	GetOrderBooks   = "/books"
	GetOrder        = "/data/order/"
	Orders          = "/data/orders"

	// Order endpoints
	PostOrder       = "/order"
	PostOrders      = "/orders"
	Cancel          = "/order"
	CancelOrders    = "/orders"
	CancelAll       = "/cancel-all"
	CancelMarketOrders = "/cancel-market-orders"

	// Price endpoints
	MidPoint         = "/midpoint"
	MidPoints        = "/midpoints"
	Price            = "/price"
	GetPrices        = "/prices"
	GetSpread        = "/spread"
	GetSpreads       = "/spreads"
	GetLastTradePrice   = "/last-trade-price"
	GetLastTradesPrices = "/last-trades-prices"

	// Notification endpoints
	GetNotifications    = "/notifications"
	DropNotifications   = "/notifications"

	// Balance endpoints
	GetBalanceAllowance      = "/balance-allowance"
	UpdateBalanceAllowance   = "/balance-allowance/update"

	// Order scoring endpoints
	IsOrderScoring     = "/order-scoring"
	AreOrdersScoring   = "/orders-scoring"

	// Market info endpoints
	GetTickSize              = "/tick-size"
	GetNegRisk               = "/neg-risk"
	GetFeeRate               = "/fee-rate"
	GetSamplingSimplifiedMarkets = "/sampling-simplified-markets"
	GetSamplingMarkets        = "/sampling-markets"
	GetSimplifiedMarkets      = "/simplified-markets"
	GetMarkets                = "/markets"
	GetMarket                 = "/markets/"
	GetMarketTradesEvents     = "/live-activity/events/"

	// Builder endpoints
	GetBuilderTrades = "/builder/trades"

	// RFQ Endpoints
	CreateRfqRequest     = "/rfq/request"
	CancelRfqRequest     = "/rfq/request"
	GetRfqRequests       = "/rfq/data/requests"
	CreateRfqQuote       = "/rfq/quote"
	CancelRfqQuote       = "/rfq/quote"
	GetRfqQuotes         = "/rfq/data/quotes"
	GetRfqBestQuote      = "/rfq/data/best-quote"
	RfqRequestsAccept    = "/rfq/request/accept"
	RfqQuoteApprove      = "/rfq/quote/approve"
	RfqConfig            = "/rfq/config"
)
