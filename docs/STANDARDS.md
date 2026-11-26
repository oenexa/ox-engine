# OENEXA Engineering & OX Engine Platform Standards

## 1. Monorepo & Multi-Repo Governance
- **Go Workspace:** All Go services (`ox-engine`, `ox-api`, `ox-identity`, `ox-repository`, `ox-workflow`, `ox-runner`, `ox-security`, `ox-evidence`, `ox-governance`, `ox-monitor`, `ox-agent`) are unified via `go.work` at the root.
- **Law 7 Ceiling:** Every source file must be strictly `< 385` lines of code.
- **Law 6 Zero-Mock:** Tests must use deterministic in-memory or containerized real implementations—never mocks.

## 2. Shared Library Standards (`ox-engine/pkg`)
- **Events (`pkg/events`):** All domain events must conform to CloudEvents v1.0 (`specversion: "1.0"`, `id`, `source`, `type`, `time`, `data`).
- **Configuration (`pkg/config`):** Standardized `OX_ENV`, `OX_HTTP_PORT`, `OX_GRPC_PORT`, `OX_LOG_LEVEL`, `OX_POSTGRES_DSN`, `OX_REDIS_ADDR`.
- **Error Handling (`pkg/errors`):** Structured `AppError` mapping canonical error codes (`OX_INVALID_INPUT`, `OX_UNAUTHORIZED`, `OX_FORBIDDEN`, `OX_NOT_FOUND`, `OX_CONFLICT`, `OX_POLICY_VIOLATION`, `OX_INTERNAL`) to HTTP/gRPC status codes.
- **Logging (`pkg/logger`):** Structured JSON via `log/slog` with automatic redaction of `password`, `token`, `secret`, `api_key`, `private_key`, `authorization`, plus mandatory `AUDIT_EVENT` helper.

## 3. API & Contract Standards
- **REST:** OpenAPI 3.1 (`api/openapi.yaml`) with `/healthz`, `/ready`, `/metrics`.
- **gRPC:** Protobuf v3 (`proto/*.proto`) with `v1` package versioning.
