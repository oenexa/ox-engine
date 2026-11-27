# Engineering State Tracker (`docs/parity/STATE.md`)

**Last Updated:** 2026-11-27T10:00:00+01:00  
**Current Phase:** M0 (Security) + M1 (Identity) + M2 (Repository) + M3 (Git SSH) + M4 (Code Browsing) + M6 Core (Branch Protections) + M5 (Collaboration, Reviews, Discussions, Merge Strategies) COMPLETE on Feature Branches  
**Branches:** `feat/m5-collaboration-reviews` across `ox-engine`, `ox-api`, `ox-identity`, `ox-repository`, `ox-monitor`, `ox-ui`

## PARITY.csv Status Counts (62 Tracked Functions)
- **WORKING:** 44 (`OX-001`..`OX-020`, `OX-022`..`OX-024`, `OX-026`..`OX-044`, `OX-046`, `OX-061`)
- **PARTIAL:** 10
- **MOCK:** 0
- **BROKEN:** 0
- **MISSING:** 8

*(Verified via `Import-Csv PARITY.csv | Group-Object current_state`: 44 WORKING + 10 PARTIAL + 8 MISSING = 62 rows.)*

## Verified Passing Test Evidence (Zero-Mock Local PostgreSQL 18 + Redis 7 + Real Git + Real SSH)
1. `ox-repository/internal/collab`: `TestM5ReviewsDiscussionsAndComments` -> PASS (0.05s) — PostgreSQL 18 `issue_comments`, `pull_request_reviews`, `pull_request_comments`, `discussions` tables, reaction schemas, and inline diff positioning.
2. `ox-repository/internal/server`: `TestM5HTTPCollaborationReviewsAndDiscussions` -> PASS (1.97s) — HTTP POST/GET issue comments, PR review states (`APPROVED`, `CHANGES_REQUESTED`, `COMMENTED`), line-specific diff comments, discussions API, and Four-Eyes squash merge with real bare Git repository.
3. `ox-repository`: Full test suite -> ALL PASS (`internal/collab`, `internal/gitstore`, `internal/repo`, `internal/server`, `internal/ssh`).
4. `ox-api`: `TestLiveFourServiceHubE2E` -> PASS **x2 consecutively** (Run 1: 12.86s, Run 2: 12.52s) across full 4-binary live stack.
5. Cross-repo Law 7 check (`-LiteralPath`, all `.go`/`.ts`/`.tsx`/`.sol` files): `0 files >= 385 lines` across all repos.

## Next Vertical Slice
**M7 / M8 — CI/CD Workflows & Native Execution Engine:**
- Real `ox.yaml` YAML parser & execution graph (DAG of steps and jobs)
- Runner queue, registration, heartbeat, and real container / process runner
- Real stages: lint, test, build, SBOM generation, artifact capture
- Workflow run status streaming and telemetry
