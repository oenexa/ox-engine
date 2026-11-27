# Phase 0: System Inventory (`docs/parity/INVENTORY.md`)

**Inspected Date:** 2026-11-27  
**Targets:** Local workspace `c:\workspace\oenexarepo\ox-*`, PostgreSQL `ox_platform`, live staging/edge `https://hub.oenexa.com` & `https://ox-api.oenexa.com`.

---

## 1. Frontend Routes (`ox-ui`)

| Route | Source File | Observed State | Interactive Controls / Forms / Buttons |
| :--- | :--- | :--- | :--- |
| `/` | `ox-ui/app/page.tsx` | WORKING (Read) | Filter repo input, `New` link (`/new`), `Browse All Repos` link, repo click links, recent commits links (`?tab=commits&sha=...`). |
| `/repos` | `ox-ui/app/repos/page.tsx` | WORKING (Read) | Search `?q=` filter input, `New` link, per-repo navigation links. |
| `/new` | `ox-ui/app/new/page.tsx` | BROKEN Security | Form (`Owner`, `Repository name`, `Description`, `Init README/LICENSE/ox.yaml` checkbox, `Create repository` submit) — works against API **without authentication**. |
| `/repos/[name]` | `ox-ui/app/repos/[name]/page.tsx` | PARTIAL | `Star` button (works anon, unauthenticated counter); 6 tabs: `<> Code`, `⊙ Issues`, `⛙ Pull requests`, `▶ Actions`, `🛡 Security`, `⏱ Commits`. |
| ↳ `CodeTab` | `ox-ui/components/repo/CodeTab.tsx` | PARTIAL | Branch select, `commits` tab button, `+ Add file` web commit form, `<> Code` clone popover (shows HTTPS + leaked SSH VPS IP), breadcrumbs, folder/file navigation, file viewer with Law 7 badge, `✎ Edit file` form, `README.md` raw `<pre>` display. |
| ↳ `CommitsTab` | `ox-ui/components/repo/CommitsTab.tsx` | WORKING (Read) | Commit list (`SHA`, `author`, `message`), click commit for unified diff viewer, `← All commits`. |
| ↳ `IssuesTab` | `ox-ui/components/repo/IssuesTab.tsx` | PARTIAL | `New issue` form, issue detail view, `Comment` form, `Close`/`Reopen issue` button (persisted in JSON file only, no auth). |
| ↳ `PullRequestsTab` | `ox-ui/components/repo/PullRequestsTab.tsx` | PARTIAL | `New pull request` form (source/target branches), branch diff preview, `actor` text input + `Approve as Reviewer` + `Sign-off as Approver` + `Merge pull request` (real `git merge --no-ff`, but actor is spoofable string & stored in JSON file). |
| ↳ `ActionsTab` | `ox-ui/components/repo/ActionsTab.tsx` | PARTIAL | `▶ Run workflow` button triggers tree security/Law 7 scan only; `Package` stage is simulated (`12ms`), does not parse `ox.yaml` or run builds/tests in sandboxes. |
| ↳ `SecurityTab` | `ox-ui/components/repo/SecurityTab.tsx` | PARTIAL | Triggers live `ScanRepo` (Gitleaks string check + Law 7 LoC count); no Semgrep, Trivy, CVE alerts, or Dependency Graph yet. |
| `/pipelines` | `ox-ui/app/pipelines/page.tsx` | **MOCK** | Read-only static render of `CANONICAL_STAGES` from `ox-ui/lib/apiClient.ts`. |
| `/domains` | `ox-ui/app/domains/page.tsx` | **MOCK** | Read-only static render of `PLATFORM_DOMAINS` from `ox-ui/lib/apiClient.ts`. |
| `/evidence` | `ox-ui/app/evidence/page.tsx` | **MOCK** | Read-only static table of 3 hardcoded `sampleEvidence` objects. |
| Global Header | `ox-ui/components/Navbar.tsx` | PARTIAL | Links (`/`, `/repos`, `/pipelines`, `/domains`, `/evidence`, `/new`), repo search bar, hardcoded green badge `62.210.92.60`. Note: `Sidebar.tsx` is orphaned/unused. |

---

## 2. Backend REST Endpoints & Services

