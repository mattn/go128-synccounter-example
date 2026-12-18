# go128-synccounter-example

An example of **`sync.Counter`**, a sharded counter added in Go 1.28
(golang/go#80645).

`sync.Counter[T]` (T is `int64`, `uint64`, or `float64`) is optimized for
frequent concurrent `Add` calls and infrequent `Value` calls. Each P updates
its own cache-line-aligned shard, so `Add` does not contend across CPUs.
`Value` sums the shards and costs time proportional to `GOMAXPROCS`.
The zero value is ready to use.

```go
var requests sync.Counter[int64]

requests.Add(1)
fmt.Println(requests.Value())
```

```sh
go run .
# => requests: 1000000
# => latency total: 3.75
```

## Benchmark

```sh
go test -bench . -cpu 1,4,16
```

Result on AMD Ryzen 7 7735HS (go1.28-devel):

| CPUs | atomic.Int64 | sync.Counter |
|-----:|-------------:|-------------:|
|    1 |      3.1 ns  |      8.5 ns  |
|    4 |     27.4 ns  |      2.7 ns  |
|   16 |     24.8 ns  |      2.0 ns  |

Under contention `sync.Counter` is about 12x faster, but it is slower than a
plain atomic when there is no contention. Use it for hot, shared counters
(metrics, statistics), not as a general replacement for `atomic.Int64`.
