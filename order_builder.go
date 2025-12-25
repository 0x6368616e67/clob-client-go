package polymarket

import (
	"crypto/rand"
	"fmt"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/math"
	"github.com/ethereum/go-ethereum/signer/core/apitypes"
)

// SignatureType represents the signature type
type SignatureType int

const (
	SignatureTypeEOA         SignatureType = 0 // Externally Owned Account
	SignatureTypePolyProxy   SignatureType = 1 // Polymarket Proxy
	SignatureTypePolyGnosis  SignatureType = 2 // Polymarket Gnosis Safe
)

// OrderBuilder handles order creation and signing
type OrderBuilder struct {
	signer    *Signer
	sigType   SignatureType
	funder    string
	chainID   int
}

// NewOrderBuilder creates a new order builder
func NewOrderBuilder(signer *Signer, sigType SignatureType, funder string) *OrderBuilder {
	builder := &OrderBuilder{
		signer:  signer,
		sigType: sigType,
		chainID: signer.ChainID(),
	}

	if funder == "" {
		builder.funder = signer.Address()
	} else {
		builder.funder = funder
	}

	return builder
}

// OrderData represents order data for signing
type OrderData struct {
	Maker          string         `json:"maker"`
	Taker          string         `json:"taker"`
	TokenID        string         `json:"tokenId"`
	MakerAmount    string         `json:"makerAmount"`
	TakerAmount    string         `json:"takerAmount"`
	Side           Side           `json:"side"`
	FeeRateBPS     string         `json:"feeRateBps"`
	Nonce          string         `json:"nonce"`
	Signer         string         `json:"signer"`
	Expiration     string         `json:"expiration"`
	SignatureType  SignatureType  `json:"signatureType"`
}

// GetOrderAmounts calculates the maker and taker amounts for a limit order
func (ob *OrderBuilder) GetOrderAmounts(side Side, size, price float64, roundConfig RoundConfig) (Side, string, string, error) {
	rawPrice := RoundNormal(price, roundConfig.Price)

	if side == SideBuy {
		// BUY order: taker gets tokens, maker pays USDC
		rawTakerAmt := RoundDown(size, roundConfig.Size)

		rawMakerAmt := rawTakerAmt * rawPrice
		if DecimalPlaces(rawMakerAmt) > roundConfig.Amount {
			rawMakerAmt = RoundUp(rawMakerAmt, roundConfig.Amount+4)
			if DecimalPlaces(rawMakerAmt) > roundConfig.Amount {
				rawMakerAmt = RoundDown(rawMakerAmt, roundConfig.Amount)
			}
		}

		makerAmount := ToTokenDecimals(rawMakerAmt)
		takerAmount := ToTokenDecimals(rawTakerAmt)

		return SideBuy, fmt.Sprintf("%d", makerAmount), fmt.Sprintf("%d", takerAmount), nil
	} else if side == SideSell {
		// SELL order: taker pays USDC, maker gets tokens
		rawMakerAmt := RoundDown(size, roundConfig.Size)

		rawTakerAmt := rawMakerAmt * rawPrice
		if DecimalPlaces(rawTakerAmt) > roundConfig.Amount {
			rawTakerAmt = RoundUp(rawTakerAmt, roundConfig.Amount+4)
			if DecimalPlaces(rawTakerAmt) > roundConfig.Amount {
				rawTakerAmt = RoundDown(rawTakerAmt, roundConfig.Amount)
			}
		}

		makerAmount := ToTokenDecimals(rawMakerAmt)
		takerAmount := ToTokenDecimals(rawTakerAmt)

		return SideSell, fmt.Sprintf("%d", makerAmount), fmt.Sprintf("%d", takerAmount), nil
	}

	return "", "", "", fmt.Errorf("invalid side: %s", side)
}

