package gamma

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/0x6368616e67/polymarket/types"
)

// Client is the Gamma API client
type Client struct {
	httpClient    *http.Client
	gammaEndpoint string
}

// ClientConfig represents the configuration for creating a new Gamma client
type ClientConfig struct {
	GammaEndpoint   string
	RequestTimeout  time.Duration
}

// NewClient creates a new Gamma API client
func NewClient(config ClientConfig) *Client {
	if config.GammaEndpoint == "" {
		config.GammaEndpoint = "https://gamma-api.polymarket.com"
	}

	if config.RequestTimeout == 0 {
		config.RequestTimeout = 30 * time.Second
	}

	return &Client{
		httpClient: &http.Client{
			Timeout: config.RequestTimeout,
		},
		gammaEndpoint: config.GammaEndpoint,
	}
}

// doRequest performs an HTTP request
func (c *Client) doRequest(ctx context.Context, method, endpoint string, params map[string]string) ([]byte, error) {
	var reqURL string
	if len(params) > 0 {
		query := url.Values{}
		for k, v := range params {
			query.Add(k, v)
		}
		reqURL = c.gammaEndpoint + endpoint + "?" + query.Encode()
	} else {
		reqURL = c.gammaEndpoint + endpoint
	}

	req, err := http.NewRequestWithContext(ctx, method, reqURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode >= 400 {
		return respBody, fmt.Errorf("request failed with status %d: %s", resp.StatusCode, string(respBody))
	}

	return respBody, nil
}

// Get performs a GET request
func (c *Client) Get(ctx context.Context, endpoint string, params map[string]string) ([]byte, error) {
	return c.doRequest(ctx, http.MethodGet, endpoint, params)
}

// GetMarkets retrieves markets from the Gamma API
func (c *Client) GetMarkets(ctx context.Context, params types.MarketsQueryParams) ([]types.GammaMarket, error) {
	queryParams := c.buildMarketsQuery(params)

	resp, err := c.Get(ctx, "/markets", queryParams)
	if err != nil {
		return nil, fmt.Errorf("failed to get markets: %w", err)
	}

	var result types.GammaMarketsResponse
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return result.Markets, nil
}

// buildMarketsQuery builds query parameters for markets endpoint
func (c *Client) buildMarketsQuery(params types.MarketsQueryParams) map[string]string {
	query := make(map[string]string)

	if params.Limit > 0 {
		query["limit"] = fmt.Sprintf("%d", params.Limit)
	}
	if params.Offset > 0 {
		query["offset"] = fmt.Sprintf("%d", params.Offset)
	}
	if params.Order != "" {
		query["order"] = params.Order
	}
	if params.Ascending {
		query["ascending"] = "true"
	}
	if params.Archived != nil {
		if *params.Archived {
			query["archived"] = "true"
		} else {
			query["archived"] = "false"
		}
	}
	if params.Active != nil {
		if *params.Active {
			query["active"] = "true"
		} else {
			query["active"] = "false"
		}
	}
	if params.Closed != nil {
		if *params.Closed {
			query["closed"] = "true"
		} else {
			query["closed"] = "false"
		}
	}
	for _, id := range params.IDs {
		query["id"] = fmt.Sprintf("%d", id)
	}
	for _, slug := range params.Slugs {
		query["slug"] = slug
	}
	for _, tokenID := range params.ClobTokenIDs {
		query["clob_token_ids"] = tokenID
	}
	for _, conditionID := range params.ConditionIDs {
		query["condition_ids"] = conditionID
	}
	if params.LiquidityNumMin != nil {
		query["liquidity_num_min"] = fmt.Sprintf("%f", *params.LiquidityNumMin)
	}
	if params.LiquidityNumMax != nil {
		query["liquidity_num_max"] = fmt.Sprintf("%f", *params.LiquidityNumMax)
	}
	if params.VolumeNumMin != nil {
		query["volume_num_min"] = fmt.Sprintf("%f", *params.VolumeNumMin)
	}
	if params.VolumeNumMax != nil {
		query["volume_num_max"] = fmt.Sprintf("%f", *params.VolumeNumMax)
	}
	if params.StartDateMin != nil {
		query["start_date_min"] = params.StartDateMin.Format(time.RFC3339)
	}
	if params.StartDateMax != nil {
		query["start_date_max"] = params.StartDateMax.Format(time.RFC3339)
	}
	if params.EndDateMin != nil {
		query["end_date_min"] = params.EndDateMin.Format(time.RFC3339)
	}
	if params.EndDateMax != nil {
		query["end_date_max"] = params.EndDateMax.Format(time.RFC3339)
	}
	if params.TagID != nil {
		query["tag_id"] = fmt.Sprintf("%d", *params.TagID)
	}
	if params.RelatedTags != nil {
		if *params.RelatedTags {
			query["related_tags"] = "true"
		} else {
			query["related_tags"] = "false"
		}
	}

	return query
}

// GetEvents retrieves events from the Gamma API
func (c *Client) GetEvents(ctx context.Context, params types.EventsQueryParams) ([]types.GammaEvent, error) {
	queryParams := c.buildEventsQuery(params)

	resp, err := c.Get(ctx, "/events", queryParams)
	if err != nil {
		return nil, fmt.Errorf("failed to get events: %w", err)
	}

	var result types.GammaEventsResponse
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return result.Events, nil
}

// buildEventsQuery builds query parameters for events endpoint
func (c *Client) buildEventsQuery(params types.EventsQueryParams) map[string]string {
	query := make(map[string]string)

	if params.Limit > 0 {
		query["limit"] = fmt.Sprintf("%d", params.Limit)
	}
	if params.Offset > 0 {
		query["offset"] = fmt.Sprintf("%d", params.Offset)
	}
	if params.Order != "" {
		query["order"] = params.Order
	}
	if params.Ascending {
		query["ascending"] = "true"
	}
	for _, id := range params.IDs {
		query["id"] = fmt.Sprintf("%d", id)
	}
	for _, slug := range params.Slugs {
		query["slug"] = slug
	}
	if params.Archived != nil {
		if *params.Archived {
			query["archived"] = "true"
		} else {
			query["archived"] = "false"
		}
	}
	if params.Active != nil {
		if *params.Active {
			query["active"] = "true"
		} else {
			query["active"] = "false"
		}
	}
	if params.Closed != nil {
		if *params.Closed {
			query["closed"] = "true"
		} else {
			query["closed"] = "false"
		}
	}
	if params.LiquidityMin != nil {
		query["liquidity_min"] = fmt.Sprintf("%f", *params.LiquidityMin)
	}
	if params.LiquidityMax != nil {
		query["liquidity_max"] = fmt.Sprintf("%f", *params.LiquidityMax)
	}
	if params.VolumeMin != nil {
		query["volume_min"] = fmt.Sprintf("%f", *params.VolumeMin)
	}
	if params.VolumeMax != nil {
		query["volume_max"] = fmt.Sprintf("%f", *params.VolumeMax)
	}
	if params.StartDateMin != nil {
		query["start_date_min"] = params.StartDateMin.Format(time.RFC3339)
	}
	if params.StartDateMax != nil {
		query["start_date_max"] = params.StartDateMax.Format(time.RFC3339)
	}
	if params.EndDateMin != nil {
		query["end_date_min"] = params.EndDateMin.Format(time.RFC3339)
	}
	if params.EndDateMax != nil {
		query["end_date_max"] = params.EndDateMax.Format(time.RFC3339)
	}
	if params.Tag != "" {
		query["tag"] = params.Tag
	}
	if params.TagID != nil {
		query["tag_id"] = fmt.Sprintf("%d", *params.TagID)
	}
	if params.RelatedTags != nil {
		if *params.RelatedTags {
			query["related_tags"] = "true"
		} else {
			query["related_tags"] = "false"
		}
	}
	if params.TagSlug != "" {
		query["tag_slug"] = params.TagSlug
	}

	return query
}
