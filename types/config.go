package types

// ChainID represents a blockchain network
type ChainID int

const (
	ChainIDPolygon ChainID = 137
	ChainIDAmoy    ChainID = 80002
	ChainIDMumbai  ChainID = 80001
)

// ContractConfig represents contract addresses for a chain
type ContractConfig struct {
	Exchange           string `json:"exchange"`
	NegRiskAdapter     string `json:"negRiskAdapter"`
	NegRiskExchange    string `json:"negRiskExchange"`
	Collateral         string `json:"collateral"`
	ConditionalTokens  string `json:"conditionalTokens"`
}

// ChainConfig represents the configuration for a chain
type ChainConfig struct {
	ChainID       ChainID        `json:"chainId"`
	ClobEndpoint  string         `json:"clobEndpoint"`
	WSEndpoint    string         `json:"wsEndpoint"`
	GammaEndpoint string         `json:"gammaEndpoint"`
	Contracts     ContractConfig `json:"contracts"`
}

var (
	// Polygon mainnet configuration
	PolygonConfig = ChainConfig{
		ChainID:       ChainIDPolygon,
		ClobEndpoint:  "https://clob.polymarket.com",
		WSEndpoint:    "wss://ws-subscriptions-clob.polymarket.com/ws",
		GammaEndpoint: "https://gamma-api.polymarket.com",
		Contracts: ContractConfig{
			Exchange:          "0x4bFb41d5B3570DeFd03C39a9A4D8dE6Bd8B8982E",
			NegRiskAdapter:    "0x71392E133063CC0D16F40E1F9B60227404Bc03f7",
			NegRiskExchange:   "0x6A9D222616C90FcA5754cd1333cFD9b7fb6a4F74",
			Collateral:        "0x2791Bca1f2de4661ED88A30C99A7a9449Aa84174",
			ConditionalTokens: "0x4D97DCd97eC945f40cF65F87097ACe5EA0476045",
		},
	}

	// Amoy testnet configuration
	AmoyConfig = ChainConfig{
		ChainID:       ChainIDAmoy,
		ClobEndpoint:  "https://clob.polymarket.com",
		WSEndpoint:    "wss://ws-subscriptions-clob.polymarket.com/ws",
		GammaEndpoint: "https://gamma-api.polymarket.com",
		Contracts: ContractConfig{
			Exchange:          "0x4bFb41d5B3570DeFd03C39a9A4D8dE6Bd8B8982E",
			NegRiskAdapter:    "0x71392E133063CC0D16F40E1F9B60227404Bc03f7",
			NegRiskExchange:   "0x6A9D222616C90FcA5754cd1333cFD9b7fb6a4F74",
			Collateral:        "0x9c3C9283D3e44854697Cd22D3Faa240Cfb032889",
			ConditionalTokens: "0x7D8610E9567d2a6C9FBf66a5A13E9Ba8bb120d43",
		},
	}
)

// GetConfig returns the chain configuration for the given chain ID
func GetConfig(chainID ChainID) ChainConfig {
	switch chainID {
	case ChainIDAmoy:
		return AmoyConfig
	default:
		return PolygonConfig
	}
}
