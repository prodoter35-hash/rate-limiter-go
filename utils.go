package testname

import (
	"github.com/cespare/xxhash"
)

func hash(item string) uint64 {
	return xxhash.Sum64String(item)
}

func isPowerOfTwo(n int) bool {
	return n > 0 && n&(n-1) == 0
}
