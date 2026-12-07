# Own Contributions

原始 go-zero 框架及其已有实现不计入本项目个人贡献。本文件只记录本独立示例新增的代码、机制和证据。

| 贡献 | 原生能力 | 本项目独立设计与代码 | 核心机制 | 测试证据 | 状态与限制 |
|---|---|---|---|---|---|
| PostgreSQL 并发任务领取 | go-zero 不提供本项目任务仓储 | `internal/scheduler/persistent.go`、`migrations/001_initial.sql` | 事务内 `SELECT ... FOR UPDATE SKIP LOCKED`，状态转换、Lease、Heartbeat、过期回收 | 独立库 `gzmp_third_round`，24 个任务、6 个并发 Worker，无重复有效领取 | VERIFIED；更大规模故障编排仍 PARTIAL |
| Worker Lease 与恢复 | 框架不提供任务 Lease 语义 | `SQLRepository.Heartbeat`、`RecoverExpired`、`Fail` | Lease 到期回收、重试计数和失败状态持久化 | PostgreSQL 任务集成通过 | VERIFIED（恢复 SQL）；真实进程崩溃/重启编排 PARTIAL |
| Transactional Outbox | go-zero 不提供本项目业务事件表和状态机 | `internal/scheduler/outbox.go`、`outbox_events` 表 | 业务事务内写入事件，事务领取并标记 PUBLISHING | 独立 PostgreSQL 真实写入与领取通过 | VERIFIED（数据库闭环）；外部消息队列与发布确认未集成，PARTIAL |
| zRPC/gRPC 身份传播 | 框架提供可扩展 RPC/interceptor 基础 | `internal/interceptor/identity.go`、`grpc_integration_test.go` | Metadata 注入/提取、服务端拦截器写入 Context、缺失身份拒绝 | bufconn 真实 Server/Client 调用与拦截器注册通过 | VERIFIED；尚未形成完整多进程 Gateway→多个独立服务部署 |
| Trace Context | 框架提供基础上下文扩展点 | `internal/tracing/propagation.go` | HTTP/gRPC trace、tenant、request 字段传播 | HTTP/gRPC propagation 单测通过 | VERIFIED；无外部 OTel Collector 展示 |
| Refresh Token 安全轮换 | 框架不提供本项目会话存储策略 | `internal/auth/refresh.go`、`postgres_refresh_integration_test.go` | 原文不落库，仅 SHA-256 hash；事务轮换、撤销、重放拒绝、并发单赢家 | PostgreSQL 持久化/轮换/重放与并发测试通过 | VERIFIED；生产密钥管理、设备策略仍需深化 |
| Redis Lua 限流适配器 | 框架不提供租户/用户/接口配额脚本 | `internal/ratelimit/redis_lua.go` | Lua 原子滑动窗口、动态参数、故障回退 | 脚本与 fallback 可测试；本机无 Redis runtime | IMPLEMENTED；真实 Redis 集成 BLOCKED |
| 审计哈希链 | 框架不提供本项目审计完整性模型 | `internal/audit/integrity.go` | 前一事件 hash 链接当前事件，校验篡改 | 哈希链篡改检测测试通过 | VERIFIED；提供篡改证据，不等于不可变存储 |
| 第四轮可靠性与 Windows 工程化 | go-zero 不提供本项目脚本生命周期和 Outbox 业务状态机 | `internal/scheduler/outbox.go`、`internal/ratelimit/redis_lua.go`、`scripts/*.ps1` | Outbox ack/retry/recovery、Redis 错误降级、配置/健康检查/记录 PID 的安全启动停止 | PostgreSQL rollback/retry/ack 测试、Redis fallback 模拟测试、脚本静态审计 | IMPLEMENTED；Redis live、进程崩溃编排和完整多进程部署仍 BLOCKED/PARTIAL |

## 贡献边界

- 没有修改原始 go-zero 框架源码；仅在独立示例模块中使用其扩展点。
- `etcd` Watch/config adapter 未实现，状态为 NOT_IMPLEMENTED。
- Race Detector 因本机 CGO/GCC 条件不可用，状态为 BLOCKED。
- 完整生产化部署（多进程服务发现、外部消息队列、Redis/OTel/Prometheus/Grafana）状态为 PARTIAL。
