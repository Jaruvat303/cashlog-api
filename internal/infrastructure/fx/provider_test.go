package fx_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"testing"
	"time"

	"github.com/Jaruvat303/cashlog/internal/infrastructure/fx"
	"github.com/Jaruvat303/cashlog/pkg/logger"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type roundTripFunc func(req *http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func newStubClient(fn roundTripFunc) *http.Client {
	return &http.Client{Transport: fn}
}

type memoryRateCache struct {
	data    map[string]float64
	getErr  error
	setErr  error
	setCall int
}

func (m *memoryRateCache) GetRate(_ context.Context, key string) (float64, bool, error) {
	if m.getErr != nil {
		return 0, false, m.getErr
	}
	val, ok := m.data[key]
	return val, ok, nil
}

func (m *memoryRateCache) SetRate(_ context.Context, key string, rate float64, _ time.Duration) error {
	m.setCall++
	if m.setErr != nil {
		return m.setErr
	}
	if m.data == nil {
		m.data = map[string]float64{}
	}
	m.data[key] = rate
	return nil
}

func TestFrankfurterProvider_GetRate(t *testing.T) {
	ctx := context.Background()
	date := time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC)

	t.Run("1. Same currency returns 1.0 without calling cache or HTTP", func(t *testing.T) {
		provider := fx.NewFrankfurterProviderWithBaseURL("https://fx.test", nil, nil, 34.0, logger.NewNopLogger())
		rate, err := provider.GetRate(ctx, "THB", "THB", date)
		require.NoError(t, err)
		assert.Equal(t, 1.0, rate)
	})

	t.Run("2. Cache hit returns cached rate without hitting HTTP", func(t *testing.T) {
		httpCalled := false
		client := newStubClient(func(req *http.Request) (*http.Response, error) {
			httpCalled = true
			return &http.Response{
				StatusCode: http.StatusInternalServerError,
				Body:       io.NopCloser(bytes.NewBufferString("")),
			}, nil
		})

		cache := &memoryRateCache{data: map[string]float64{"fx:USD:THB:2026-12-13": 33.98}}
		provider := fx.NewFrankfurterProviderWithBaseURL("https://fx.test", client, cache, 34.0, logger.NewNopLogger())

		rate, err := provider.GetRate(ctx, "usd", "thb", date)
		require.NoError(t, err)
		assert.Equal(t, 33.98, rate)
		assert.False(t, httpCalled)
	})

	t.Run("3. Cache miss fetches from API and writes back to cache", func(t *testing.T) {
		client := newStubClient(func(req *http.Request) (*http.Response, error) {
			assert.Equal(t, "/latest", req.URL.Path)
			assert.Equal(t, "USD", req.URL.Query().Get("from"))
			assert.Equal(t, "THB", req.URL.Query().Get("to"))
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{"Content-Type": []string{"application/json"}},
				Body:       io.NopCloser(bytes.NewBufferString(`{"amount":1.0,"base":"USD","date":"2026-12-13","rates":{"THB":34.15}}`)),
			}, nil
		})

		cache := &memoryRateCache{data: map[string]float64{}}
		provider := fx.NewFrankfurterProviderWithBaseURL("https://fx.test", client, cache, 34.0, logger.NewNopLogger())

		rate, err := provider.GetRate(ctx, "USD", "THB", date)
		require.NoError(t, err)
		assert.Equal(t, 34.15, rate)
		assert.Equal(t, 1, cache.setCall)
		assert.Equal(t, 34.15, cache.data["fx:USD:THB:2026-12-13"])
	})

	t.Run("4. API failure falls back to configured USD->THB fallback rate", func(t *testing.T) {
		client := newStubClient(func(req *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusServiceUnavailable,
				Body:       io.NopCloser(bytes.NewBufferString("")),
			}, nil
		})

		cache := &memoryRateCache{getErr: errors.New("redis down")}
		provider := fx.NewFrankfurterProviderWithBaseURL("https://fx.test", client, cache, 34.50, logger.NewNopLogger())

		rate, err := provider.GetRate(ctx, "USD", "THB", date)
		require.NoError(t, err)
		assert.Equal(t, 34.50, rate)
		assert.Zero(t, cache.setCall)
	})

	t.Run("5. API failure for non-USD currency returns error", func(t *testing.T) {
		client := newStubClient(func(req *http.Request) (*http.Response, error) {
			return nil, errors.New("network timeout")
		})

		provider := fx.NewFrankfurterProviderWithBaseURL("https://fx.test", client, nil, 34.0, logger.NewNopLogger())

		rate, err := provider.GetRate(ctx, "EUR", "THB", date)
		assert.Error(t, err)
		assert.Zero(t, rate)
	})
}
