package usecase

import (
	"fmt"
	"math"
	"strings"
)

const baseCurrency = "THB"

// normalizeCurrency standardizes OCR currency text into a 3-letter ISO code, defaulting to THB.
func normalizeCurrency(raw string) string {
	trimmed := strings.ToUpper(strings.TrimSpace(raw))
	switch trimmed {
	case "", "฿", "BAHT", "บาท":
		return baseCurrency
	case "$", "US$", "USD$":
		return "USD"
	default:
		return trimmed
	}
}

// convertToTHBAndBuildNote converts foreign-currency slip amounts into THB (rounded to 2 decimals)
// and appends original currency metadata to the transaction note for auditability (Phase A0).
func convertToTHBAndBuildNote(amount float64, currency string, rate float64, summaryNote string) (float64, string) {
	note := strings.TrimSpace(summaryNote)
	normalized := normalizeCurrency(currency)

	if normalized == baseCurrency || amount <= 0 || rate <= 0 {
		return amount, note
	}

	thbAmount := math.Round(amount*rate*100) / 100

	var meta string
	if normalized == "USD" {
		meta = fmt.Sprintf("$%.2f @%.2f", amount, rate)
	} else {
		meta = fmt.Sprintf("%.2f %s @%.2f", amount, normalized, rate)
	}

	if note != "" {
		return thbAmount, fmt.Sprintf("%s (%s)", note, meta)
	}
	return thbAmount, meta
}
