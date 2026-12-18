package main

import (
	"sync"
	"sync/atomic"
	"testing"
)

// go test -bench . -cpu 1,4,16

func BenchmarkAtomicInt64(b *testing.B) {
	var n atomic.Int64
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			n.Add(1)
		}
	})
}

func BenchmarkSyncCounter(b *testing.B) {
	var n sync.Counter[int64]
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			n.Add(1)
		}
	})
}