// GetMarketOrderAmounts calculates the maker and taker amounts for a market order
func (ob *OrderBuilder) GetMarketOrderAmounts(side Side, amount, price float64, roundConfig RoundConfig) (Side, string, string, error) {
	rawPrice := RoundNormal(price, roundConfig.Price)

	if side == SideBuy {
		// BUY market order: pay USDC, get tokens
		rawMakerAmt := RoundDown(amount, roundConfig.Size)
		rawTakerAmt := rawMakerAmt / rawPrice

		if DecimalPlaces(rawTakerAmt) > roundConfig.Amount {
			rawTakerAmt = RoundUp(rawTakerAmt, roundConfig.Amount+4)
			if DecimalPlaces(rawTakerAmt) > roundConfig.Amount {
				rawTakerAmt = RoundDown(rawTakerAmt, roundConfig.Amount)
			}
		}

		makerAmount := ToTokenDecimals(rawMakerAmt)
		takerAmount := ToTokenDecimals(rawTakerAmt)

		return SideBuy, fmt.Sprintf("%d", makerAmount), fmt.Sprintf("%d", takerAmount), nil
	} else if side == SideSell {
		// SELL market order: pay tokens, get USDC
		rawMakerAmt := RoundDown(amount, roundConfig.Size)

		rawTakerAmt := rawMakerAmt * rawPrice
		if DecimalPlaces(rawTakerAmt) > roundConfig.Amount {
			rawTakerAmt = RoundUp(rawTakerAmt, roundConfig.Amount+4)
			if DecimalPlaces(rawTakerAmt) > roundConfig.Amount {
				rawTakerAmt = RoundDown(rawTakerAmt, roundConfig.Amount)
			}
		}

		makerAmount := ToTokenDecimals(rawMakerAmt)
		takerAmount := ToTokenDecimals(rawTakerAmt)

		return SideSell, fmt.Sprintf("%d", makerAmount), fmt.Sprintf("%d", takerAmount), nil
	}

	return "", "", "", fmt.Errorf("invalid side: %s", side)
}

// CreateOrder creates and signs a limit order
func (ob *OrderBuilder) CreateOrder(args OrderArgs, options CreateOrderOptions) (*SignedOrder, error) {
	side, makerAmount, takerAmount, err := ob.GetOrderAmounts(
		args.Side,
		args.Size,
		args.Price,
		GetRoundingConfig(options.TickSize),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get order amounts: %w", err)
	}

	data := OrderData{
		Maker:         ob.funder,
		Taker:         args.Taker,
		TokenID:       args.TokenID,
		MakerAmount:   makerAmount,
		TakerAmount:   takerAmount,
		Side:          side,
		FeeRateBPS:    fmt.Sprintf("%d", args.FeeRateBPS),
		Nonce:         fmt.Sprintf("%d", args.Nonce),
		Signer:        ob.signer.Address(),
		Expiration:    fmt.Sprintf("%d", args.Expiration),
		SignatureType: ob.sigType,
	}

	// Get contract config
	config, err := GetContractConfig(ob.chainID, options.NegRisk)
	if err != nil {
		return nil, fmt.Errorf("failed to get contract config: %w", err)
	}

	return ob.buildSignedOrder(data, config.Exchange)
}

// CreateMarketOrder creates and signs a market order
func (ob *OrderBuilder) CreateMarketOrder(args MarketOrderArgs, options CreateOrderOptions) (*SignedOrder, error) {
	side, makerAmount, takerAmount, err := ob.GetMarketOrderAmounts(
		args.Side,
		args.Amount,
		args.Price,
		GetRoundingConfig(options.TickSize),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get market order amounts: %w", err)
	}

	data := OrderData{
		Maker:         ob.funder,
		Taker:         args.Taker,
		TokenID:       args.TokenID,
		MakerAmount:   makerAmount,
		TakerAmount:   takerAmount,
		Side:          side,
		FeeRateBPS:    fmt.Sprintf("%d", args.FeeRateBPS),
		Nonce:         fmt.Sprintf("%d", args.Nonce),
		Signer:        ob.signer.Address(),
		Expiration:    "0", // Market orders expire immediately
		SignatureType: ob.sigType,
	}

	// Get contract config
	config, err := GetContractConfig(ob.chainID, options.NegRisk)
	if err != nil {
		return nil, fmt.Errorf("failed to get contract config: %w", err)
	}

	return ob.buildSignedOrder(data, config.Exchange)
}