### `ox-api` Gateway (`:8080`, HTTPS `ox-api.oenexa.com` & `hub.oenexa.com/api/*`)
| Endpoint | Handler | Auth Required? | Observed Behavior |
| :--- | :--- | :--- | :--- |
| `GET /healthz` | `handleHealthz` | Public | Returns live JSON status/timestamp. |
| `GET /ready` | `handleReady` | Public | Pings in-memory `MemoryStore` (always `true`). |
| `GET /metrics` | `handleMetrics` | Public | **MOCK:** Returns hardcoded `ox_api_requests_total 42`. |
| `GET /api/v1/routes` | `handleListRoutes` | Public | Returns static 5 `RouteTarget` structs. |
| `POST /api/v1/commands/dispatch` | `handleDispatch` | **NONE (CRITICAL)** | **STUB + NO AUTH:** Returns `200 {"dispatched":true,"status":"ACCEPTED"}` without auth or execution. |
| `/api/v1/repos*`, `/api/v1/repositories`, `/git/*` | Proxy -> `ox-repository:8082` | Public/Proxied | Deduplicates upstream `Access-Control-*` headers via `ModifyResponse`. |
| `/api/v1/orgs`, `/api/v1/users`, `/api/v1/authz/*` | Proxy -> `ox-identity:8081` | Public/Proxied | Proxies to `ox-identity`. |
| `/api/v1/telemetry` | Proxy -> `ox-monitor:8083` | Public/Proxied | **BROKEN ROUTE:** `ox-monitor` only mounts `/healthz` and `/metrics` (404 on `/api/v1/telemetry`). |

### `ox-repository` (`:8082`)
- `GET /healthz`, `GET/POST /api/v1/repositories` (in-memory only), `GET/POST /api/v1/repos`, `GET /api/v1/repos/{name}`, `GET /branches`, `GET /tree`, `GET /blob`, `GET /commits`, `GET /commit/{sha}`, `POST /commit` (**NO AUTH**), `POST /star`, `GET/POST/PATCH .../issues`, `GET/POST .../pulls`, `GET .../compare`, `POST .../approve`, `POST .../merge`, `GET/POST .../actions*`, `GET .../security`, `/git/*` (`git-http-backend` CGI read-only; push disabled by default without `http.receivepack`).

### `ox-identity` (`:8081`)
- Mounted HTTP: `GET /healthz`, `POST /api/v1/orgs`, `POST /api/v1/users`, `POST /api/v1/authz/check`.
- Unmounted Service Methods (exist in Go `internal/identity/service.go`, NOT wired to HTTP): `CreateTeam`, `EnableMFA`, `EnrollPasskey`, `CreateAuthCode`, `ExchangeOAuth21Token`.
- Storage: In-memory Go maps (0 rows in Postgres `users` table!).

### `ox-monitor` (`:8083`)
- Mounted HTTP: `GET /healthz`, `GET /metrics` (returns static `ox_monitor_up 1`). Unwired trace/log ingestion in `internal/telemetry/collector.go`.

### Local Go Libraries / CLI Packages (Not Yet Network Services / Background Jobs)
- `ox-engine`: CLI `bin/ox.exe` (`validate`, `governance`, `security`, `policy`, `test`, `performance`, `compliance`, `catalog`, `build`, `package`, `deploy`, `verify`, `release`, `audit`, `evidence`, `status`). Note: most CLI subcommands are illustrative stdout prints (`MOCK_AUDIT.md`).
- `ox-workflow`, `ox-runner`, `ox-security`, `ox-evidence`, `ox-governance`, `ox-agent`: Tested Go libraries + smoke CLIs; not deployed as running containers or wired into HTTP APIs yet.

---

## 3. PostgreSQL Schema (`ox_platform`)
Verified via `psql -h 127.0.0.1 -U postgres -d ox_platform -c "\dt"`:
- Applied tables (8): `organizations`, `users`, `teams`, `team_members`, `passkey_credentials`, `identity_audit_logs`, `repositories`, `repository_dependencies`. **All have 0 rows** because services don't connect to Postgres yet!
- Unapplied migration file: `ox-repository/migrations/002_github_collaboration.sql` (`issues`, `pull_requests`, `workflow_runs`, `repo_stars` NOT created in Postgres yet; persisted to `/opt/oenexa/oxhub-data/oxhub-state.json`).
