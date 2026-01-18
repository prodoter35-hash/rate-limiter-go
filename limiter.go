package testname

import (
	"errors"
	"net/http"
	"time"
)

var (
	ErrInvalidMaxTokens    = errors.New("config.MaxTokens is below or equal 0")
	ErrInvalidShardsAmount = errors.New("config.ShardsAmount should be a power of two")
)

type RateLimiterOptions struct {
	TokenSupplyInterval time.Duration
	MaxTokens           int
	OnTooManyRequests   http.Handler
	KeyExtractor        func(*http.Request) string
	KeyTTL              time.Duration
	CleanupInterval     time.Duration
	ShardsAmount        int

	rateNanos    int64
	shardsAmount uint64
	maxTokens    int64
}

type Limiter struct {
	config RateLimiterOptions
	shards []shard
}

func New(config RateLimiterOptions) (*Limiter, error) {
	if config.MaxTokens <= 0 {
		return nil, ErrInvalidMaxTokens
	}

	if !isPowerOfTwo(config.ShardsAmount) {
		return nil, ErrInvalidShardsAmount
	}

	lim := &Limiter{
		config: config,
		shards: make([]shard, config.ShardsAmount),
	}

	for i := range config.ShardsAmount {
		lim.shards[i] = shard{
			buckets: make(map[uint64]bucket),
		}
	}

	lim.config.rateNanos = config.TokenSupplyInterval.Nanoseconds()
	lim.config.maxTokens = int64(config.MaxTokens)
	lim.config.shardsAmount = uint64(config.ShardsAmount)

	go janitor(lim)

	return lim, nil
}

func (l *Limiter) Allow(r *http.Request, cost int64, rateNanos int64, maxTokens int64) bool {
	key := hash(l.config.KeyExtractor(r))

	shardIdx := key & (l.config.shardsAmount - 1)

	return l.shards[shardIdx].allow(key, cost, rateNanos, maxTokens)
}

func (l *Limiter) WithCost(tokens int, next http.Handler) http.Handler {
	cost := int64(tokens)

	if cost < 0 {
		cost = 0
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if l.Allow(r, cost, l.config.rateNanos, l.config.maxTokens) {
			next.ServeHTTP(w, r)
		} else {
			l.config.OnTooManyRequests.ServeHTTP(w, r)
		}
	})
}
