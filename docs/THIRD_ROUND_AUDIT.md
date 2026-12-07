# Third-round audit

## Actual state before this round

| Module | Before round | Evidence |
|---|---|---|
| `scheduler/persistent.go` | SQL contract only | no driver or live DB test |
| `scheduler/outbox.go` | SQL claim contract only | no publisher/runtime test |
| `interceptor/identity.go` | helper/unit interceptor | no actual server call |
| `tracing/propagation.go` | HTTP/gRPC helper | unit-only |
| `ratelimit/redis_lua.go` | adapter/script skeleton | no Redis runtime |
| `audit/integrity.go` | hash chain | in-memory unit test |
| `auth` | JWT and in-memory refresh hash material | no durable rotation |

## Third-round state

- PostgreSQL driver: existing `pgx/v5` dependency reused; independent database `gzmp_third_round` was created in the existing PostgreSQL container, without touching `enterprise_agent`.
- PostgreSQL migration: executed successfully against the dedicated database.
- Concurrent task claims: real `pgx` integration test passed with 24 tasks and 6 workers; no duplicate claim observed.
- Outbox transaction/claim: real PostgreSQL test passed.
- Refresh token SQL persistence/rotation/replay: real PostgreSQL test passed; only hashes are stored.
- zRPC/gRPC identity: actual in-process gRPC server/client call with registered interceptor passed.
- Redis Lua: implementation exists, but no Redis executable/instance is available; runtime status BLOCKED.
- Race detector: CGO is disabled and GCC is unavailable; status BLOCKED.

The dedicated database is test infrastructure only. No existing project container was stopped, changed, or repointed.
