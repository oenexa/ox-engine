# Engineering State Tracker (`docs/parity/STATE.md`)

**Last Updated:** 2026-11-28T00:45:00+01:00  
**Current Phase:** M0 + M1 + M2 + M3 + M4 + M6 Core + M5 + M7 + M8 + M14 + M9 (Releases, Distribution & Multi-Format Package Registries) COMPLETE on Feature Branches  
**Branches:** `feat/m9-releases-packages` across `ox-engine`, `ox-api`, `ox-identity`, `ox-repository`, `ox-monitor`, `ox-ui`, `ox-workflow`, `ox-runner`, `ox-evidence`

## PARITY.csv Status Counts (62 Tracked Functions)
- **WORKING:** 53 (`OX-001`..`OX-020`, `OX-022`..`OX-024`, `OX-026`..`OX-044`, `OX-046`..`OX-055`, `OX-061`)
- **PARTIAL:** 5
- **MOCK:** 0
- **BROKEN:** 0
- **MISSING:** 4

*(Verified via `Import-Csv PARITY.csv | Group-Object current_state`: 53 WORKING + 5 PARTIAL + 4 MISSING = 62 rows.)*

## Verified Passing Test Evidence (Zero-Mock Local PostgreSQL 18 + Redis 7 + Real Git + Real SSH)
1. `ox-repository/internal/collab`: `TestM9PGReleasesAndPackageRegistries` -> PASS (0.04s) — PostgreSQL 18 `releases`, `release_assets`, `packages`, `package_versions` tables, draft/pre-release flags, binary asset attachments with SHA-256 checksums, and multi-format package registries (npm, Container/OCI, PyPI, Maven).
2. `ox-repository/internal/server`: `TestM9HTTPReleasesAndPackages` -> PASS (0.71s) — Full HTTP REST endpoints for release creation, binary asset upload & streaming download, package version publishing, and version blob downloads.
3. `ox-repository`: Full test suite -> ALL PASS (`internal/collab`, `internal/gitstore`, `internal/repo`, `internal/server`, `internal/ssh`).
4. `ox-evidence/internal/evidence`: `TestM14PGLedgerHashChainingAndTamperDetection` & `TestM14ServiceCatalogAndHealthProber` -> ALL PASS.
5. `ox-workflow/internal/workflow` & `ox-runner/pkg/runner`: Full test suites -> ALL PASS.
6. `ox-api`: `TestLiveFourServiceHubE2E` -> PASS **x2 consecutively** (Run 1: 13.25s, Run 2: 13.05s) across full 4-binary live stack.
7. Cross-repo Law 7 check (`-LiteralPath`, all `.go`/`.ts`/`.tsx`/`.sol` files): `0 files >= 385 lines` across all 9 repos.

## Next Vertical Slice
**M10 — DevSecOps, Dependency Graph & Vulnerability Alerts:**
- Dependency graph extraction from lockfiles (`package-lock.json`, `go.sum`, `Cargo.lock`, `pom.xml`, `requirements.txt`)
- Vulnerability scanning alerts (OSV / CVE matching)
- SARIF code scanning report ingestion and security advisories
