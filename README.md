# Polymarket CLOB Client for Go

A Go SDK for interacting with Polymarket's Central Limit Order Book (CLOB), Gamma API, and WebSocket streams. This SDK provides a comprehensive interface for market discovery, real-time price updates, and order management on the Polymarket prediction market platform.

## Features

- **CLOB API Client**: Full support for the Polymarket CLOB REST API
  - Market data retrieval (markets, prices, order books, spreads)
  - Order management (create, cancel, query orders)
  - Trade history and order scoring
  - Timeseries price data

- **Authentication**
  - EIP-712 signature-based authentication for wallet operations
  - HMAC-SHA256 authentication for API key operations
  - Support for EOA, Polymarket Proxy, and Gnosis Safe signature types

- **Order Building**
  - Limit order creation with automatic tick size rounding
  - Market order support
  - Multiple order types: GTC (Good-Til-Cancelled), FOK (Fill-Or-Kill), GTD (Good-Til-Date)

- **WebSocket Client**
  - Real-time market data (price changes, order book updates)
  - User channel for authenticated order and trade updates
  - Event-driven architecture with custom handlers

- **Gamma API Client**
  - Market discovery and metadata
  - Event browsing and filtering
  - Tag-based market search

## Installation

```bash
go get github.com/0x6368616e67/polymarket
```

## Quick Start

### Creating a Client

```go
package main

import (
    "context"
    "log"

    "github.com/0x6368616e67/polymarket/clob"
    "github.com/0x6368616e67/polymarket/auth"
    "github.com/0x6368616e67/polymarket/types"
)

func main() {
    // Create a client with private key (for signing)
    client, err := clob.NewClient(clob.ClientConfig{
        ChainID:    int64(types.ChainIDPolygon),
        PrivateKey: "your-private-key-hex",
    })
    if err != nil {
        log.Fatal(err)
    }

    // Or create a client with API key credentials
    client, err := clob.NewClient(clob.ClientConfig{
        ChainID: int64(types.ChainIDPolygon),
        ApiKeyCreds: &auth.ApiKeyCreds{
            Key:       "your-api-key",
            Secret:    "your-api-secret-base64",
            Passphrase: "your-passphrase",
        },
    })
}
```

### Fetching Market Data

```go
ctx := context.Background()

// Get markets
markets, err := client.GetMarkets(ctx, "")
if err != nil {
    log.Fatal(err)
}

// Get order book for a token
orderBook, err := client.GetOrderBook(ctx, tokenID)
if err != nil {
    log.Fatal(err)
}

fmt.Printf("Best bid: %s @ %s\n", orderBook.Bids[0].Price, orderBook.Bids[0].Size)
fmt.Printf("Best ask: %s @ %s\n", orderBook.Asks[0].Price, orderBook.Asks[0].Size)

// Get current price
price, err := client.GetPrice(ctx, tokenID, types.SideBuy)
if err != nil {
    log.Fatal(err)
}
fmt.Printf("Current price: %s\n", price.Price)
```

### Creating and Placing Orders

```go
import (
    "github.com/0x6368616e67/polymarket/clob"
    "github.com/0x6368616e67/polymarket/auth"
)

// Create a signer
signer, err := auth.NewEIP712Signer(privateKey, int64(types.ChainIDPolygon))
if err != nil {
    log.Fatal(err)
}

// Create order builder
builder := clob.NewOrderBuilder(client, signer, types.SignatureTypeEOA)

// Create a limit order
orderArgs := types.OrderArgs{
    TokenID:    "71321045679252212594626385532706912750332728571942532289631379312455583992563",
    Price:      0.50,
    Size:       100.0,
    Side:       types.SideBuy,
    FeeRateBps: 0,
    Nonce:      0,
}

order, err := builder.CreateOrder(orderArgs)
if err != nil {
    log.Fatal(err)
}

// Place the order (requires API key credentials)
resp, err := client.CreateOrder(ctx, *order, types.OrderTypeGTC)
if err != nil {
    log.Fatal(err)
}

fmt.Printf("Order placed: %s\n", resp.OrderID)
```

### WebSocket Subscriptions

```go
import (
    websocketpkg "github.com/0x6368616e67/polymarket/websocket"
)

// Create WebSocket client
wsClient := websocketpkg.NewClient(websocketpkg.ClientConfig{
    ChannelType: types.ChannelTypeMarket,
})

// Register event handlers
wsClient.On(types.WSEventTypeBook, func(event interface{}) error {
    bookMsg := event.(types.WSBookMessage)
    fmt.Printf("[Book Update] Asset: %s\n", bookMsg.AssetID)
    return nil
})

wsClient.On(types.WSEventTypePriceChange, func(event interface{}) error {
    priceChange := event.(types.WSPriceChangeMessage)
    fmt.Printf("[Price Change] Asset: %s\n", priceChange.AssetID)
    return nil
})

// Connect and subscribe
wsClient.Connect()
wsClient.Subscribe(nil, []string{tokenID})

// Keep running...
```

### Using the Gamma API

```go
import "github.com/0x6368616e67/polymarket/gamma"

gammaClient := gamma.NewClient(gamma.ClientConfig{})

// Get active markets
markets, err := gammaClient.GetMarkets(ctx, types.MarketsQueryParams{
    Active: boolPtr(true),
    Limit:  100,
})
if err != nil {
    log.Fatal(err)
}

// Get events
events, err := gammaClient.GetEvents(ctx, types.EventsQueryParams{
    Active: boolPtr(true),
    Limit:  50,
})
if err != nil {
    log.Fatal(err)
}
```

## Configuration

### Chain IDs

- `ChainIDPolygon` (137): Polygon mainnet
- `ChainIDAmoy` (80002): Amoy testnet

### Signature Types

- `SignatureTypeEOA` (0): EIP-712 signature from an EOA
- `SignatureTypePolyProxy` (1): EIP-712 signature from a Polymarket proxy wallet
- `SignatureTypePolyGnosisSafe` (2): EIP-712 signature from a Gnosis Safe wallet

### Order Types

- `OrderTypeGTC`: Good-Til-Cancelled (active until filled or cancelled)
- `OrderTypeFOK`: Fill-Or-Kill (must be filled immediately in full or cancelled)
- `OrderTypeGTD`: Good-Til-Date (active until specified expiration time)

## Running the Example

The `example` directory contains a complete example that demonstrates:

1. Market discovery via Gamma API
2. Fetching order books and prices
3. WebSocket subscription for real-time updates
4. Order creation (requires credentials)

```bash
cd example
go run main.go
```

With credentials:

```bash
export POLYMARKET_PRIVATE_KEY="your-private-key-hex"
# or
export POLYMARKET_API_KEY="your-api-key"
export POLYMARKET_API_SECRET="your-api-secret-base64"
export POLYMARKET_API_PASSPHRASE="your-passphrase"

go run main.go
```

## API Endpoints

### CLOB API
- Base URL: `https://clob.polymarket.com`
- WebSocket: `wss://ws-subscriptions-clob.polymarket.com/ws`

### Gamma API
- Base URL: `https://gamma-api.polymarket.com`

## Testing

```bash
go test ./...
```

## Project Structure

```
.
├── auth/           # Authentication (EIP-712, HMAC)
├── clob/           # CLOB API client
├── gamma/          # Gamma API client
├── types/          # Type definitions
├── utils/          # Utility functions
├── websocket/      # WebSocket client
└── example/        # Example application
```

## License

MIT

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## References

- [Polymarket Documentation](https://docs.polymarket.com)
- [TypeScript CLOB Client](https://github.com/Polymarket/clob-client)
