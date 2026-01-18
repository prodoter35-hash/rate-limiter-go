package testname

import (
	"math/rand"
	"time"
)

func janitor(l *Limiter) {
	const processLimit = 100
	ticker := time.NewTicker(l.config.CleanupInterval)

	for {
		<-ticker.C

		shard := &l.shards[rand.Intn(l.config.ShardsAmount)]

		for {
			processed := 0
			cleared := 0

			shard.mu.Lock()

			for k, b := range shard.buckets {
				now := time.Now().UnixNano()

				if now-b.lastCalled > l.config.KeyTTL.Nanoseconds() {
					delete(shard.buckets, k)
					cleared++
				}
				processed++

				if processed >= processLimit {
					break
				}
			}

			shard.mu.Unlock()

			if processed < processLimit || cleared < (processLimit/4) {
				break
			}
		}
	}
}
