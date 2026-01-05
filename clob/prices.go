package clob

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/0x6368616e67/polymarket/types"
)

// GetOrderBook retrieves an order book for a token
func (c *Client) GetOrderBook(ctx context.Context, tokenID string) (*types.OrderBook, error) {
	resp, err := c.Get(ctx, "/book", map[string]string{"token_id": tokenID})
	if err != nil {
		return nil, fmt.Errorf("failed to get order book: %w", err)
	}

	var result types.OrderBook
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return &result, nil
}

// GetOrderBooks retrieves order books for multiple tokens
func (c *Client) GetOrderBooks(ctx context.Context, params []types.BookParams) ([]types.OrderBook, error) {
	resp, err := c.Post(ctx, "/books", params, false)
	if err != nil {
		return nil, fmt.Errorf("failed to get order books: %w", err)
	}

	var result []types.OrderBook
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return result, nil
}

// GetPrice retrieves the price for a token (best bid or ask)
func (c *Client) GetPrice(ctx context.Context, tokenID string, side types.Side) (*types.PriceResponse, error) {
	sideStr := string(side)
	if sideStr == "BUY" {
		sideStr = "buy"
	} else {
		sideStr = "sell"
	}

	resp, err := c.Get(ctx, "/price", map[string]string{
		"token_id": tokenID,
		"side":     sideStr,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get price: %w", err)
	}

	var result types.PriceResponse
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return &result, nil
}

// GetPrices retrieves prices for multiple tokens
func (c *Client) GetPrices(ctx context.Context, params []types.BookParams) (map[string]map[string]string, error) {
	resp, err := c.Post(ctx, "/prices", params, false)
	if err != nil {
		return nil, fmt.Errorf("failed to get prices: %w", err)
	}

	var result map[string]map[string]string
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return result, nil
}

// GetMidpoint retrieves the midpoint price for a token
func (c *Client) GetMidpoint(ctx context.Context, tokenID string) (*types.MidpointResponse, error) {
	resp, err := c.Get(ctx, "/midpoint", map[string]string{"token_id": tokenID})
	if err != nil {
		return nil, fmt.Errorf("failed to get midpoint: %w", err)
	}

	var result types.MidpointResponse
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return &result, nil
}

// GetMidpoints retrieves midpoint prices for multiple tokens
func (c *Client) GetMidpoints(ctx context.Context, params []types.BookParams) (map[string]string, error) {
	resp, err := c.Post(ctx, "/midpoints", params, false)
	if err != nil {
		return nil, fmt.Errorf("failed to get midpoints: %w", err)
	}

	var result map[string]string
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return result, nil
}

// GetSpread retrieves the spread for a token
func (c *Client) GetSpread(ctx context.Context, tokenID string) (*types.SpreadResponse, error) {
	resp, err := c.Get(ctx, "/spread", map[string]string{"token_id": tokenID})
	if err != nil {
		return nil, fmt.Errorf("failed to get spread: %w", err)
	}

	var result types.SpreadResponse
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return &result, nil
}

// GetSpreads retrieves spreads for multiple tokens
func (c *Client) GetSpreads(ctx context.Context, params []types.BookParams) (map[string]string, error) {
	resp, err := c.Post(ctx, "/spreads", params, false)
	if err != nil {
		return nil, fmt.Errorf("failed to get spreads: %w", err)
	}

	var result map[string]string
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return result, nil
}

// GetPriceHistory retrieves price history for a token
func (c *Client) GetPriceHistory(ctx context.Context, tokenID string, startTs, endTs int64, interval string, fidelity int) (*types.PriceHistoryResponse, error) {
	params := map[string]string{
		"market": tokenID,
	}

	if startTs > 0 {
		params["startTs"] = fmt.Sprintf("%d", startTs)
	}
	if endTs > 0 {
		params["endTs"] = fmt.Sprintf("%d", endTs)
	}
	if interval != "" {
		params["interval"] = interval
	}
	if fidelity > 0 {
		params["fidelity"] = fmt.Sprintf("%d", fidelity)
	}

	resp, err := c.Get(ctx, "/prices-history", params)
	if err != nil {
		return nil, fmt.Errorf("failed to get price history: %w", err)
	}

	var result types.PriceHistoryResponse
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return &result, nil
}
