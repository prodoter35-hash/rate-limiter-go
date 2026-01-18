package nethttp

import (
	"net/http"
	"testname"
	"time"
)

type RateLimiterOptions struct {
	TokenSupplyInterval time.Duration
	MaxTokens           int
	OnTooManyRequests   http.Handler
	KeyExtractor        func(*http.Request) string
	KeyTTL              time.Duration
	CleanupInterval     time.Duration
	ShardsAmount        int
}

func New(config RateLimiterOptions) (*testname.Limiter, error) {
	return testname.New(testname.RateLimiterOptions{
		TokenSupplyInterval: config.TokenSupplyInterval,
		MaxTokens:           config.MaxTokens,
		OnTooManyRequests:   config.OnTooManyRequests,
		KeyExtractor:        config.KeyExtractor,
		KeyTTL:              config.KeyTTL,
		CleanupInterval:     config.CleanupInterval,
		ShardsAmount:        config.ShardsAmount,
	})
}
