# Engineering State Tracker (`docs/parity/STATE.md`)

**Last Updated:** 2026-11-28T00:35:00+01:00  
**Current Phase:** M0 + M1 + M2 + M3 + M4 + M6 Core + M5 + M7 + M8 + M14 (Live Service Catalog & Tamper-Evident Evidence Ledger) COMPLETE on Feature Branches  
**Branches:** `feat/m14-evidence-catalog` across `ox-engine`, `ox-api`, `ox-identity`, `ox-repository`, `ox-monitor`, `ox-ui`, `ox-workflow`, `ox-runner`, `ox-evidence`

## PARITY.csv Status Counts (62 Tracked Functions)
- **WORKING:** 51 (`OX-001`..`OX-020`, `OX-022`..`OX-024`, `OX-026`..`OX-044`, `OX-046`..`OX-053`, `OX-061`)
- **PARTIAL:** 5
- **MOCK:** 0
- **BROKEN:** 0
- **MISSING:** 6

*(Verified via `Import-Csv PARITY.csv | Group-Object current_state`: 51 WORKING + 5 PARTIAL + 6 MISSING = 62 rows.)*

## Verified Passing Test Evidence (Zero-Mock Local PostgreSQL 18 + Redis 7 + Real Git + Real SSH)
1. `ox-evidence/internal/evidence`: `TestM14PGLedgerHashChainingAndTamperDetection` -> PASS (0.04s) — PostgreSQL 18 `evidence_records` table, RFC 8785 canonical JSON serialization, SHA-256 cryptographic hash chaining (`prev_hash` -> `hash`), HMAC-SHA256 signature verification, and automated adversarial tamper detection identifying exact sequence number and record ID.
2. `ox-evidence/internal/evidence`: `TestM14ServiceCatalogAndHealthProber` -> PASS (0.04s) — PostgreSQL 18 `service_catalog` table, active HTTP health prober across 15 banking domains with latency metrics and status classification.
3. `ox-repository/internal/server`: `TestM8HTTPCIActionsRunnersAndSecrets` -> PASS (1.15s) — CI/CD actions REST API, encrypted secrets at rest, distributed runners, and artifacts.
4. `ox-workflow/internal/workflow`: `TestParseWorkflowYAMLEngine` -> PASS (0.00s) — Pure standard library YAML parser for pipeline files.
5. `ox-runner/pkg/runner`: `TestRunnerTargetsAndScenarios` -> PASS (4.18s) — Local and container sandboxing with secret masking.
6. `ox-api`: `TestLiveFourServiceHubE2E` -> PASS **x2 consecutively** (Run 1: 13.17s, Run 2: 13.03s) across full 4-binary live stack.
7. Cross-repo Law 7 check (`-LiteralPath`, all `.go`/`.ts`/`.tsx`/`.sol` files): `0 files >= 385 lines` across all 9 repos.

## Next Vertical Slice
**M9 — Releases, Distribution & Package Registries:**
- Releases backed by Git tags, release notes, draft/pre-release flags, and binary asset attachments
- Package registries: OCI / Container registry, npm, and Maven metadata handling
