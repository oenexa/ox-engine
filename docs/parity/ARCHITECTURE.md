# Phase 0: Observed System Architecture (`docs/parity/ARCHITECTURE.md`)

## 1. Live Deployment Topology (`62.210.92.60`)

```text
Internet HTTPS
  │
  ▼
[oenexa-caddy :80/:443] (Automatic Let's Encrypt TLS)
  ├── hub.oenexa.com/api/* ──► ox-api:8080 ──► /api/v1/repos* ──► ox-repository:8082
  │                                          ──► /api/v1/orgs|users|authz ──► ox-identity:8081
  │                                          ──► /api/v1/telemetry ──► ox-monitor:8083 (404)
  ├── hub.oenexa.com/git/* ──► ox-api:8080 ──► ox-repository:8082 (/usr/libexec/git-core/git-http-backend)
  ├── hub.oenexa.com/*     ──► ox-ui:3000 (Next.js 15 standalone container)
  └── ox-api.oenexa.com/*  ──► ox-api:8080
```

## 2. Observed Storage & State Layout
1. **Git Bare Repositories:** `/opt/oenexa/repos/*.git` (38 repositories: 26 `oenexa-*.git`, 12 `ox-*.git`) mounted read/write as `/repos` inside `ox-repository`.
2. **Collaboration State (Issues, PRs, Workflow Runs, Stars):** Stored in `/opt/oenexa/oxhub-data/oxhub-state.json` via atomic temp-file rename (`collab.Store`), NOT in PostgreSQL.
3. **PostgreSQL (`oenexa-postgres` via `oenexa-pgbouncer:6432`):** Database `ox_platform` exists with 8 schema tables (`0` rows), currently disconnected from `ox-identity` and `ox-repository` Go binaries.
4. **Redis (`oenexa-redis:6379`):** Running on `oenexa-net`, currently unused by any `ox-*` service.
5. **Runtime Gaps:** No authentication tokens/sessions exist across requests; `ox-api`, `ox-identity`, `ox-repository`, and `ox-ui` do not verify callers. No `ox-workflow`/`ox-runner`/`ox-security`/`ox-evidence`/`ox-governance`/`ox-agent` daemons are running on `oenexa-net`.
