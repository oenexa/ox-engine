# Phase 0: Master Execution Plan (`docs/parity/PLAN.md`)

**Stack Baseline:** Governed by [ADR-006](../adr/ADR-006-oxhub-technology-stack.md) — Go 1.23+/1.26 microservices, Next.js 15 + React 19 + TypeScript, PostgreSQL 17 (`ox_platform`), Redis 7 (`oenexa-redis`), Docker + Caddy, Git bare storage + Smart HTTP/SSH.  
**Execution Order:** `M0 -> M1 -> M2 -> M3 -> M4 -> M6 core -> M5 -> M7 -> M8 -> M14 -> M9 -> M10 -> M11 -> M13 -> M12 -> M15 -> M16`.  
**Branching Rule:** All development occurs on dedicated feature/fix branches (`fix/m0-*`, `feat/m1-*`, etc.). No production deploys, credential rotations, or DNS changes without explicit user approval.

---

## Milestone 0: Critical Security Hardening & Persistence Foundation (BLOCKING ALL FEATURES)
1. **Auth Guard & Fail-Closed Gateway (`OX-001`, `OX-002`, `OX-003`):**
   - Delete `POST /api/v1/commands/dispatch` stub and replace wildcard CORS (`*`) with strict origin allowlist.
   - Add cryptographic token/session verification middleware on `ox-api` and backend write handlers (`ox-repository`, `ox-identity`); require `401 Unauthorized` on unauthenticated write calls.
   - Strip untrusted client-supplied `actor`/`creator`/`author` fields; inject verified subject header strictly from authenticated session.
2. **Infrastructure Hardening (`OX-004`, `OX-005`):**
   - Remove `62.210.92.60` and `ubuntu@/opt/oenexa/repos/` from `ox-ui/components/Navbar.tsx`, `CodeTab.tsx`, `lib/apiClient.ts`, and `ox-engine/cmd/ox/main.go`.
   - Rate limit expensive scan/trigger endpoints (`GET /security`, `POST /actions/run`).
3. **Database & Cache Wiring + Removal of Static UI Mocks (`OX-006`, `OX-050`, `OX-052`, `OX-061`):**
   - Connect Go services to PostgreSQL 17 (`ox_platform`) via `pgx`/`database/sql` + reversible migrations and Redis 7 (`oenexa-redis`).
   - Remove static mocks in `ox-ui/lib/apiClient.ts`, `/pipelines`, `/domains`, `/evidence`, and `ox-api/metrics` (`42`), replacing with live data or `No executions recorded` / `UNKNOWN` empty states.

## Milestone 1: Identity & Access (`M1`)
- Mount and persist Sign up / Sign in / Sign out UI + HTTP endpoints in `ox-identity` & `ox-ui` (HttpOnly `Secure` `SameSite=Lax` cookies backed by Redis + OAuth 2.1 PKCE).
- Implement TOTP MFA + recovery codes, WebAuthn Passkeys HTTP endpoints, Scoped Expiring Personal Access Tokens (PATs) for API & Git HTTPS, SSH public key management, Orgs, Teams, and nested RBAC (`Read`, `Triage`, `Write`, `Maintain`, `Admin`).

## Milestone 2 & 3: Repositories & Git Transport (`M2`, `M3`)
- Persist repository metadata, visibility (`public`/`private`/`internal`), forks, stars, watch, rename/transfer/archive/delete+restore in PostgreSQL.
- Authenticated Smart HTTP Push (`http.receivepack` behind PAT check) + Go/OpenSSH Git SSH server (`git@hub.oenexa.com`) validating uploaded SSH public keys + server-side `pre-receive` hook + Protocol v2 + GC maintenance.

## Milestone 4: Code Browsing (`M4`)
- Add syntax highlighting (e.g. Shiki/Prism license-checked), sanitized Markdown rendering (`rehype-sanitize`), raw file download, `.tar.gz`/`.zip` archive download, go-to-file fuzzy finder, permalinks, split diff view, `git blame`, and GPG/SSH commit signature verification.

## Milestone 6 Core & Milestone 5: Governance & Pull Requests (`M6`, `M5`)
- Protected branches/rulesets enforced across web, API, and Git SSH/HTTP `pre-receive` hooks (blocking direct pushes to `main` and scanning commits for secrets via Gitleaks before ref update).
- Server-enforced Four-Eyes (`author != lastPusher != reviewer != approver`), PR line/multi-line comments, threads, CODEOWNERS auto-review, conflict checks, merge commit/squash/rebase, merge queue, and revert.

## Milestone 7 & 8: Issues & Real CI/CD Actions (`M7`, `M8`)
- Migrate issues/comments to PostgreSQL; add labels, assignees, milestones, auto-close on PR merge (`Closes #N`), search/filters, and Projects boards.
- Real `ox.yaml` parser in `ox-workflow`, durable PostgreSQL/Redis job queue, real `ox-runner` isolated container execution (`docker`/sandbox limits), live masked log streaming, encrypted Secrets/Env approvals, and wiring all 8 stages (`validate`, real `gitleaks`/`semgrep`, real `go test`/`node test`, real `go build`/`next build`, container/SBOM/cosign, deployment, probe verification, and evidence seal).

## Milestone 14: Live Catalog & Tamper-Evident Evidence Ledger (`M14`)
- Real service catalog populated from repo `ox-catalog` metadata + periodic active `/healthz` prober.
- Append-only PostgreSQL + MinIO WORM RFC 8785 Evidence Ledger with hash-chaining (`prev_hash` -> `sha256`), digital signatures, and verification endpoint detecting tampering.

## Milestones 9, 10, 11, 13, 12, 15, 16
- **M9:** Git-tag Releases + Checksums/Assets + OCI/npm/Maven/PyPI registries.
- **M10:** SBOM dependency graph, Trivy/OSV alerts, Semgrep SARIF ingestion, secret alerts.
- **M11:** Full-text PostgreSQL/OpenSearch permission-aware search across code/repos/commits/issues/PRs + Web/Email notifications.
- **M13:** OpenAPI 3.1 docs portal, GraphQL endpoint, signed Webhooks with backoff redelivery, real API-backed `ox` CLI.
- **M12 & M15 & M16:** Git-backed Wiki + Caddy static Pages, Admin audit log search/export + backup & tested PITR restore drill, Prometheus/Loki/Tempo real metrics, and governed AI code suggestions (`ox-agent`).
