package main

import (
	"fmt"
	"sync"
)

// The zero value of sync.Counter is ready to use.
// Type argument may be int64, uint64, float64 (or types based on them).
var requests sync.Counter[int64]

func main() {
	var wg sync.WaitGroup
	for range 100 {
		wg.Go(func() {
			for range 10000 {
				// Add only touches a per-P shard, so it does not contend
				// across CPUs like atomic.Int64.Add does.
				requests.Add(1)
			}
		})
	}
	wg.Wait()

	// Value sums the shards (cost is proportional to GOMAXPROCS),
	// so it is meant to be called infrequently.
	fmt.Println("requests:", requests.Value()) // => requests: 1000000

	var latency sync.Counter[float64]
	latency.Add(1.5)
	latency.Add(2.25)
	fmt.Println("latency total:", latency.Value()) // => latency total: 3.75
}
