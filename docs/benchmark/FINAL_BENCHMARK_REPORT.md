# Final Benchmark Report

## Environment

- Go: 1.27.4 (project toolchain)
- OS: Windows amd64
- CPU: Intel(R) Core(TM) Ultra 7 270K Plus
- RAM: host resource audit approximately 24 GB
- Redis benchmark: NOT RUN (no Redis runtime; BLOCKED)
- PostgreSQL throughput benchmark: NOT RUN as a capacity claim; integration tests verify correctness only

## Measured local benchmarks

Command: go test ./internal/ratelimit -run '^$' -bench . -benchmem -count=1

| Algorithm | ns/op | B/op | allocs/op | Interpretation |
|---|---:|---:|---:|---|
| In-memory Token Bucket | 12.59 | 0 | 0 | Local mutex path |
| In-memory Sliding Window | 14.29 | 3 | 0 | Local mutex + hit slice |
| Redis Lua Sliding Window | UNKNOWN | UNKNOWN | UNKNOWN | No Redis runtime; not fabricated |

## Reliability comparison

In-memory limiters have lower local latency but are process-local. Redis Lua is designed for cross-process atomic state, at the cost of network latency and Redis availability. PostgreSQL scheduling provides durability and recovery semantics, at the cost of database I/O; no throughput number is claimed without a controlled capacity run.

These numbers are local microbenchmarks, not production SLOs or proof of universal optimization.
