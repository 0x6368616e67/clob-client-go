package clob

import (
	"context"
	"fmt"
	"math"
	"math/big"

	"github.com/0x6368616e67/polymarket/auth"
	"github.com/0x6368616e67/polymarket/types"
)

// OrderBuilder builds and signs orders
type OrderBuilder struct {
	client       *Client
	signer       auth.OrderSigner
	sigType      types.SignatureType
}

// NewOrderBuilder creates a new order builder
func NewOrderBuilder(client *Client, signer auth.OrderSigner, sigType types.SignatureType) *OrderBuilder {
	return &OrderBuilder{
		client:  client,
		signer:  signer,
		sigType: sigType,
	}
}

// CreateOrder creates and signs a limit order
func (ob *OrderBuilder) CreateOrder(args types.OrderArgs) (*types.Order, error) {
	if ob.signer == nil {
		return nil, fmt.Errorf("signer required for creating orders")
	}

	// Generate salt
	salt, err := generateRandomSalt()
	if err != nil {
		return nil, fmt.Errorf("failed to generate salt: %w", err)
	}

	// Get market to determine tick size
	market, err := ob.client.GetMarket(context.Background(), args.TokenID)
	if err != nil {
		return nil, fmt.Errorf("failed to get market: %w", err)
	}

	// Parse tick size
	tickSize := new(big.Float)
	tickSize.SetString(market.MinimumTickSize)

	// Round price to tick size
	price := new(big.Float).SetFloat64(args.Price)
	price = roundToTickSize(price, tickSize)

	// Calculate amounts
	makerAmount, takerAmount, err := calculateAmounts(price, args.Size, args.Side)
	if err != nil {
		return nil, fmt.Errorf("failed to calculate amounts: %w", err)
	}

	// Set expiration
	expiration := args.Expiration
	if expiration == nil {
		// Default to no expiration
		exp := 0
		expiration = &exp
	}

	// Build order
	order := &types.Order{
		Salt:       fmt.Sprintf("%d", salt),
		Maker:      ob.client.address,
		Signer:     ob.signer.GetAddress(),
		Taker:      "0x0000000000000000000000000000000000000000",
		TokenID:    args.TokenID,
		MakerAmount: makerAmount,
		TakerAmount: takerAmount,
		Expiration:  fmt.Sprintf("%d", *expiration),
		Nonce:      fmt.Sprintf("%d", args.Nonce),
		FeeRateBps:  fmt.Sprintf("%d", args.FeeRateBps),
		Side:       args.Side,
		SigType:    ob.sigType,
	}

	// Sign the order
	signature, err := ob.signOrder(order)
	if err != nil {
		return nil, fmt.Errorf("failed to sign order: %w", err)
	}
	order.Signature = signature

	return order, nil
}

// CreateMarketOrder creates and signs a market order
func (ob *OrderBuilder) CreateMarketOrder(args types.MarketOrderArgs) (*types.Order, error) {
	if ob.signer == nil {
		return nil, fmt.Errorf("signer required for creating orders")
	}

	// Generate salt
	salt, err := generateRandomSalt()
	if err != nil {
		return nil, fmt.Errorf("failed to generate salt: %w", err)
	}

	// Get current price for the token
	side := types.SideBuy
	if args.Side == types.SideSell {
		side = types.SideSell
	}

	priceResp, err := ob.client.GetPrice(context.Background(), args.TokenID, side)
	if err != nil {
		return nil, fmt.Errorf("failed to get price: %w", err)
	}

	price := new(big.Float)
	price.SetString(priceResp.Price)

	// Calculate amounts based on whether amount is in dollars or shares
	var makerAmount, takerAmount string

	if args.Side == types.SideBuy {
		// Amount is in dollars (collateral)
		// takerAmount = amount * 10^18 (USDC decimals)
		amountBigInt := new(big.Float).SetFloat64(args.Amount)
		amountBigInt.Mul(amountBigInt, big.NewFloat(1e18))

		// makerAmount = amount / price * 10^6 (outcome token decimals are 6 for CTF)
		size := new(big.Float).Quo(amountBigInt, price)
		sizeInt := new(big.Int)
		size.Mul(size, big.NewFloat(1e6)).Int(sizeInt)
		makerAmount = sizeInt.String()

		takerAmountInt := new(big.Int)
		amountBigInt.Int(takerAmountInt)
		takerAmount = takerAmountInt.String()
	} else {
		// Amount is in shares
		// makerAmount = amount * 10^6
		sizeBigInt := new(big.Float).SetFloat64(args.Amount)
		sizeBigInt.Mul(sizeBigInt, big.NewFloat(1e6))

		// takerAmount = size * price * 10^18 / 10^6 = size * price * 10^12
		value := new(big.Float).Mul(sizeBigInt, price)
		value.Mul(value, big.NewFloat(1e12))

		sizeInt := new(big.Int)
		sizeBigInt.Int(sizeInt)
		makerAmount = sizeInt.String()

		valueInt := new(big.Int)
		value.Int(valueInt)
		takerAmount = valueInt.String()
	}

	// Set expiration (market orders expire quickly)
	expiration := int64(0)

	order := &types.Order{
		Salt:        fmt.Sprintf("%d", salt),
		Maker:       ob.client.address,
		Signer:      ob.signer.GetAddress(),
		Taker:       "0x0000000000000000000000000000000000000000",
		TokenID:     args.TokenID,
		MakerAmount: makerAmount,
		TakerAmount: takerAmount,
		Expiration:  fmt.Sprintf("%d", expiration),
		Nonce:       fmt.Sprintf("%d", args.Nonce),
		FeeRateBps:  fmt.Sprintf("%d", args.FeeRateBps),
		Side:        args.Side,
		SigType:     ob.sigType,
	}

	// Sign the order
	signature, err := ob.signOrder(order)
	if err != nil {
		return nil, fmt.Errorf("failed to sign order: %w", err)
	}
	order.Signature = signature

	return order, nil
}

