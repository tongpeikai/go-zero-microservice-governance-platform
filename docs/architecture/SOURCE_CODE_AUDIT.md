# go-zero Source Code Audit

## Existing capabilities

- `rest` provides HTTP servers, routing, middleware hooks, request parsing, CORS/security handling and HTTP client instrumentation.
- `zrpc` provides RPC servers/clients, interceptors, service discovery resolvers, timeout/breaker/stat/tracing interceptors and context propagation primitives.
- `core` provides logx, trace, breaker, load shedding, discovery, metrics and utility packages.
- `gateway` provides gateway request parsing, descriptor sources and timeout/event handling.
- `tools/goctl` generates API/RPC/model code and includes parser, template and validation pipelines.
- `mcp` provides MCP server/types and request metadata handling.

## Extension decisions

This project uses official middleware/interceptor concepts at the application boundary and does not patch framework files. Identity middleware, policy store, scheduler, rate limiters and audit sink are new code in the independent example module. A future zrpc interceptor can call `auth.IdentityFromContext` and attach signed identity metadata; it must reject client-controlled identity headers.

## Not claimed as new

Existing go-zero tracing, breakers, load shedding, metrics, discovery and middleware mechanisms are framework capabilities. This project composes them around governance concerns; it does not claim to have invented them or silently change their semantics.
