package testname

import (
	"time"
)

type bucket struct {
	tokens     int64
	lastCalled int64
}

func (b *bucket) allow(cost int64, rateNanos int64, maxTokens int64) bool {
	now := time.Now().UnixNano()

	addTokens := (now - b.lastCalled) / rateNanos

	if addTokens > 0 {
		b.tokens += addTokens

		if b.tokens > maxTokens {
			b.tokens = maxTokens
		}

		b.lastCalled = b.lastCalled + (rateNanos * addTokens)
	}

	if b.tokens-cost >= 0 {
		b.tokens -= cost
		return true
	}

	return false
}
