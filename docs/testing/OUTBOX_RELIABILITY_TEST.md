# Outbox Reliability Test

## Test target

PostgreSQL database gzmp_third_round only. Existing enterprise_agent data and containers were not modified.

## Cases

| Case | Method | Result |
|---|---|---|
| Atomic business rollback | Begin transaction, write task, rollback, query task | VERIFIED: task not visible |
| Initial claim | Two-phase SQL claim with FOR UPDATE SKIP LOCKED | VERIFIED |
| Publisher failure | Claim as publisher-1, call Retry, reclaim as publisher-2 | VERIFIED |
| Successful acknowledgement | MarkPublished by current worker | VERIFIED |
| Concurrent claim | 6 workers over 24 tasks | VERIFIED: no duplicate valid lease |
| Duplicate delivery semantics | Repository exposes at-least-once claim; consumer idempotency must use event ID | PARTIAL: no external broker consumer is included |
| Crash recovery | RecoverExpired SQL exists; live process kill orchestration not run | PARTIAL |

## Interpretation

This is at-least-once delivery, not exactly-once. A publisher may deliver an event and crash before acknowledgement; consumers must deduplicate by event ID. No result is represented as a Kafka or other broker test.

Command used:

    $env:GZMP_TEST_DATABASE_URL='postgres://.../gzmp_third_round'
    go test ./internal/scheduler -run 'TestPostgres' -count=1 -v
