package websocket

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/0x6368616e67/polymarket/auth"
	"github.com/0x6368616e67/polymarket/types"
)

// EventHandler is a function that handles WebSocket events
type EventHandler func(event interface{}) error

// Client represents a WebSocket client for Polymarket
type Client struct {
	conn            *websocket.Conn
	url             string
	apiKeyCreds     *auth.ApiKeyCreds
	subscribedMarkets map[string]bool
	subscribedAssets map[string]bool
	channelType     types.ChannelType
	eventHandlers   map[types.WebSocketEventType][]EventHandler
	mu              sync.RWMutex
	ctx             context.Context
	cancel          context.CancelFunc
	wg              sync.WaitGroup
	pingInterval    time.Duration
}

// ClientConfig represents the configuration for creating a new WebSocket client
type ClientConfig struct {
	URL          string
	ApiKeyCreds  *auth.ApiKeyCreds
	ChannelType  types.ChannelType
	PingInterval time.Duration
}

// NewClient creates a new WebSocket client
func NewClient(config ClientConfig) *Client {
	ctx, cancel := context.WithCancel(context.Background())

	if config.PingInterval == 0 {
		config.PingInterval = 30 * time.Second
	}

	if config.URL == "" {
		config.URL = "wss://ws-subscriptions-clob.polymarket.com/ws"
	}

	return &Client{
		url:             config.URL,
		apiKeyCreds:     config.ApiKeyCreds,
		channelType:     config.ChannelType,
		subscribedMarkets: make(map[string]bool),
		subscribedAssets: make(map[string]bool),
		eventHandlers:   make(map[types.WebSocketEventType][]EventHandler),
		ctx:             ctx,
		cancel:          cancel,
		pingInterval:    config.PingInterval,
	}
}

// Connect establishes a WebSocket connection
func (c *Client) Connect() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.conn != nil {
		return fmt.Errorf("already connected")
	}

	dialer := websocket.DefaultDialer
	dialer.HandshakeTimeout = 10 * time.Second

	conn, _, err := dialer.Dial(c.url, nil)
	if err != nil {
		return fmt.Errorf("failed to connect: %w", err)
	}

	c.conn = conn

	// Start read and write loops
	c.wg.Add(1)
	go c.readLoop()

	return nil
}

// Disconnect closes the WebSocket connection
func (c *Client) Disconnect() error {
	c.mu.Lock()

	if c.conn == nil {
		c.mu.Unlock()
		return nil
	}

	conn := c.conn
	c.conn = nil
	c.mu.Unlock()

	// Cancel context
	c.cancel()

	// Close connection
	err := conn.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""))
	if err != nil {
		return fmt.Errorf("failed to send close message: %w", err)
	}

	// Wait for loops to finish
	c.wg.Wait()

	// Close connection
	conn.Close()

	return nil
}

// Subscribe subscribes to the configured channel
func (c *Client) Subscribe(markets []string, assetIDs []string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.conn == nil {
		return fmt.Errorf("not connected")
	}

	msg := types.WSSubscriptionMessage{
		Type:     c.channelType,
		Markets:  markets,
		AssetIDs: assetIDs,
	}

	if c.apiKeyCreds != nil && c.channelType == types.ChannelTypeUser {
		msg.Auth = &types.WSAuthCredentials{
			APIKey:     c.apiKeyCreds.Key,
			Secret:     c.apiKeyCreds.Secret,
			Passphrase: c.apiKeyCreds.Passphrase,
		}
	}

	data, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("failed to marshal subscription message: %w", err)
	}

	err = c.conn.WriteMessage(websocket.TextMessage, data)
	if err != nil {
		return fmt.Errorf("failed to send subscription message: %w", err)
	}

	// Track subscriptions
	for _, m := range markets {
		c.subscribedMarkets[m] = true
	}
	for _, a := range assetIDs {
		c.subscribedAssets[a] = true
	}

	return nil
}

// On registers an event handler for a specific event type
func (c *Client) On(eventType types.WebSocketEventType, handler EventHandler) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.eventHandlers[eventType] = append(c.eventHandlers[eventType], handler)
}

// readLoop reads messages from the WebSocket connection
func (c *Client) readLoop() {
	defer c.wg.Done()

	for {
		select {
		case <-c.ctx.Done():
			return
		default:
		}

		c.mu.RLock()
		conn := c.conn
		c.mu.RUnlock()

		if conn == nil {
			return
		}

		conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		messageType, data, err := conn.ReadMessage()
		if err != nil {
			if websocket.IsCloseError(err, websocket.CloseNormalClosure, websocket.CloseGoingAway) {
				return
			}
			// Handle other errors (reconnect logic could be added here)
			continue
		}

		if messageType == websocket.PingMessage {
			conn.WriteMessage(websocket.PongMessage, nil)
			continue
		}

		if messageType == websocket.TextMessage {
			c.handleMessage(data)
		}
	}
}

// handleMessage handles an incoming WebSocket message
func (c *Client) handleMessage(data []byte) {
	// Try to determine event type
	var baseMsg struct {
		EventType string `json:"event_type"`
	}

	if err := json.Unmarshal(data, &baseMsg); err != nil {
		return
	}

	eventType := types.WebSocketEventType(baseMsg.EventType)

	c.mu.RLock()
	handlers := c.eventHandlers[eventType]
	c.mu.RUnlock()

	var event interface{}
	var err error

	switch eventType {
	case types.WSEventTypeTrade:
		var tradeMsg types.WSTradeMessage
		err = json.Unmarshal(data, &tradeMsg)
		event = tradeMsg
	case types.WSEventTypeOrder:
		var orderMsg types.WSOrderMessage
		err = json.Unmarshal(data, &orderMsg)
		event = orderMsg
	case types.WSEventTypeBook:
		var bookMsg types.WSBookMessage
		err = json.Unmarshal(data, &bookMsg)
		event = bookMsg
	case types.WSEventTypePriceChange:
		var priceChangeMsg types.WSPriceChangeMessage
		err = json.Unmarshal(data, &priceChangeMsg)
		event = priceChangeMsg
	case types.WSEventTypeTickSizeChange:
		var tickSizeMsg types.WSTickSizeChangeMessage
		err = json.Unmarshal(data, &tickSizeMsg)
		event = tickSizeMsg
	}

	if err != nil {
		return
	}

	// Call handlers
	for _, handler := range handlers {
		go func(h EventHandler) {
			_ = h(event) // Errors are logged but not propagated
		}(handler)
	}
}

// IsConnected returns whether the client is connected
func (c *Client) IsConnected() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.conn != nil
}

// GetSubscribedMarkets returns the list of subscribed markets
func (c *Client) GetSubscribedMarkets() []string {
	c.mu.RLock()
	defer c.mu.RUnlock()

	markets := make([]string, 0, len(c.subscribedMarkets))
	for m := range c.subscribedMarkets {
		markets = append(markets, m)
	}
	return markets
}

// GetSubscribedAssets returns the list of subscribed assets
func (c *Client) GetSubscribedAssets() []string {
	c.mu.RLock()
	defer c.mu.RUnlock()

	assets := make([]string, 0, len(c.subscribedAssets))
	for a := range c.subscribedAssets {
		assets = append(assets, a)
	}
	return assets
}
