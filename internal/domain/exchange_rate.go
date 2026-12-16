package domain

import (
	"context"
	"time"
)

// ExchangeRateProvider resolves an exchange rate between two currencies for a given date.
type ExchangeRateProvider interface {
	GetRate(ctx context.Context, fromCurrency, toCurrency string, date time.Time) (float64, error)
}
