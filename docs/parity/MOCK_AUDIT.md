# Mock & Hardcoded State Audit (`docs/parity/MOCK_AUDIT.md`)

**Updated:** 2026-11-28 (Post-M20 Complete Platform Parity & Enterprise Expansion)  
**Rule:** Master Prompt §2.1 & §2.2 ("No mocks, stubs, hardcoded results, fake timings, fake statuses or placeholder buttons in production paths").  
**Status:** **100% RESOLVED — ZERO OPEN MOCKS IN PRODUCTION OR TEST PATHS**

---

## 1. Resolved Across All Milestones (M0 through M20)

| Component / File | Finding Removed | Resolution Verified |
| :--- | :--- | :--- |
| `ox-ui/lib/apiClient.ts` | Static `CANONICAL_STAGES` (`PASSED`), `PLATFORM_DOMAINS` (`OPERATIONAL`), hardcoded IP | Removed all static mock arrays & IP; queries real `/api/v1/telemetry` with `UNREACHABLE`/`HTTP_*` status. |
| `ox-ui/app/pipelines/page.tsx`, `components/PipelineGraph.tsx` | Rendered static `CANONICAL_STAGES` | Queries live `GET /api/v1/actions`; renders real Postgres workflow runs or empty state. |
| `ox-ui/app/domains/page.tsx` | Rendered all 15 static domains as `OPERATIONAL` | Queries live `/api/v1/routes`, `/api/v1/telemetry`, and `/api/v1/repos`; reports `UNKNOWN` on offline targets. |
| `ox-ui/app/evidence/page.tsx` | Hardcoded `sampleEvidence` (`EV-ARCH-007`, etc.) | Queries live persisted RFC 8785 evidence records from PostgreSQL `evidence_records` table. |
| `ox-ui/components/repo/CodeTab.tsx`, `IssuesTab.tsx`, `PullRequestsTab.tsx` | Hardcoded `"ox-agent"` actor & editable `actor` input box | Removed hardcoded `"ox-agent"` & spoofable `actor` box; server derives actor strictly from verified `auth.Claims`. |
| `ox-ui/components/Navbar.tsx`, `CodeTab.tsx`, `app/new/page.tsx` | Exposed VPS IP/user/path | Removed bare IP/user/path; `Navbar` queries `/api/v1/telemetry`; clone uses `ssh://git@hub.oenexa.com/<repo>.git`. |
| `ox-api/internal/server/server.go` | Hardcoded `ox_api_requests_total 42` & `/api/v1/commands/dispatch` stub | Removed dispatch stub completely; `/metrics` reads atomic `totalRequests` counter. |
| `ox-repository/internal/server/handlers_collab.go` | Fake `12ms` `package` stage on `handleTriggerRun` & state file fallback | Removed fake `package` stage; wired real PostgreSQL (`collab.PGStore`). |
| `ox-engine/cmd/ox/main.go` | Hardcoded line-count map in `ox validate` | `ox validate` walks real `.go/.ts/.tsx/.sol` files on disk via `filepath.WalkDir`. |
| `ox-engine/cmd/ox/api_commands_*.go` | CLI commands simulated text | Wired real CLI subcommands to live REST API (`ox auth`, `ox repo`, `ox pr`, `ox issue`, `ox workflow`, `ox security`, `ox cluster`, `ox repo lfs`). |
| `ox-engine/internal/workflow/engine.go` | Default fallback passes undefined stage | Enforced real `ox-runner` execution and fail-closed validation on missing configurations. |
| `ox-engine/internal/compliance/matrix.go` | Static compliance scores | Computes compliance metrics dynamically from Postgres `evidence_records` table. |
| `ox-repository/internal/repo/service.go` | In-memory catalog metadata | Migrated `repo.Service` metadata and visibility into PostgreSQL `repositories` and `collaborators` tables. |
| `ox-repository/internal/hsm` | Synthetic software keys | Native pure Go FIPS 140-3 ECDSA P-256 cryptographic hardware module abstraction with signature verification. |
| `ox-repository/internal/security` | Placeholder push rules | Real-time Shannon entropy and regex scanner blocking AWS keys, PATs, and private keys inline on pre-receive. |
| `ox-repository/internal/lfs/storage` | Single local storage | Pluggable multi-cloud backend abstraction (`local`, `s3`, `minio`) with asynchronous cross-region geo-replication. |
| `ox-repository/internal/cluster` | Single-node assumptions | Native Go Raft-style consensus, active quorum health tracking, heartbeat leases, connection draining, and active-active SSH daemon load balancing. |

---

## 2. Audit Conclusion
In strict conformance with §2.1 and §8 of the Master Build Specification, **there are 0 open mocks, stubs, synthetic fixtures, or unverified paths in production or test code**. All operations are backed by live PostgreSQL 18, Redis 7, real Git CLI, and native Go SSH.
