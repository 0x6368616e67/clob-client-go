package clob

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/0x6368616e67/polymarket/types"
)

// GetMarkets retrieves available CLOB markets (paginated)
func (c *Client) GetMarkets(ctx context.Context, nextCursor string) (*types.MarketsResponse, error) {
	endpoint := "/markets"
	if nextCursor != "" {
		endpoint += "?next_cursor=" + nextCursor
	}

	resp, err := c.Get(ctx, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get markets: %w", err)
	}

	var result types.MarketsResponse
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return &result, nil
}

// GetSamplingMarkets retrieves available CLOB markets that have rewards enabled
func (c *Client) GetSamplingMarkets(ctx context.Context, nextCursor string) (*types.MarketsResponse, error) {
	endpoint := "/sampling-markets"
	if nextCursor != "" {
		endpoint += "?next_cursor=" + nextCursor
	}

	resp, err := c.Get(ctx, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get sampling markets: %w", err)
	}

	var result types.MarketsResponse
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return &result, nil
}

// GetSimplifiedMarkets retrieves available CLOB markets in reduced schema
func (c *Client) GetSimplifiedMarkets(ctx context.Context, nextCursor string) (*types.SimplifiedMarketsResponse, error) {
	endpoint := "/simplified-markets"
	if nextCursor != "" {
		endpoint += "?next_cursor=" + nextCursor
	}

	resp, err := c.Get(ctx, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get simplified markets: %w", err)
	}

	var result types.SimplifiedMarketsResponse
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return &result, nil
}

// GetSamplingSimplifiedMarkets retrieves simplified markets with rewards enabled
func (c *Client) GetSamplingSimplifiedMarkets(ctx context.Context, nextCursor string) (*types.SimplifiedMarketsResponse, error) {
	endpoint := "/sampling-simplified-markets"
	if nextCursor != "" {
		endpoint += "?next_cursor=" + nextCursor
	}

	resp, err := c.Get(ctx, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get sampling simplified markets: %w", err)
	}

	var result types.SimplifiedMarketsResponse
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return &result, nil
}

// GetMarket retrieves a single CLOB market by condition ID
func (c *Client) GetMarket(ctx context.Context, conditionID string) (*types.Market, error) {
	endpoint := "/markets/" + conditionID

	resp, err := c.Get(ctx, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get market: %w", err)
	}

	var result struct {
		Market types.Market `json:"market"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return &result.Market, nil
}
