# Engineering State Tracker (`docs/roadmap/STATE.md`)

**Last Updated:** 2026-11-28T01:48:00+01:00  
**Current Phase:** M0 + M1 + M2 (including OX-021 Native Git Import / Mirroring & OX-025 Collaborators, Deploy Keys, Storage Quotas, Git LFS) + M3 + M4 + M6 Core + M5 + M7 + M8 + M14 + M9 + M10 + M11 + M13 + M12 + M15 + M16 COMPLETE on Feature Branches  
**Branches:** `feat/m2-collaborators-lfs-quotas` across all core repos (`ox-engine`, `ox-api`, `ox-identity`, `ox-repository`, `ox-monitor`, `ox-ui`, `ox-workflow`, `ox-runner`, `ox-evidence`, `ox-security`, `ox-agent`)

## PARITY.csv Status Counts (62 Tracked Functions)
- **WORKING:** 61 (`OX-001`..`OX-044`, `OX-046`..`OX-062`)
- **PARTIAL:** 1 (`OX-045`)
- **MOCK:** 0
- **BROKEN:** 0
- **MISSING:** 0

*(Verified via `Import-Csv PARITY.csv | Group-Object current_state`: 61 WORKING + 1 PARTIAL + 0 MISSING = 62 rows.)*

## Verified Passing Test Evidence (Zero-Mock Local PostgreSQL 18 + Redis 7 + Real Git + Real SSH)
1. `ox-repository/internal/repo`: `TestM2PGCollaboratorsAndLFSOperations` -> PASS (0.05s) — PostgreSQL 18 `repo_collaborators` and `repo_lfs_objects` tables, collaborator delegation with read/write/admin roles, LFS object records, and repo storage calculation.
2. `ox-repository/internal/server`: `TestM2HTTPCollaboratorsLFSAndStorage` -> PASS (0.07s) — HTTP endpoints `PUT/GET/DELETE /collaborators`, Git LFS v1 batch protocol `POST /info/lfs/objects/batch`, streaming object upload with SHA-256 validation (`PUT /info/lfs/objects/{oid}`), streaming download (`GET /info/lfs/objects/{oid}`), storage usage endpoint `GET /storage`, and quota gate rejection (413 Payload Too Large).
3. `ox-engine/cmd/ox`: `TestOXCLICommandsAgainstAPI` -> PASS (0.00s) — Real Go CLI `ox repo collaborator list/add/remove`, `ox repo lfs list`, and `ox repo storage`.
4. `ox-repository`: Full test suite -> ALL PASS (`internal/collab`, `internal/gitstore`, `internal/repo`, `internal/server`, `internal/ssh`).
5. `ox-api`: `TestLiveFourServiceHubE2E` -> PASS **x2 consecutively** (Run 1: 12.77s, Run 2: 6.33s) with strictly loopback-isolated `127.0.0.1` binding (`OX_BIND_HOST=127.0.0.1`) preventing Windows Firewall alerts.
6. Cross-repo Law 7 check (`-LiteralPath`, all `.go`/`.ts`/`.tsx`/`.sol` files): `0 files >= 385 lines` across all 10 repos.

## Next Vertical Slice
**Final Slice to Complete 100% Full GitHub Parity (62 of 62 functions WORKING):**
1. **`OX-045` (M7-Issues):** Issue YAML forms/templates (`.ox/ISSUE_TEMPLATE/*.yml`), reactions/mentions parsing, and attachment storage.
