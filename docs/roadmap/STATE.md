# Engineering State Tracker (`docs/roadmap/STATE.md`)

**Last Updated:** 2026-11-28T01:42:00+01:00  
**Current Phase:** M0 + M1 + M2 (including OX-021 Native Git Import / Mirroring with Active Sync) + M3 + M4 + M6 Core + M5 + M7 + M8 + M14 + M9 + M10 + M11 + M13 + M12 + M15 + M16 COMPLETE on Feature Branches  
**Branches:** `feat/m2-repo-import-mirror` across all core repos (`ox-engine`, `ox-api`, `ox-identity`, `ox-repository`, `ox-monitor`, `ox-ui`, `ox-workflow`, `ox-runner`, `ox-evidence`, `ox-security`, `ox-agent`)

## PARITY.csv Status Counts (62 Tracked Functions)
- **WORKING:** 60 (`OX-001`..`OX-024`, `OX-026`..`OX-044`, `OX-046`..`OX-062`)
- **PARTIAL:** 2 (`OX-025`, `OX-045`)
- **MOCK:** 0
- **BROKEN:** 0
- **MISSING:** 0

*(Verified via `Import-Csv PARITY.csv | Group-Object current_state`: 60 WORKING + 2 PARTIAL + 0 MISSING = 62 rows.)*

## Verified Passing Test Evidence (Zero-Mock Local PostgreSQL 18 + Redis 7 + Real Git + Real SSH)
1. `ox-repository/internal/gitstore`: `TestM2GitMirrorAndImportLifecycle` -> PASS (1.05s) — Bare repository import (`--mirror` / `--bare`), URL validation, and ongoing upstream ref sync (`git remote update --prune`).
2. `ox-repository/internal/repo`: `TestM2PGMirrorOperations` -> PASS (0.05s) — PostgreSQL 18 `repo_mirrors` table, `ConfigureMirror`, `GetMirror`, `UpdateMirrorSyncResult`, and `ListPendingMirrors`.
3. `ox-repository/internal/server`: `TestM2HTTPImportAndMirrorLifecycle` -> PASS (1.24s) — HTTP endpoints `POST /api/v1/repos/import`, `GET /api/v1/repos/{name}/mirror`, `POST /api/v1/repos/{name}/mirror/sync`, scheme validation, and auth checks.
4. `ox-engine/cmd/ox`: `TestOXCLICommandsAgainstAPI` -> PASS (0.01s) — Real Go CLI `ox repo import` and `ox repo mirror-sync`.
5. `ox-repository`: Full test suite -> ALL PASS (`internal/collab`, `internal/gitstore`, `internal/repo`, `internal/server`, `internal/ssh`).
6. `ox-api`: `TestLiveFourServiceHubE2E` -> PASS **x2 consecutively** (Run 1: 13.96s, Run 2: 6.71s) with strictly loopback-isolated `127.0.0.1` binding (`OX_BIND_HOST=127.0.0.1`) preventing Windows Firewall alerts.
7. Cross-repo Law 7 check (`-LiteralPath`, all `.go`/`.ts`/`.tsx`/`.sol` files): `0 files >= 385 lines` across all 10 repos.

## Next Vertical Slice
**Remaining Scope to Complete 100% Full GitHub Parity (62 of 62 functions WORKING):**
1. **`OX-025` (M2-Repos):** Git LFS pointer tracking, batch API (`POST /api/v1/repos/{name}/info/lfs/objects/batch`), and repository storage quota enforcement.
2. **`OX-045` (M7-Issues):** Issue YAML forms/templates, reactions/mentions parsing, and attachment storage.
