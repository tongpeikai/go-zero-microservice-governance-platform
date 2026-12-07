# Benchmark Report

Command: `go test -bench . -benchmem ./internal/ratelimit`

Environment: Windows amd64, CPU reported as Intel Core Ultra 7 270K Plus, 24 logical CPUs.

| Benchmark | Result |
|---|---:|
| Token bucket | 12.65 ns/op, 0 B/op, 0 allocs/op |
| Sliding window | 14.26 ns/op, 2 B/op, 0 allocs/op |

These are local microbenchmarks of the in-memory algorithms only. They are not Redis Lua or multi-process throughput measurements.

Status: VERIFIED for the recorded local run; external-store performance remains NOT_IMPLEMENTED. The values are a single local run, not a capacity guarantee.
