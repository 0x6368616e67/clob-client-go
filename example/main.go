package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/0x6368616e67/polymarket/auth"
	"github.com/0x6368616e67/polymarket/clob"
	"github.com/0x6368616e67/polymarket/gamma"
	"github.com/0x6368616e67/polymarket/types"
	websocketpkg "github.com/0x6368616e67/polymarket/websocket"
)

func main() {
	// Load configuration from environment or use defaults
	privateKey := os.Getenv("POLYMARKET_PRIVATE_KEY")
	apiKey := os.Getenv("POLYMARKET_API_KEY")
	apiSecret := os.Getenv("POLYMARKET_API_SECRET")
	apiPassphrase := os.Getenv("POLYMARKET_API_PASSPHRASE")

	// Example: Subscribe to market prices and place an order
	if err := runExample(privateKey, apiKey, apiSecret, apiPassphrase); err != nil {
		log.Fatalf("Example failed: %v", err)
	}
}

func runExample(privateKey, apiKey, apiSecret, apiPassphrase string) error {
	ctx := context.Background()

	// 1. Create CLOB client
	var client *clob.Client
	var err error

	if privateKey != "" {
		// Create client with private key
		client, err = clob.NewClient(clob.ClientConfig{
			ChainID:    int64(types.ChainIDPolygon),
			PrivateKey: privateKey,
		})
		if err != nil {
			return fmt.Errorf("failed to create CLOB client: %w", err)
		}
		fmt.Printf("Created CLOB client for address: %s\n", client.GetAddress())
	} else if apiKey != "" {
		// Create client with API key credentials
		client, err = clob.NewClient(clob.ClientConfig{
			ChainID: int64(types.ChainIDPolygon),
			ApiKeyCreds: &auth.ApiKeyCreds{
				Key:       apiKey,
				Secret:    apiSecret,
				Passphrase: apiPassphrase,
			},
		})
		if err != nil {
			return fmt.Errorf("failed to create CLOB client: %w", err)
		}
		fmt.Println("Created CLOB client with API key credentials")
	} else {
		// Create client without authentication (for public endpoints only)
		client, err = clob.NewClient(clob.ClientConfig{
			ChainID: int64(types.ChainIDPolygon),
		})
		if err != nil {
			return fmt.Errorf("failed to create CLOB client: %w", err)
		}
		fmt.Println("Created CLOB client (no authentication)")
	}

	// 2. Create Gamma API client for market discovery
	gammaClient := gamma.NewClient(gamma.ClientConfig{})

	// 3. Fetch active markets
	fmt.Println("\n=== Fetching Active Markets ===")
	markets, err := gammaClient.GetMarkets(ctx, types.MarketsQueryParams{
		Active:  boolPtr(true),
		Limit:   10,
	})
	if err != nil {
		return fmt.Errorf("failed to fetch markets: %w", err)
	}

	if len(markets) == 0 {
		fmt.Println("No active markets found")
	} else {
		fmt.Printf("Found %d active markets:\n", len(markets))
		for i, m := range markets {
			if i >= 5 {
				break // Show first 5
			}
			fmt.Printf("  - %s\n", m.Question)
			fmt.Printf("    Token ID (YES): %s\n", m.Tokens[0].TokenID)
			fmt.Printf("    Token ID (NO): %s\n", m.Tokens[1].TokenID)
		}
	}

	// 4. Get order book for a token
	if len(markets) > 0 && len(markets[0].Tokens) > 0 {
		tokenID := markets[0].Tokens[0].TokenID
		fmt.Printf("\n=== Order Book for Token %s ===\n", tokenID)

		orderBook, err := client.GetOrderBook(ctx, tokenID)
		if err != nil {
			fmt.Printf("Failed to get order book: %v\n", err)
		} else {
			fmt.Printf("Best Bids:\n")
			for i, bid := range orderBook.Bids {
				if i >= 3 {
					break
				}
				fmt.Printf("  Price: %s, Size: %s\n", bid.Price, bid.Size)
			}
			fmt.Printf("Best Asks:\n")
			for i, ask := range orderBook.Asks {
				if i >= 3 {
					break
				}
				fmt.Printf("  Price: %s, Size: %s\n", ask.Price, ask.Size)
			}
		}

		// 5. Get current price
		fmt.Printf("\n=== Current Price for Token %s ===\n", tokenID)
		price, err := client.GetPrice(ctx, tokenID, types.SideBuy)
		if err != nil {
			fmt.Printf("Failed to get price: %v\n", err)
		} else {
			fmt.Printf("Current price: %s\n", price.Price)
		}

		// 6. Subscribe to price updates via WebSocket
		fmt.Printf("\n=== Subscribing to WebSocket for Market %s ===\n", markets[0].ConditionID)
		if err := subscribeToWebSocket(client, apiKey, apiSecret, apiPassphrase, markets[0].ConditionID, tokenID); err != nil {
			fmt.Printf("WebSocket subscription failed: %v\n", err)
		}
	}

	// 7. Example: Create and place an order (requires authentication)
	if privateKey != "" || apiKey != "" {
		fmt.Println("\n=== Example: Creating an Order ===")
		if err := createOrderExample(client, privateKey); err != nil {
			fmt.Printf("Order creation example failed: %v\n", err)
		}
	} else {
		fmt.Println("\n=== Skip Order Creation (no credentials provided) ===")
		fmt.Println("To test order creation, set POLYMARKET_PRIVATE_KEY or POLYMARKET_API_KEY environment variables")
	}

	fmt.Println("\n=== Example Complete ===")
	return nil
}

