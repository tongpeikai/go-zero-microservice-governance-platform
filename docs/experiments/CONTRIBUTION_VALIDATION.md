# Contribution validation experiments

| Experiment | Baseline | Added mechanism | Result |
|---|---|---|---|
| Task execution | in-memory queue | SQL lease claim/recovery | PostgreSQL `gzmp_third_round` VERIFIED in third round |
| Duplicate submit | process map | database key/repository contract | in-memory VERIFIED; DB BLOCKED |
| Rate limiting | process-local mutex | Redis sorted-set Lua | local VERIFIED; Redis BLOCKED |
| HTTP identity | bearer middleware | gRPC metadata boundary | interceptor tests VERIFIED |
| Audit integrity | append sink | chained SHA-256 evidence | tamper test VERIFIED |

No performance superiority is claimed for persistence or Redis. Their intended value is durability and cross-process consistency.