// signOrder signs an order using the configured signer
func (ob *OrderBuilder) signOrder(order *types.Order) (string, error) {
	return ob.signer.SignOrder(&orderWrapper{order: order})
}

// roundToTickSize rounds a price to the specified tick size
func roundToTickSize(price, tickSize *big.Float) *big.Float {
	// Divide by tick size
	quotient := new(big.Float).Quo(price, tickSize)

	// Round to nearest integer
	rounded, _ := quotient.Float64()
	roundedFloat := new(big.Float).SetFloat64(math.Round(rounded))

	// Multiply back by tick size
	result := new(big.Float).Mul(roundedFloat, tickSize)
	return result
}

// calculateAmounts calculates maker and taker amounts for an order
func calculateAmounts(price *big.Float, size float64, side types.Side) (makerAmount, takerAmount string, err error) {
	// Outcome tokens have 6 decimals, USDC has 18 decimals
	sizeFloat := new(big.Float).SetFloat64(size)

	if side == types.SideBuy {
		// BUY: giving USDC, receiving outcome tokens
		// takerAmount = size * price * 10^18 (USDC to pay)
		// makerAmount = size * 10^6 (outcome tokens to receive)

		// Calculate taker amount (USDC)
		value := new(big.Float).Mul(sizeFloat, price)
		value.Mul(value, big.NewFloat(1e18))

		// Calculate maker amount (outcome tokens)
		sizeInt := new(big.Int)
		sizeFloat.Mul(sizeFloat, big.NewFloat(1e6)).Int(sizeInt)
		makerAmount = sizeInt.String()

		valueInt := new(big.Int)
		value.Int(valueInt)
		takerAmount = valueInt.String()
	} else {
		// SELL: giving outcome tokens, receiving USDC
		// makerAmount = size * 10^6 (outcome tokens to give)
		// takerAmount = size * price * 10^18 (USDC to receive)

		// Calculate maker amount (outcome tokens)
		sizeInt := new(big.Int)
		sizeFloat.Mul(sizeFloat, big.NewFloat(1e6)).Int(sizeInt)
		makerAmount = sizeInt.String()

		// Calculate taker amount (USDC)
		value := new(big.Float).Mul(sizeFloat, price)
		value.Mul(value, big.NewFloat(1e18))

		valueInt := new(big.Int)
		value.Int(valueInt)
		takerAmount = valueInt.String()
	}

	return makerAmount, takerAmount, nil
}

// orderWrapper wraps an Order to implement OrderSignable interface
type orderWrapper struct {
	order *types.Order
}

func (w *orderWrapper) GetSalt() string         { return w.order.Salt }
func (w *orderWrapper) GetMaker() string        { return w.order.Maker }
func (w *orderWrapper) GetSigner() string       { return w.order.Signer }
func (w *orderWrapper) GetTaker() string        { return w.order.Taker }
func (w *orderWrapper) GetTokenID() string      { return w.order.TokenID }
func (w *orderWrapper) GetMakerAmount() string  { return w.order.MakerAmount }
func (w *orderWrapper) GetTakerAmount() string  { return w.order.TakerAmount }
func (w *orderWrapper) GetExpiration() string   { return w.order.Expiration }
func (w *orderWrapper) GetNonce() string        { return w.order.Nonce }
func (w *orderWrapper) GetFeeRateBps() string   { return w.order.FeeRateBps }
func (w *orderWrapper) GetSide() string         { return string(w.order.Side) }
func (w *orderWrapper) GetSignatureType() int   { return int(w.order.SigType) }
