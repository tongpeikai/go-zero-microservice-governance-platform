# Known Limitations

| 项目 | 状态 | 说明 |
|---|---|---|
| PostgreSQL 任务仓储 | VERIFIED | 独立数据库 `gzmp_third_round`；24 任务/6 Worker 的 `SKIP LOCKED` 领取通过。故障/重启编排仍 PARTIAL。 |
| Transactional Outbox | VERIFIED / PARTIAL | 数据库事务写入与领取 VERIFIED；外部消息队列、发布确认、消费幂等闭环未集成，整体生产化 PARTIAL。 |
| gRPC 身份传播 | VERIFIED | 真实 in-process Server/Client interceptor 调用通过；尚未形成完整多进程部署。 |
| Refresh Token | VERIFIED | Hash 存储、持久化、轮换、撤销、重放拒绝和并发单赢家均有测试；密钥管理/设备策略仍需深化。 |
| Redis Lua | BLOCKED | 适配器已实现，但本机无 Redis runtime，未伪造运行结果。 |
| Race Detector | BLOCKED | `go test -race ./...` 需要 CGO；本机 CGO/GCC 条件不可用。 |
| etcd Watch | NOT_IMPLEMENTED | 未实现，未声称有运行验证。 |
| 完整生产化部署 | PARTIAL | 外部 OTel、Prometheus/Grafana、服务发现、多进程 RPC、消息队列尚未形成完整部署。 |

哈希链提供篡改检测证据，不等于不可变存储或合规审计归档。

第四轮新增边界：Outbox 明确为至少一次投递；外部消费者幂等和真实进程崩溃编排仍 PARTIAL。Redis 只在 fallback 模拟层验证，真实 Redis 仍 BLOCKED。Windows 脚本不会自动安装工具或停止未记录进程。
