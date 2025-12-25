package polymarket

import (
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// ParseRawOrderbookSummary parses raw orderbook summary from API response
func ParseRawOrderbookSummary(raw map[string]interface{}) (*OrderBookSummary, error) {
	summary := &OrderBookSummary{}

	if market, ok := raw["market"].(string); ok {
		summary.Market = market
	}
	if assetID, ok := raw["asset_id"].(string); ok {
		summary.AssetID = assetID
	}
	if timestamp, ok := raw["timestamp"].(string); ok {
		summary.Timestamp = timestamp
	}
	if minOrderSize, ok := raw["min_order_size"].(string); ok {
		summary.MinOrderSize = minOrderSize
	}
	if negRisk, ok := raw["neg_risk"].(bool); ok {
		summary.NegRisk = negRisk
	}
	if tickSize, ok := raw["tick_size"].(string); ok {
		summary.TickSize = tickSize
	}
	if hash, ok := raw["hash"].(string); ok {
		summary.Hash = hash
	}

	// Parse bids
	if bidsRaw, ok := raw["bids"].([]interface{}); ok {
		for _, bid := range bidsRaw {
			if bidMap, ok := bid.(map[string]interface{}); ok {
				summary.Bids = append(summary.Bids, OrderSummary{
					Price: fmt.Sprintf("%v", bidMap["price"]),
					Size:  fmt.Sprintf("%v", bidMap["size"]),
				})
			}
		}
	}

	// Parse asks
	if asksRaw, ok := raw["asks"].([]interface{}); ok {
		for _, ask := range asksRaw {
			if askMap, ok := ask.(map[string]interface{}); ok {
				summary.Asks = append(summary.Asks, OrderSummary{
					Price: fmt.Sprintf("%v", askMap["price"]),
					Size:  fmt.Sprintf("%v", askMap["size"]),
				})
			}
		}
	}

	return summary, nil
}

// GenerateOrderbookSummaryHash generates a hash for the orderbook summary
func GenerateOrderbookSummaryHash(orderbook *OrderBookSummary) (string, error) {
	// Create a copy without hash
	orderbookCopy := *orderbook
	orderbookCopy.Hash = ""

	// Get JSON
	jsonStr, err := orderbookCopy.JSON()
	if err != nil {
		return "", err
	}

	// Generate SHA1 hash
	h := sha1.New()
	h.Write([]byte(jsonStr))
	hash := hex.EncodeToString(h.Sum(nil))

	// Set hash
	orderbook.Hash = hash

	return hash, nil
}

// RoundDown rounds down to specified significant digits
func RoundDown(x float64, sigDigits int) float64 {
	multiplier := math.Pow(10, float64(sigDigits))
	return math.Floor(x*multiplier) / multiplier
}

// RoundNormal rounds to specified significant digits
func RoundNormal(x float64, sigDigits int) float64 {
	multiplier := math.Pow(10, float64(sigDigits))
	return math.Round(x*multiplier) / multiplier
}

// RoundUp rounds up to specified significant digits
func RoundUp(x float64, sigDigits int) float64 {
	multiplier := math.Pow(10, float64(sigDigits))
	return math.Ceil(x*multiplier) / multiplier
}

// ToTokenDecimals converts a float to token decimals (6 decimals for USDC)
func ToTokenDecimals(x float64) int {
	f := math.Pow(10, 6) * x
	if DecimalPlaces(f) > 0 {
		f = RoundNormal(f, 0)
	}
	return int(f)
}

// DecimalPlaces returns the number of decimal places in a float
func DecimalPlaces(x float64) int {
	str := fmt.Sprintf("%f", x)
	str = strings.TrimRight(str, "0")
	if idx := strings.Index(str, "."); idx != -1 {
		return len(str) - idx - 1
	}
	return 0
}

// GetRoundingConfig returns the rounding configuration for a given tick size
func GetRoundingConfig(tickSize TickSize) RoundConfig {
	configs := map[TickSize]RoundConfig{
		TickSize01:    {Price: 1, Size: 2, Amount: 3},
		TickSize001:   {Price: 2, Size: 2, Amount: 4},
		TickSize0001:  {Price: 3, Size: 2, Amount: 5},
		TickSize00001: {Price: 4, Size: 2, Amount: 6},
	}
	return configs[tickSize]
}

// ParseUnits converts a decimal string to smallest units (like wei for ETH)
func ParseUnits(value string, decimals int) (int, error) {
	if strings.Contains(value, ".") {
		parts := strings.Split(value, ".")
		integerPart := parts[0]
		decimalPart := parts[1]

		// Pad or truncate decimal part to match decimals
		if len(decimalPart) > decimals {
			decimalPart = decimalPart[:decimals]
		} else {
			for len(decimalPart) < decimals {
				decimalPart += "0"
			}
		}

		result := integerPart + decimalPart
		return strconv.Atoi(result)
	}

	// No decimal part
	valueInt, err := strconv.Atoi(value)
	if err != nil {
		return 0, err
	}
	return valueInt * int(math.Pow(10, float64(decimals))), nil
}

// ToCamelCase converts snake_case to camelCase
func ToCamelCase(snakeStr string) string {
	parts := strings.Split(snakeStr, "_")
	for i := 1; i < len(parts); i++ {
		if len(parts[i]) > 0 {
			parts[i] = strings.ToUpper(parts[i][:1]) + parts[i][1:]
		}
	}
	return strings.Join(parts, "")
}

// UnwrapJSONResponse unwraps a JSON response to a map
func UnwrapJSONResponse(data []byte) (map[string]interface{}, error) {
	var result map[string]interface{}
	err := json.Unmarshal(data, &result)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// UnwrapJSONResponseToList unwraps a JSON response to a list
func UnwrapJSONResponseToList(data []byte) ([]interface{}, error) {
	var result []interface{}
	err := json.Unmarshal(data, &result)
	if err != nil {
		return nil, err
	}
	return result, nil
}
