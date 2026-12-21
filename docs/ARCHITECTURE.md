# OX Engine Architecture & Domain Boundaries

OX Engine is structured as a clean-architecture Golang application:

- **`cmd/ox`**: Unified CLI application executing `ox [validate|security|test|build|deploy|audit|evidence]`.
- **`cmd/ox-server`**: Daemon process exposing gRPC and REST endpoints to OENEXAHUB.
- **`internal/core`**: Core domain entities, contracts, and engine state machines.
- **`internal/workflow`**: DAG pipeline parser, job dependency graph solver, and step runner.
- **`internal/governance`**: Law 7 validator, Four-Eyes enforcer, and zero-legacy scanner.
- **`internal/evidence`**: RFC 8785 Canonical JSON generator and SHA-256 evidence hasher.
- **`internal/security`**: Secret scanning, SAST rules, and token binding verifier.
- **`proto/`**: Protocol Buffers v3 contracts for gRPC inter-service communication.
- **`workflows/`**: Canonical `ox.yaml` specifications.

## Platform Domains (15 Services)
1. **ox-identity**: Authentication, WebAuthn passkeys, MFA, SSO, device trust, DPoP (RFC 9449).
2. **ox-workflow**: Workflow parsing, job scheduling, DAG execution, execution tracking.
3. **ox-runner**: Job execution, sandbox runtime, Docker & Kubernetes ephemeral pods.
4. **ox-agent**: Code review, architecture evaluation, automated refactoring.
5. **ox-build**: Hermetic binary compilation, deterministic build caching.
6. **ox-deploy**: GitOps deployment, ArgoCD sync, canary rollouts, automated rollback.
7. **ox-security**: Security scanning (Semgrep/Trivy/Gitleaks), risk scoring, OPA gate decisions.
8. **ox-evidence**: RFC 8785 Canonical JSON collection, SHA-256 sealing, approval records.
9. **ox-governance**: Law 7 (<385 LoC), Law 6 (zero-mock), Four-Eyes verification.
10. **ox-compliance**: ISO 20022, FATF Travel Rule IVMS 101, MiCA, SOC 2, ISO 27001.
11. **ox-monitor**: Telemetry, OpenTelemetry collector, Prometheus scraping, SLO engine.
12. **ox-catalog**: Microservice & entity catalog, dependency mapping.
13. **ox-api**: Gateway routing, OpenAPI 3.1 specifications, Protobuf v3 schemas.
14. **ox-ui**: Unified console & developer portal (Next.js/React/shadcn).
15. **ox-cli**: Sovereign CLI command interface (`ox`).

## Engineering & Shared Library Standards
- **Go Workspace:** All Go services unify via root `go.work`; Law 7 limits every source file to `< 385` lines (`<= 384` LoC), and Law 6 requires zero-mock tests against real/deterministic fixtures.
- **Shared Packages (`ox-engine/pkg`):** CloudEvents v1.0 (`pkg/events`), `OX_*` environment config (`pkg/config`), canonical `AppError` codes (`pkg/errors`), and secret-redacting `log/slog` with `AUDIT_EVENT` (`pkg/logger`).
- **API Contracts:** OpenAPI 3.1 REST (`api/openapi.yaml` with `/healthz`, `/ready`, `/metrics`) and Protobuf v3 gRPC (`proto/*.proto`).
