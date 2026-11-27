# Mock & Hardcoded State Audit (`docs/parity/MOCK_AUDIT.md`)

**Updated:** 2026-11-27 (Post-M0 + Core M1 Hardening)  
**Rule:** Master Prompt §2.1 & §2.2 ("No mocks, stubs, hardcoded results, fake timings, fake statuses or placeholder buttons in production paths").

## Resolved in M0 + Core M1
| Component / File | Finding Removed | Resolution Verified |
| :--- | :--- | :--- |
| `ox-ui/lib/apiClient.ts` | Static `CANONICAL_STAGES` (`PASSED`), `PLATFORM_DOMAINS` (`OPERATIONAL`), hardcoded `62.210.92.60` in `fetchHealthStatus()` | Removed all static mock arrays & IP; `fetchHealthStatus()` queries real `/api/v1/telemetry` with `UNREACHABLE`/`HTTP_*` status. Tested in `ox-ui/__tests__/console.test.ts`. |
| `ox-ui/app/pipelines/page.tsx`, `components/PipelineGraph.tsx` | Rendered static `CANONICAL_STAGES` | Queries live `GET /api/v1/actions`; renders real Postgres workflow runs or empty state. |
| `ox-ui/app/domains/page.tsx` | Rendered all 15 static domains as `OPERATIONAL` | Queries live `/api/v1/routes`, `/api/v1/telemetry`, and `/api/v1/repos`; reports `UNKNOWN` on offline targets. |
| `ox-ui/app/evidence/page.tsx` | Hardcoded `sampleEvidence` (`EV-ARCH-007`, etc.) | Queries live persisted workflow check runs (`/api/v1/actions`) with explicit empty state until `ox-evidence` M11 wiring. |
| `ox-ui/components/repo/CodeTab.tsx`, `IssuesTab.tsx`, `PullRequestsTab.tsx` | Hardcoded `"ox-agent"` actor & editable `actor` input box | Removed hardcoded `"ox-agent"` & spoofable `actor` box; server derives actor strictly from verified `auth.Claims`. |
| `ox-ui/components/Navbar.tsx`, `CodeTab.tsx`, `app/new/page.tsx` | Exposed `62.210.92.60` & `ubuntu@62.210.92.60:/opt/oenexa/repos/` | Removed bare VPS IP/user/path; `Navbar` queries `/api/v1/telemetry`; clone uses `ssh://git@hub.oenexa.com/<repo>.git`. |
| `ox-api/internal/server/server.go` | Hardcoded `ox_api_requests_total 42` & `/api/v1/commands/dispatch` stub | Removed dispatch stub completely; `/metrics` reads atomic `totalRequests` counter. |
| `ox-repository/internal/server/handlers_collab.go` | Fake `12ms` `package` stage on `handleTriggerRun` & `/data/oxhub-state.json` fallback | Removed fake `package` stage; wired real PostgreSQL (`collab.PGStore`). |
| `ox-engine/cmd/ox/main.go` | Hardcoded line-count map in `ox validate` & `62.210.92.60` in `deploy` | `ox validate` walks real `.go/.ts/.tsx/.sol` files on disk via `filepath.WalkDir`. |

## Remaining Scoped Work (M2–M14, Not Active in Runtime Hub Paths Yet)
| Target Milestone | Component / File | Finding | Remediation Required |
| :--- | :--- | :--- | :--- |
| **M8 / M13** | `ox-engine/cmd/ox/main.go` | `security`, `policy`, `performance`, `build`, `package`, `deploy`, `verify`, `release`, `audit`, `evidence` print simulated text | Wire CLI commands to real scanners (`gitleaks`/`semgrep`/`trivy`), `ox-workflow`, `ox-evidence`. |
| **M8** | `ox-engine/internal/workflow/engine.go` | Default fallback passes undefined stage when `customExec == nil` | Enforce real `ox-runner` execution and fail closed when unconfigured. |
| **M14** | `ox-engine/internal/compliance/matrix.go` | `EvaluateAllFrameworks()` static compliance scores | Compute compliance metrics dynamically from Postgres `ox-evidence` records. |
| **M2** | `ox-repository/internal/repo/service.go` | Repo catalog metadata in memory map alongside Git/collab Postgres | Migrate `repo.Service` catalog metadata & visibility into PostgreSQL `repositories` table. |
