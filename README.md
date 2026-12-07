# Go-Zero Microservice Governance Platform

An independent governance platform example built on the original go-zero framework without modifying framework source. It adds tenant-aware JWT/RBAC, durable PostgreSQL task scheduling, transactional outbox boundaries, gRPC identity/trace propagation, Redis Lua rate-limit adaptation, secure refresh-token rotation and tamper-evident audit chains.

## Architecture

```text
HTTP Client -> Gateway/JWT/RBAC -> gRPC identity + trace -> service boundary
                                      |-> PostgreSQL tasks / Outbox / audit
                                      |-> Redis Lua limiter (optional)
```

## Quick start (PowerShell)

```powershell
cd examples/go-zero-microservice-governance-platform
$env:GZMP_JWT_SECRET='local-secret-at-least-16-bytes'
.\scripts\setup.ps1
.\scripts\test_all.ps1
.\scripts\run_gateway.ps1
# in another shell
.\scripts\health_check.ps1
```

For an isolated PostgreSQL database set `GZMP_DATABASE_URL` and run `.\scripts\migrate.ps1`. Never commit `.env` or real credentials.

## Contributions

1. PostgreSQL `SKIP LOCKED` task claims with Worker Lease/Heartbeat/recovery.
2. Transactional Outbox database consistency and at-least-once claim boundary.
3. gRPC Metadata/interceptor tenant and user identity propagation.
4. Token Bucket, Sliding Window and Redis Lua atomic limiter adapter with fallback.
5. JWT, hash-only Refresh Token rotation/replay detection and audit SHA-256 chain.
6. Windows PowerShell engineering scripts and evidence-driven documentation.

## Verification boundary

VERIFIED: module verification, vet/build/unit tests, isolated PostgreSQL task/Outbox/refresh integration, in-process gRPC propagation, trace propagation and audit tamper detection.

BLOCKED: live Redis integration and Race Detector (CGO/GCC unavailable).

NOT_IMPLEMENTED: etcd Watch/config adapter.

PARTIAL: full multi-process/Docker production deployment, external MQ and OTel/Prometheus/Grafana.

See `docs/FOURTH_ROUND_REPORT.md`, `docs/SECURITY_REVIEW.md`, `docs/benchmark/FINAL_BENCHMARK_REPORT.md` and `docs/KNOWN_LIMITATIONS.md`.
