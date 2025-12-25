package polymarket

const (
	// Access levels
	Level0 = 0 // No authentication (read-only endpoints)
	Level1 = 1 // Ethereum signature (order creation)
	Level2 = 2 // API key + signature (full API access)
)

const (
	// Warning messages
	CredentialCreationWarning = "🚨🚨🚨\nYour credentials CANNOT be recovered after they've been created.\nBe sure to store them safely!\n🚨🚨🚨"

	// Auth unavailable messages
	L1AuthUnavailable      = "A private key is needed to interact with this endpoint!"
	L2AuthUnavailable      = "API Credentials are needed to interact with this endpoint!"
	BuilderAuthUnavailable = "Builder API Credentials needed to interact with this endpoint!"
)

const (
	// Addresses
	ZeroAddress = "0x0000000000000000000000000000000000000000"
)

const (
	// Chain IDs
	ChainIDAmoy   = 80002  // Polygon Amoy testnet
	ChainIDPolygon = 137    // Polygon mainnet
)

const (
	// Pagination
	EndCursor = "LTE="
)
