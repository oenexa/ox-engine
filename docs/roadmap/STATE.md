# Engineering State Tracker (`docs/roadmap/STATE.md`)

**Last Updated:** 2026-11-28T00:55:00+01:00  
**Current Phase:** M0 + M1 + M2 + M3 + M4 + M6 Core + M5 + M7 + M8 + M14 + M9 + M10 + M11 (Permission-Filtered Global Search & Notifications) COMPLETE on Feature Branches  
**Branches:** `feat/m11-search-notifications` across all core repos (`ox-engine`, `ox-api`, `ox-identity`, `ox-repository`, `ox-monitor`, `ox-ui`, `ox-workflow`, `ox-runner`, `ox-evidence`, `ox-security`)

## PARITY.csv Status Counts (62 Tracked Functions)
- **WORKING:** 55 (`OX-001`..`OX-020`, `OX-022`..`OX-024`, `OX-026`..`OX-044`, `OX-046`..`OX-057`, `OX-061`)
- **PARTIAL:** 4
- **MOCK:** 0
- **BROKEN:** 0
- **MISSING:** 3

*(Verified via `Import-Csv PARITY.csv | Group-Object current_state`: 55 WORKING + 4 PARTIAL + 3 MISSING = 62 rows.)*

## Verified Passing Test Evidence (Zero-Mock Local PostgreSQL 18 + Redis 7 + Real Git + Real SSH)
1. `ox-repository/internal/server`: `TestM11HTTPSearchAndNotifications` -> PASS (0.05s) — PostgreSQL 18 `notifications` table, permission-filtered global search across repositories and issues (strictly preventing external users from viewing private repositories), notification dispatch, unread feed retrieval, and mark-as-read lifecycle.
2. `ox-repository/internal/server`: `TestM10HTTPDevSecOpsDependencyGraphAndSARIF` -> PASS (0.78s) — Dependency graph sync, security advisories, vulnerability matching, and SARIF alerts.
3. `ox-security/internal/security`: Full test suite -> ALL PASS (`TestDependencyGraphParsers`, `TestSARIFIngestion`, `TestSecurityEngineAndBlocking`).
4. `ox-repository`: Full test suite -> ALL PASS (`internal/collab`, `internal/gitstore`, `internal/repo`, `internal/server`, `internal/ssh`).
5. `ox-api`: `TestLiveFourServiceHubE2E` -> PASS **x2 consecutively** (Run 1: 13.65s, Run 2: 13.45s) across full 4-binary live stack.
6. Cross-repo Law 7 check (`-LiteralPath`, all `.go`/`.ts`/`.tsx`/`.sol` files): `0 files >= 385 lines` across all 10 repos.

## Next Vertical Slice
**M13 — OpenAPI 3.1, GraphQL & Real `ox` CLI:**
- OpenAPI 3.1 interactive specification & schema validation
- Signed webhooks with exponential backoff redelivery
- Real API-backed Go CLI (`ox repo create`, `ox pr list`, `ox run view`)
