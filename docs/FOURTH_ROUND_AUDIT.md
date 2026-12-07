# Fourth-round audit

## Scope

审计了 auth、governance、scheduler、ratelimit、interceptor、tracing、audit、middleware、gateway、migrations、tests 和 scripts。未修改原始 go-zero 框架源码。

## Findings and actions

| Area | Finding | Action / status |
|---|---|---|
| Redis fallback | Eval error previously returned immediate deny | Fixed: Eval failure now uses the configured local SlidingWindow fallback; tests added |
| Outbox lifecycle | Claim existed without acknowledgement/retry/recovery operations | Added MarkPublished, Retry and RecoverExpired; real PostgreSQL test passed |
| Transaction boundary | Needed explicit rollback evidence | Added rollback test proving task is not visible after failed transaction |
| SQL safety | Repository uses parameterized SQL and short transactions | VERIFIED by code review and live PostgreSQL tests |
| Tenant isolation | JWT tenant is checked by Authorize; RPC identity is propagated via metadata | VERIFIED at unit/in-process interceptor level; full multi-process chain remains PARTIAL |
| Refresh replay | Hash-only storage and transactional rotation prevent old-token replay | VERIFIED in memory and PostgreSQL tests |
| Goroutines/context | Tests use bounded contexts; no new background goroutine introduced | No leak found in reviewed scope |
| Configuration | Gateway secret is now required by run script; .env is ignored | IMPLEMENTED in PowerShell workflow |

## Environment boundaries

- Redis executable/instance unavailable: live Redis tests BLOCKED; no image or tool downloaded.
- CGO_ENABLED=0 and no GCC/Clang/MSVC: Race Detector BLOCKED.
- etcd Watch/config adapter: NOT_IMPLEMENTED.
- Full independent-process/Docker service deployment: PARTIAL.

No professional third-party security audit is claimed.
