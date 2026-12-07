# Contributions

本独立示例在不修改 go-zero 原始框架源码的前提下，增加租户治理、持久化任务、Outbox、安全会话、限流和审计机制。

## Current evidence

- PostgreSQL：独立 `gzmp_third_round` 中 24 任务/6 Worker 的 `SKIP LOCKED` 领取、Lease SQL、Outbox 写入/领取和 Refresh Token 持久化轮换均 VERIFIED。
- gRPC 身份传播和 Trace Context：真实 in-process interceptor 调用及传播测试 VERIFIED。
- 审计哈希链篡改检测 VERIFIED。
- Redis Lua 适配器已 IMPLEMENTED，但真实 Redis runtime BLOCKED。
- etcd Watch NOT_IMPLEMENTED；Race Detector BLOCKED；完整生产化部署 PARTIAL。

详细个人贡献边界见 [OWN_CONTRIBUTIONS.md](OWN_CONTRIBUTIONS.md)，测试矩阵见 [testing/TEST_REPORT.md](testing/TEST_REPORT.md)。
