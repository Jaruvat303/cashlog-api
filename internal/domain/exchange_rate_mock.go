package domain

import (
	"context"
	"time"

	"github.com/stretchr/testify/mock"
)

type ExchangeRateProviderMock struct {
	mock.Mock
}

func (m *ExchangeRateProviderMock) GetRate(ctx context.Context, fromCurrency, toCurrency string, date time.Time) (float64, error) {
	args := m.Called(ctx, fromCurrency, toCurrency, date)
	return args.Get(0).(float64), args.Error(1)
}
