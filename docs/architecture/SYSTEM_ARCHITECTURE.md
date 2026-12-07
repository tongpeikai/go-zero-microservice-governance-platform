# System Architecture

```mermaid
flowchart LR
  Client --> Gateway
  Gateway --> Auth[Identity/RBAC]
  Gateway --> Control[Control Plane]
  Control --> Policy[Versioned Policy Store]
  Control --> Task[Task Service]
  Task --> Worker[Worker Pool]
  Gateway --> Audit[Append-only Audit Sink]
  Gateway --> Metrics[OTel/Prometheus instrumentation]
  Policy -. future adapter .-> Etcd[(etcd)]
  Task -. future adapter .-> Redis[(Redis)]
  Task -. persistence adapter .-> PostgreSQL[(PostgreSQL)]
  Gateway --> RPC[Trusted gRPC Metadata]
  RPC --> Business[Downstream Service Interceptor]
  Task --> Outbox[Transactional Outbox]
  Outbox -. publisher .-> Events[Idempotent Event Consumer]
```

The example is deliberately an independent module and uses the parent go-zero repository through a local `replace`. Core framework code is not modified. In-memory implementations are deterministic; PostgreSQL task/Outbox/refresh integration is verified against isolated `gzmp_third_round`, while Redis live runtime remains blocked and etcd is not implemented.

## Trust boundaries

Gateway validates the bearer JWT and derives tenant/user identity from signed claims. Downstream handlers consume `auth.Identity` from context rather than trusting a client-supplied `Tenant-ID` header. Every data adapter must include tenant identity in its query predicate or transaction context.

## Concurrency model

Policy updates are serialized by an RWMutex. Token buckets and sliding windows protect state with a mutex. The scheduler uses a bounded channel, worker goroutines, context deadlines, retry limits, and a terminal dead-letter state. Production persistence must make task claims and idempotency keys transactional.

Second-round boundaries are explicit: SQL claims use short `FOR UPDATE SKIP LOCKED` transactions; gRPC metadata is emitted only after gateway authentication; Redis Lua is an adapter and is not claimed as a running Redis cluster.
