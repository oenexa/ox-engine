# OX Engine Specification & Domain Directory

## 15 Platform Domains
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