// buildSignedOrder builds and signs an order
func (ob *OrderBuilder) buildSignedOrder(data OrderData, exchangeAddr string) (*SignedOrder, error) {
	// Create salt (random 256-bit value)
	saltBytes := make([]byte, 32)
	if _, err := rand.Read(saltBytes); err != nil {
		return nil, fmt.Errorf("failed to generate salt: %w", err)
	}
	salt := "0x" + common.Bytes2Hex(saltBytes)

	// Create typed data for EIP-712 signing
	typedData, err := ob.createOrderTypedData(data, exchangeAddr, salt)
	if err != nil {
		return nil, fmt.Errorf("failed to create typed data: %w", err)
	}

	// Hash and sign
	hash, _, err := apitypes.TypedDataAndHash(typedData)
	if err != nil {
		return nil, fmt.Errorf("failed to hash typed data: %w", err)
	}

	signature, err := ob.signer.Sign(hash)
	if err != nil {
		return nil, fmt.Errorf("failed to sign order: %w", err)
	}

	// Build signed order
	order := &SignedOrder{
		Salt:          salt,
		Maker:         data.Maker,
		Taker:         data.Taker,
		TokenID:       data.TokenID,
		MakerAmount:   data.MakerAmount,
		TakerAmount:   data.TakerAmount,
		Side:          data.Side,
		Expiration:    data.Expiration,
		Nonce:         data.Nonce,
		FeeRateBPS:    data.FeeRateBPS,
		Signer:        data.Signer,
		Signature:     signature,
		SignatureType: int(data.SignatureType),
	}

	return order, nil
}

// createOrderTypedData creates EIP-712 typed data for order signing
func (ob *OrderBuilder) createOrderTypedData(data OrderData, exchangeAddr, salt string) (apitypes.TypedData, error) {
	return apitypes.TypedData{
		Types: apitypes.Types{
			"EIP712Domain": []apitypes.Type{
				{Name: "name", Type: "string"},
				{Name: "version", Type: "string"},
				{Name: "chainId", Type: "uint256"},
				{Name: "verifyingContract", Type: "address"},
			},
			"Order": []apitypes.Type{
				{Name: "salt", Type: "uint256"},
				{Name: "maker", Type: "address"},
				{Name: "taker", Type: "address"},
				{Name: "tokenId", Type: "uint256"},
				{Name: "makerAmount", Type: "uint256"},
				{Name: "takerAmount", Type: "uint256"},
				{Name: "side", Type: "uint8"},
				{Name: "expiration", Type: "uint256"},
				{Name: "nonce", Type: "uint256"},
				{Name: "feeRateBps", Type: "uint256"},
				{Name: "signer", Type: "address"},
				{Name: "signatureType", Type: "uint8"},
			},
		},
		PrimaryType: "Order",
		Domain: apitypes.TypedDataDomain{
			Name:              "Polymarket CLOB",
			Version:           "1",
			ChainId:           math.NewHexOrDecimal256(int64(ob.chainID)),
			VerifyingContract: exchangeAddr,
		},
		Message: apitypes.TypedDataMessage{
			"salt":           salt,
			"maker":          data.Maker,
			"taker":          data.Taker,
			"tokenId":        data.TokenID,
			"makerAmount":    data.MakerAmount,
			"takerAmount":    data.TakerAmount,
			"side":           map[Side]int{SideBuy: 0, SideSell: 1}[data.Side],
			"expiration":     data.Expiration,
			"nonce":          data.Nonce,
			"feeRateBps":     data.FeeRateBPS,
			"signer":         data.Signer,
			"signatureType":  data.SignatureType,
		},
	}, nil
}

// CalculateBuyMarketPrice calculates the price for a buy market order
func (ob *OrderBuilder) CalculateBuyMarketPrice(positions []OrderSummary, amountToMatch float64, orderType OrderType) (float64, error) {
	if len(positions) == 0 {
		return 0, fmt.Errorf("no match")
	}

	sum := 0.0
	for i := len(positions) - 1; i >= 0; i-- {
		price := parseFloat(positions[i].Price)
		size := parseFloat(positions[i].Size)
		sum += price * size
		if sum >= amountToMatch {
			return price, nil
		}
	}

	if orderType == OrderTypeFOK {
		return 0, fmt.Errorf("no match")
	}

	return parseFloat(positions[0].Price), nil
}

// CalculateSellMarketPrice calculates the price for a sell market order
func (ob *OrderBuilder) CalculateSellMarketPrice(positions []OrderSummary, amountToMatch float64, orderType OrderType) (float64, error) {
	if len(positions) == 0 {
		return 0, fmt.Errorf("no match")
	}

	sum := 0.0
	for i := len(positions) - 1; i >= 0; i-- {
		size := parseFloat(positions[i].Size)
		sum += size
		if sum >= amountToMatch {
			return parseFloat(positions[i].Price), nil
		}
	}

	if orderType == OrderTypeFOK {
		return 0, fmt.Errorf("no match")
	}

	return parseFloat(positions[0].Price), nil
}

// SigType returns the signature type
func (ob *OrderBuilder) SigType() SignatureType {
	return ob.sigType
}
