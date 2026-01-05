package clob

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/0x6368616e67/polymarket/types"
)

// GetTrades retrieves trades with optional filters
func (c *Client) GetTrades(ctx context.Context, params types.TradeParams) ([]types.Trade, error) {
	queryParams := make(map[string]string)

	if params.ID != "" {
		queryParams["id"] = params.ID
	}
	if params.Taker != "" {
		queryParams["taker"] = params.Taker
	}
	if params.Maker != "" {
		queryParams["maker"] = params.Maker
	}
	if params.Market != "" {
		queryParams["market"] = params.Market
	}
	if params.Before != nil {
		queryParams["before"] = strconv.FormatInt(params.Before.Unix(), 10)
	}
	if params.After != nil {
		queryParams["after"] = strconv.FormatInt(params.After.Unix(), 10)
	}
	if params.Limit > 0 {
		queryParams["limit"] = strconv.Itoa(params.Limit)
	}

	resp, err := c.Get(ctx, "/data/trades", queryParams)
	if err != nil {
		return nil, fmt.Errorf("failed to get trades: %w", err)
	}

	var result []types.Trade
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return result, nil
}
