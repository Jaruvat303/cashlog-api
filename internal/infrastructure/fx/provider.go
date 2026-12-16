package fx

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/Jaruvat303/cashlog/internal/domain"
	"github.com/Jaruvat303/cashlog/pkg/logger"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

const (
	defaultBaseURL        = "https://api.frankfurter.app"
	defaultHTTPTimeout    = 5 * time.Second
	defaultCacheTTL       = 24 * time.Hour
	defaultFallbackUSDTHB = 34.0
)

// RateCache stores daily exchange rates (e.g. in Redis) to avoid repeated external API calls.
type RateCache interface {
	GetRate(ctx context.Context, key string) (float64, bool, error)
	SetRate(ctx context.Context, key string, rate float64, ttl time.Duration) error
}

// RedisRateCache adapts *redis.Client to RateCache.
type RedisRateCache struct {
	rdb *redis.Client
}

func NewRedisRateCache(rdb *redis.Client) *RedisRateCache {
	if rdb == nil {
		return nil
	}
	return &RedisRateCache{rdb: rdb}
}

func (c *RedisRateCache) GetRate(ctx context.Context, key string) (float64, bool, error) {
	val, err := c.rdb.Get(ctx, key).Result()
	if err == redis.Nil {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	rate, err := strconv.ParseFloat(val, 64)
	if err != nil {
		return 0, false, err
	}
	return rate, true, nil
}

func (c *RedisRateCache) SetRate(ctx context.Context, key string, rate float64, ttl time.Duration) error {
	return c.rdb.Set(ctx, key, strconv.FormatFloat(rate, 'f', 6, 64), ttl).Err()
}

type frankfurterResponse struct {
	Rates map[string]float64 `json:"rates"`
}

// FrankfurterProvider fetches daily FX rates from Frankfurter API with Redis caching and USD->THB fallback.
type FrankfurterProvider struct {
	baseURL        string
	httpClient     *http.Client
	cache          RateCache
	fallbackUSDTHB float64
	log            logger.Logger
}

func NewFrankfurterProvider(cache RateCache, fallbackUSDTHB float64, appLogger logger.Logger) domain.ExchangeRateProvider {
	return NewFrankfurterProviderWithBaseURL(defaultBaseURL, nil, cache, fallbackUSDTHB, appLogger)
}

func NewFrankfurterProviderWithBaseURL(baseURL string, httpClient *http.Client, cache RateCache, fallbackUSDTHB float64, appLogger logger.Logger) domain.ExchangeRateProvider {
	if baseURL == "" {
		baseURL = defaultBaseURL
	}
	if httpClient == nil {
		httpClient = &http.Client{Timeout: defaultHTTPTimeout}
	}
	if fallbackUSDTHB <= 0 {
		fallbackUSDTHB = defaultFallbackUSDTHB
	}
	if appLogger == nil {
		appLogger = logger.NewNopLogger()
	}

	return &FrankfurterProvider{
		baseURL:        strings.TrimRight(baseURL, "/"),
		httpClient:     httpClient,
		cache:          cache,
		fallbackUSDTHB: fallbackUSDTHB,
		log:            appLogger,
	}
}

func (p *FrankfurterProvider) GetRate(ctx context.Context, fromCurrency, toCurrency string, date time.Time) (float64, error) {
	from := strings.ToUpper(strings.TrimSpace(fromCurrency))
	to := strings.ToUpper(strings.TrimSpace(toCurrency))

	if from == "" || to == "" || from == to {
		return 1.0, nil
	}

	if date.IsZero() {
		date = time.Now()
	}
	dateKey := date.Format("2006-01-02")
	cacheKey := fmt.Sprintf("fx:%s:%s:%s", from, to, dateKey)

	log := logger.Ctx(ctx)
	if log == nil {
		log = p.log
	}

	if p.cache != nil {
		cachedRate, hit, err := p.cache.GetRate(ctx, cacheKey)
		if err != nil {
			log.Warn("failed to read fx rate from cache",
				zap.String("cache_key", cacheKey),
				zap.Error(err),
			)
		} else if hit && cachedRate > 0 {
			return cachedRate, nil
		}
	}

	rate, err := p.fetchRate(ctx, from, to)
	if err != nil {
		if from == "USD" && to == "THB" && p.fallbackUSDTHB > 0 {
			log.Warn("failed to fetch fx rate from API, using fallback rate",
				zap.String("from", from),
				zap.String("to", to),
				zap.Float64("fallback_rate", p.fallbackUSDTHB),
				zap.Error(err),
			)
			return p.fallbackUSDTHB, nil
		}
		return 0, err
	}

	if p.cache != nil {
		if cacheErr := p.cache.SetRate(ctx, cacheKey, rate, defaultCacheTTL); cacheErr != nil {
			log.Warn("failed to write fx rate to cache",
				zap.String("cache_key", cacheKey),
				zap.Float64("rate", rate),
				zap.Error(cacheErr),
			)
		}
	}

	return rate, nil
}

func (p *FrankfurterProvider) fetchRate(ctx context.Context, from, to string) (float64, error) {
	endpoint := fmt.Sprintf("%s/latest?from=%s&to=%s",
		p.baseURL,
		url.QueryEscape(from),
		url.QueryEscape(to),
	)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return 0, fmt.Errorf("create fx request: %w", err)
	}

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return 0, fmt.Errorf("fetch fx rate: %w", err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("fx API returned unexpected status: %d", resp.StatusCode)
	}

	var payload frankfurterResponse
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return 0, fmt.Errorf("decode fx response: %w", err)
	}

	rate, ok := payload.Rates[to]
	if !ok || rate <= 0 {
		return 0, fmt.Errorf("fx rate for %s->%s not found or invalid", from, to)
	}

	return rate, nil
}
