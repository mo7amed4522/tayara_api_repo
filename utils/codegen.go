package utils

import (
	"fmt"
	"sync"
	"sync/atomic"
)

var codeCounters sync.Map // string -> *atomic.Uint64

func SeedCode(prefix string, lastSeq uint64) {
	next := &atomic.Uint64{}
	next.Store(lastSeq + 1)
	codeCounters.Store(prefix, next)
}
func NextCode(prefix string) string {
	v, _ := codeCounters.LoadOrStore(prefix, &atomic.Uint64{})
	counter := v.(*atomic.Uint64)
	seq := counter.Add(1)
	return fmt.Sprintf("%s%d", prefix, seq)
}
