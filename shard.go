package testname

import (
	"sync"
	"time"
)

type shard struct {
	mu      sync.Mutex
	buckets map[uint64]bucket
	_       [48]byte
}

func (s *shard) allow(key uint64, cost int64, rateNanos int64, maxTokens int64) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	b, ok := s.buckets[key]

	if !ok {
		s.buckets[key] = bucket{tokens: maxTokens, lastCalled: time.Now().UnixNano()}
		b = s.buckets[key]
	}

	allowed := b.allow(cost, rateNanos, maxTokens)
	s.buckets[key] = b

	return allowed
}
