# API Surface

## Gateway

- `GET /healthz` — returns `204` when the gateway process is alive.
- `/api/*` — requires `Authorization: Bearer <JWT>`. Identity is extracted from signed claims and placed in request context.

The current example intentionally keeps the public HTTP surface small while the domain packages remain independently testable. A generated API/RPC contract should be added before exposing production endpoints.
