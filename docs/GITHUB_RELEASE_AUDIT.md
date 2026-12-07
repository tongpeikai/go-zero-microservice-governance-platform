# GitHub Release Audit

## Scope

审计对象为独立发布目录，不包含 go-zero-master、其他 examples、其他项目数据库或容器。

## Results

| Check | Result | Status |
|---|---|---|
| Release directory isolation | Contains only governance platform files | VERIFIED |
| Parent-module replace | Removed; uses go-zero v1.11.0 | VERIFIED |
| Module verification | go mod verify passed with local cache | VERIFIED |
| Build and tests | vet, build and test passed | VERIFIED |
| Credentials scan | No real token, password, private key, database backup or log found | VERIFIED |
| Gateway secret | Hard-coded development fallback removed; environment variable required | VERIFIED |
| Environment exclusion | .env, logs, PID file ignored | VERIFIED |
| License | MIT LICENSE copied from upstream go-zero distribution; attribution retained | VERIFIED |
| NOTICE | No separate NOTICE file exists; LICENSE is the applicable notice | IMPLEMENTED |
| GitHub CLI/auth | gh executable not found; HTTPS Git credential flow succeeded | IMPLEMENTED |
| Remote repository/push | Non-force push to origin/main succeeded | VERIFIED |

## Dependency

The release module requires github.com/zeromicro/go-zero v1.11.0, matching the locally cached upstream module used for compatibility validation. No framework source was copied into this release directory.

## Sensitive-data boundary

The release tree contains only example configuration. .env.example has placeholders; no production credentials are included. The PostgreSQL integration URL appears only in test documentation as a redacted example.

## Online acceptance

Public repository: https://github.com/tongpeikai/go-zero-microservice-governance-platform
Remote HEAD and local HEAD matched after push. GitHub page exposed README, README_CN.md, LICENSE, docs and internal directories. No go-zero-master path was present.
