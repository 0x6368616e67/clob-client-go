package clob

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/0x6368616e67/polymarket/types"
)

// CreateOrder creates a new order (must be signed via CreateAndSignOrder first)
func (c *Client) CreateOrder(ctx context.Context, order types.Order, orderType types.OrderType) (*types.PostOrderResponse, error) {
	if c.apiKeyCreds == nil {
		return nil, fmt.Errorf("API key credentials required for posting orders")
	}

	req := types.PostOrderRequest{
		Order:     order,
		OrderType: orderType,
		Owner:     c.apiKeyCreds.Key,
	}

	resp, err := c.Post(ctx, "/order", req, true)
	if err != nil {
		return nil, fmt.Errorf("failed to post order: %w", err)
	}

	var result types.PostOrderResponse
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return &result, nil
}

// GetOrder retrieves a single order by ID
func (c *Client) GetOrder(ctx context.Context, orderID string) (*types.OpenOrder, error) {
	endpoint := "/data/order/" + orderID

	resp, err := c.Get(ctx, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get order: %w", err)
	}

	var result types.OpenOrder
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return &result, nil
}

// GetOpenOrders retrieves open orders with optional filters
func (c *Client) GetOpenOrders(ctx context.Context, params types.GetOrdersParams) ([]types.OpenOrder, error) {
	queryParams := make(map[string]string)
	if params.ID != "" {
		queryParams["id"] = params.ID
	}
	if params.Market != "" {
		queryParams["market"] = params.Market
	}
	if params.AssetID != "" {
		queryParams["asset_id"] = params.AssetID
	}

	resp, err := c.Get(ctx, "/data/orders", queryParams)
	if err != nil {
		return nil, fmt.Errorf("failed to get open orders: %w", err)
	}

	var result []types.OpenOrder
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return result, nil
}

// CancelOrder cancels a single order
func (c *Client) CancelOrder(ctx context.Context, orderID string) (*types.CancelResponse, error) {
	req := types.CancelOrderRequest{
		OrderID: orderID,
	}

	resp, err := c.Delete(ctx, "/order", req, true)
	if err != nil {
		return nil, fmt.Errorf("failed to cancel order: %w", err)
	}

	var result types.CancelResponse
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return &result, nil
}

// CancelOrders cancels multiple orders
func (c *Client) CancelOrders(ctx context.Context, orderIDs []string) (*types.CancelResponse, error) {
	req := types.CancelOrdersRequest{
		OrderIDs: orderIDs,
	}

	resp, err := c.Delete(ctx, "/orders", req, true)
	if err != nil {
		return nil, fmt.Errorf("failed to cancel orders: %w", err)
	}

	var result types.CancelResponse
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return &result, nil
}

// CancelAllOrders cancels all open orders
func (c *Client) CancelAllOrders(ctx context.Context) (*types.CancelResponse, error) {
	resp, err := c.Delete(ctx, "/cancel-all", nil, true)
	if err != nil {
		return nil, fmt.Errorf("failed to cancel all orders: %w", err)
	}

	var result types.CancelResponse
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return &result, nil
}

// CancelMarketOrders cancels orders for a specific market
func (c *Client) CancelMarketOrders(ctx context.Context, market, assetID string) (*types.CancelResponse, error) {
	req := types.CancelMarketOrdersRequest{
		Market:  market,
		AssetID: assetID,
	}

	resp, err := c.Delete(ctx, "/cancel-market-orders", req, true)
	if err != nil {
		return nil, fmt.Errorf("failed to cancel market orders: %w", err)
	}

	var result types.CancelResponse
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return &result, nil
}

// IsOrderScoring checks if an order is scoring
func (c *Client) IsOrderScoring(ctx context.Context, orderID string) (*types.OrderScoring, error) {
	params := map[string]string{
		"order_id": orderID,
	}

	resp, err := c.Get(ctx, "/order-scoring", params)
	if err != nil {
		return nil, fmt.Errorf("failed to check order scoring: %w", err)
	}

	var result types.OrderScoring
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return &result, nil
}

// AreOrdersScoring checks if multiple orders are scoring
func (c *Client) AreOrdersScoring(ctx context.Context, orderIDs []string) (map[string]bool, error) {
	req := types.OrdersScoringParams{
		OrderIDs: orderIDs,
	}

	resp, err := c.Post(ctx, "/orders-scoring", req, true)
	if err != nil {
		return nil, fmt.Errorf("failed to check orders scoring: %w", err)
	}

	var result map[string]bool
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return result, nil
}
