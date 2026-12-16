package usecase

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNormalizeCurrency(t *testing.T) {
	tests := []struct {
		name     string
		raw      string
		expected string
	}{
		{name: "empty defaults to THB", raw: "", expected: "THB"},
		{name: "whitespace defaults to THB", raw: "   ", expected: "THB"},
		{name: "baht symbol", raw: "฿", expected: "THB"},
		{name: "thai baht word", raw: "บาท", expected: "THB"},
		{name: "lowercase usd", raw: "usd", expected: "USD"},
		{name: "dollar symbol", raw: "$", expected: "USD"},
		{name: "US$ symbol", raw: "US$", expected: "USD"},
		{name: "other ISO code", raw: " eur ", expected: "EUR"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, normalizeCurrency(tt.raw))
		})
	}
}

func TestConvertToTHBAndBuildNote(t *testing.T) {
	tests := []struct {
		name         string
		amount       float64
		currency     string
		rate         float64
		summaryNote  string
		expectedAmt  float64
		expectedNote string
	}{
		{
			name:         "1. THB normal slip without summary note",
			amount:       350.50,
			currency:     "THB",
			rate:         0,
			summaryNote:  "",
			expectedAmt:  350.50,
			expectedNote: "",
		},
		{
			name:         "2. THB Dime gold slip keeps THB amount and summary note",
			amount:       999.69,
			currency:     "THB",
			rate:         33.98,
			summaryNote:  "ซื้อ MTS-GOLD",
			expectedAmt:  999.69,
			expectedNote: "ซื้อ MTS-GOLD",
		},
		{
			name:         "3. USD Dime US stock slip converts to THB rounded to 2 decimals with note metadata",
			amount:       8.87,
			currency:     "USD",
			rate:         33.98,
			summaryNote:  "ซื้อ TSM",
			expectedAmt:  301.40, // 8.87 * 33.98 = 301.4026 -> 301.40
			expectedNote: "ซื้อ TSM ($8.87 @33.98)",
		},
		{
			name:         "4. USD slip without summary note still records FX metadata",
			amount:       8.00,
			currency:     "usd",
			rate:         34.25,
			summaryNote:  "   ",
			expectedAmt:  274.00,
			expectedNote: "$8.00 @34.25",
		},
		{
			name:         "5. Non-USD foreign currency includes ISO code in note",
			amount:       10.00,
			currency:     "EUR",
			rate:         37.50,
			summaryNote:  "ซื้อ ETF",
			expectedAmt:  375.00,
			expectedNote: "ซื้อ ETF (10.00 EUR @37.50)",
		},
		{
			name:         "6. Zero rate does not zero out original amount",
			amount:       8.87,
			currency:     "USD",
			rate:         0,
			summaryNote:  "ซื้อ TSM",
			expectedAmt:  8.87,
			expectedNote: "ซื้อ TSM",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			amt, note := convertToTHBAndBuildNote(tt.amount, tt.currency, tt.rate, tt.summaryNote)
			assert.InDelta(t, tt.expectedAmt, amt, 0.0001)
			assert.Equal(t, tt.expectedNote, note)
		})
	}
}
