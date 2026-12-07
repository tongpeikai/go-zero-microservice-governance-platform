# Go-Zero Microservice Governance Platform

独立的 Go-zero 微服务治理平台示例，不修改原始 go-zero 框架源码。项目增加多租户 JWT/RBAC、PostgreSQL 持久化任务、Transactional Outbox、gRPC 身份与 Trace 传播、Redis Lua 限流适配器、Refresh Token 安全轮换和审计哈希链。

## 架构

```text
HTTP Client -> Gateway/JWT/RBAC -> gRPC 身份与 Trace -> 服务边界
                                      |-> PostgreSQL 任务 / Outbox / 审计
                                      |-> Redis Lua 限流（可选）
```

## PowerShell 快速开始

```powershell
cd examples/go-zero-microservice-governance-platform
$env:GZMP_JWT_SECRET='local-secret-at-least-16-bytes'
.\scripts\setup.ps1
.\scripts\test_all.ps1
.\scripts\run_gateway.ps1
# 另一个 PowerShell 窗口
.\scripts\health_check.ps1
```

使用独立 PostgreSQL 数据库时设置 `GZMP_DATABASE_URL` 后运行 `.\scripts\migrate.ps1`。不要提交 `.env` 或真实凭据。

## 六项核心贡献

1. PostgreSQL `SKIP LOCKED` 并发领取、Worker Lease、Heartbeat 与恢复。
2. Transactional Outbox 数据库一致性和至少一次领取边界。
3. gRPC Metadata/Interceptor 的租户与用户身份传播。
4. Token Bucket、Sliding Window 和带降级的 Redis Lua 原子限流适配器。
5. JWT、Hash-only Refresh Token 轮换/重放检测与审计 SHA-256 哈希链。
6. Windows PowerShell 工程化脚本和证据驱动文档。

## 验证边界

VERIFIED：模块校验、vet/build/unit 测试、隔离 PostgreSQL 任务/Outbox/Refresh 集成、in-process gRPC、Trace 传播和审计篡改检测。

BLOCKED：Redis 真实集成、Race Detector（CGO/GCC 不可用）。

NOT_IMPLEMENTED：etcd Watch/config adapter。

PARTIAL：完整多进程/Docker 生产部署、外部 MQ、OTel/Prometheus/Grafana。

详见 `docs/FOURTH_ROUND_REPORT.md`、`docs/SECURITY_REVIEW.md`、`docs/benchmark/FINAL_BENCHMARK_REPORT.md` 和 `docs/KNOWN_LIMITATIONS.md`。