func subscribeToWebSocket(client *clob.Client, apiKey, apiSecret, apiPassphrase, conditionID, tokenID string) error {
	var wsClient *websocketpkg.Client

	if apiKey != "" && apiSecret != "" && apiPassphrase != "" {
		// Authenticated connection
		wsClient = websocketpkg.NewClient(websocketpkg.ClientConfig{
			ChannelType: types.ChannelTypeUser,
			ApiKeyCreds: &auth.ApiKeyCreds{
				Key:       apiKey,
				Secret:    apiSecret,
				Passphrase: apiPassphrase,
			},
		})
	} else {
		// Public connection
		wsClient = websocketpkg.NewClient(websocketpkg.ClientConfig{
			ChannelType: types.ChannelTypeMarket,
		})
	}

	// Register event handlers
	wsClient.On(types.WSEventTypeBook, func(event interface{}) error {
		bookMsg, ok := event.(types.WSBookMessage)
		if !ok {
			return nil
		}
		fmt.Printf("[Book Update] Asset: %s, Bids: %d, Asks: %d\n",
			bookMsg.AssetID, len(bookMsg.Buys), len(bookMsg.Sells))
		if len(bookMsg.Buys) > 0 {
			fmt.Printf("  Best Bid: %s @ %s\n", bookMsg.Buys[0].Size, bookMsg.Buys[0].Price)
		}
		if len(bookMsg.Sells) > 0 {
			fmt.Printf("  Best Ask: %s @ %s\n", bookMsg.Sells[0].Size, bookMsg.Sells[0].Price)
		}
		return nil
	})

	wsClient.On(types.WSEventTypePriceChange, func(event interface{}) error {
		priceChange, ok := event.(types.WSPriceChangeMessage)
		if !ok {
			return nil
		}
		fmt.Printf("[Price Change] Asset: %s, Changes: %d\n", priceChange.AssetID, len(priceChange.Changes))
		for _, change := range priceChange.Changes {
			fmt.Printf("  %s: %s @ %s\n", change.Side, change.Size, change.Price)
		}
		return nil
	})

	if apiKey != "" {
		// User channel - subscribe to markets
		wsClient.On(types.WSEventTypeOrder, func(event interface{}) error {
			orderMsg, ok := event.(types.WSOrderMessage)
			if !ok {
				return nil
			}
			fmt.Printf("[Order Update] ID: %s, Status: %s, Price: %s, Size: %s\n",
				orderMsg.ID, string(orderMsg.Type), orderMsg.Price, orderMsg.OriginalSize)
			return nil
		})

		wsClient.On(types.WSEventTypeTrade, func(event interface{}) error {
			tradeMsg, ok := event.(types.WSTradeMessage)
			if !ok {
				return nil
			}
			fmt.Printf("[Trade] ID: %s, Price: %s, Size: %s, Status: %s\n",
				tradeMsg.ID, tradeMsg.Price, tradeMsg.Size, tradeMsg.Status)
			return nil
		})
	}

	// Connect to WebSocket
	if err := wsClient.Connect(); err != nil {
		return fmt.Errorf("failed to connect: %w", err)
	}
	defer wsClient.Disconnect()

	fmt.Println("Connected to WebSocket")

	// Subscribe
	if apiKey != "" {
		// User channel - subscribe to markets
		if err := wsClient.Subscribe([]string{conditionID}, nil); err != nil {
			return fmt.Errorf("failed to subscribe: %w", err)
		}
	} else {
		// Market channel - subscribe to assets
		if err := wsClient.Subscribe(nil, []string{tokenID}); err != nil {
			return fmt.Errorf("failed to subscribe: %w", err)
		}
	}

	fmt.Println("Subscribed to updates. Listening for 30 seconds...")

	// Wait for interrupt signal or timeout
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	select {
	case <-sigChan:
		fmt.Println("\nReceived interrupt signal")
	case <-time.After(30 * time.Second):
		fmt.Println("\nTimeout reached")
	}

	return nil
}

func createOrderExample(client *clob.Client, privateKey string) error {
	if privateKey == "" {
		return fmt.Errorf("private key required for creating orders")
	}

	// Create signer
	signer, err := auth.NewEIP712Signer(privateKey, int64(types.ChainIDPolygon))
	if err != nil {
		return fmt.Errorf("failed to create signer: %w", err)
	}

	// Create order builder
	builder := clob.NewOrderBuilder(client, signer, types.SignatureTypeEOA)

	// Example: Create a small limit order
	// Note: This is just an example - the token ID and parameters should be validated
	orderArgs := types.OrderArgs{
		TokenID:    "1234567890", // Replace with actual token ID
		Price:      0.50,
		Size:       10.0,
		Side:       types.SideBuy,
		FeeRateBps: 0,
		Nonce:      0,
	}

	fmt.Printf("Creating order: %+v\n", orderArgs)

	order, err := builder.CreateOrder(orderArgs)
	if err != nil {
		return fmt.Errorf("failed to create order: %w", err)
	}

	fmt.Printf("Order created successfully:\n")
	orderJSON, _ := json.MarshalIndent(order, "", "  ")
	fmt.Printf("%s\n", string(orderJSON))

	// Note: To actually place the order, you need API key credentials
	// resp, err := client.CreateOrder(ctx, *order, types.OrderTypeGTC)
	// if err != nil {
	//     return fmt.Errorf("failed to place order: %w", err)
	// }
	// fmt.Printf("Order placed: %+v\n", resp)

	return nil
}

func boolPtr(b bool) *bool {
	return &b
}
