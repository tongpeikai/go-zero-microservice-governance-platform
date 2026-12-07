# Second-round audit

## First-round quality assessment

| Area | Assessment |
|---|---|
| Auth/RBAC | IMPLEMENTED for signed JWT, tenant and permission checks; durable refresh/revocation absent |
| Governance | IMPLEMENTED for concurrent versioned memory policies; etcd runtime absent |
| Scheduler | IMPLEMENTED in memory; durable recovery was the main gap |
| Rate limiting | IMPLEMENTED single-process only; not distributed |
| Audit | IMPLEMENTED in memory with redaction; integrity chain added this round |
| Gateway/tracing | PARTIAL; no complete generated API/RPC path in first round |

The first round was genuinely implemented and tested, but intentionally deterministic and in-memory. It did not claim external service verification.

## Second-round changes

- `internal/scheduler/persistent.go`: transactional PostgreSQL-shaped repository with `FOR UPDATE SKIP LOCKED`, leases, heartbeat, completion/failure/cancel and expiry recovery.
- `internal/scheduler/outbox.go`: transactional outbox enqueue/claim contract.
- `internal/interceptor/identity.go`: gRPC metadata client/server identity boundary.
- `internal/tracing/propagation.go`: HTTP and gRPC trace/request/tenant propagation.
- `internal/ratelimit/redis_lua.go`: atomic Redis sorted-set Lua adapter with local fallback.
- `internal/audit/integrity.go`: hash-chain tamper evidence.
- `migrations/001_initial.sql`: task/outbox tables and indexes.

At the end of the second round, live PostgreSQL/Redis/etcd execution was not yet available. Third-round follow-up verified PostgreSQL in isolated `gzmp_third_round`; Redis remains BLOCKED and etcd remains NOT_IMPLEMENTED. This historical boundary is superseded by `THIRD_ROUND_REPORT.md`.
