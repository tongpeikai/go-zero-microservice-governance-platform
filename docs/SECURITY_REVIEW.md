# Security Review

本文件是项目级代码安全审阅，不是第三方专业安全审计。

| Area | Review result | Status |
|---|---|---|
| JWT algorithm | Parser restricts tokens to HS256 and validates signature/expiry | VERIFIED |
| JWT secret | Manager rejects secrets shorter than 16 bytes; gateway script requires env secret | VERIFIED for local workflow; production secret rotation not implemented |
| Tenant isolation | Authorize compares tenant identity and permission; SQL task rows carry tenant_id | VERIFIED in tested boundaries; every future query must retain tenant predicate |
| Refresh token | Only SHA-256 hash is stored; rotation is transactional; replay returns error | VERIFIED |
| SQL injection | Repository statements are parameterized | VERIFIED by code review |
| Transactions | Task claim and Outbox claim are short transactions; rollback test passed | VERIFIED |
| Redis atomicity | Lua uses sorted-set trim/count/add/TTL in one script | IMPLEMENTED; live Redis BLOCKED |
| Redis failure | Eval errors fall back only when configured local limiter exists | VERIFIED by simulation test |
| Audit redaction | Existing audit sink redacts token/secret/password keys | VERIFIED by unit tests |
| Audit integrity | SHA-256 chain detects tampering | VERIFIED by unit tests |
| Sensitive logs | Scripts do not print token or database password | VERIFIED by review |

## Remaining risks

- HS256 secret storage/rotation is deployment responsibility.
- Hash-only refresh tokens still require operational key/session policy and expiry cleanup.
- Redis fallback is process-local and cannot preserve global quota during Redis outage.
- Full multi-process authorization and external penetration testing remain PARTIAL/BLOCKED.
