package types

import (
	"testing"
)

func TestSideValues(t *testing.T) {
	tests := []struct {
		name  string
		side  Side
		valid bool
	}{
		{"Buy side", SideBuy, true},
		{"Sell side", SideSell, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if string(tt.side) == "" {
				t.Error("Side is empty")
			}
		})
	}
}

func TestOrderTypeValues(t *testing.T) {
	tests := []struct {
		name  string
		ot    OrderType
		valid bool
	}{
		{"GTC order", OrderTypeGTC, true},
		{"FOK order", OrderTypeFOK, true},
		{"GTD order", OrderTypeGTD, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if string(tt.ot) == "" {
				t.Error("OrderType is empty")
			}
		})
	}
}

func TestSignatureTypeValues(t *testing.T) {
	tests := []struct {
		name  string
		st    SignatureType
		value int
	}{
		{"EOA signature", SignatureTypeEOA, 0},
		{"PolyProxy signature", SignatureTypePolyProxy, 1},
		{"PolyGnosisSafe signature", SignatureTypePolyGnosisSafe, 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if int(tt.st) != tt.value {
				t.Errorf("Expected %d, got %d", tt.value, int(tt.st))
			}
		})
	}
}

func TestGetConfig(t *testing.T) {
	t.Run("Polygon config", func(t *testing.T) {
		config := GetConfig(ChainIDPolygon)
		if config.ChainID != ChainIDPolygon {
			t.Errorf("Expected chain ID %d, got %d", ChainIDPolygon, config.ChainID)
		}
		if config.ClobEndpoint != "https://clob.polymarket.com" {
			t.Errorf("Unexpected CLOB endpoint: %s", config.ClobEndpoint)
		}
		if config.Contracts.Exchange != "0x4bFb41d5B3570DeFd03C39a9A4D8dE6Bd8B8982E" {
			t.Errorf("Unexpected exchange address: %s", config.Contracts.Exchange)
		}
	})

	t.Run("Amoy config", func(t *testing.T) {
		config := GetConfig(ChainIDAmoy)
		if config.ChainID != ChainIDAmoy {
			t.Errorf("Expected chain ID %d, got %d", ChainIDAmoy, config.ChainID)
		}
	})

	t.Run("Default config", func(t *testing.T) {
		config := GetConfig(999) // Unknown chain ID
		if config.ChainID != ChainIDPolygon {
			t.Errorf("Expected default chain ID %d, got %d", ChainIDPolygon, config.ChainID)
		}
	})
}
