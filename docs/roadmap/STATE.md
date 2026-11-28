# Engineering State Tracker (`docs/roadmap/STATE.md`)

**Last Updated:** 2026-11-28T01:08:00+01:00  
**Current Phase:** M0 + M1 + M2 + M3 + M4 + M6 Core + M5 + M7 + M8 + M14 + M9 + M10 + M11 + M13 (OpenAPI 3.1, GraphQL, Signed Webhooks & Real `ox` CLI) COMPLETE on Feature Branches  
**Branches:** `feat/m13-api-webhooks-cli` across all core repos (`ox-engine`, `ox-api`, `ox-identity`, `ox-repository`, `ox-monitor`, `ox-ui`, `ox-workflow`, `ox-runner`, `ox-evidence`, `ox-security`)

## PARITY.csv Status Counts (62 Tracked Functions)
- **WORKING:** 56 (`OX-001`..`OX-020`, `OX-022`..`OX-024`, `OX-026`..`OX-044`, `OX-046`..`OX-058`, `OX-061`)
- **PARTIAL:** 3
- **MOCK:** 0
- **BROKEN:** 0
- **MISSING:** 3

*(Verified via `Import-Csv PARITY.csv | Group-Object current_state`: 56 WORKING + 3 PARTIAL + 3 MISSING = 62 rows.)*

## Verified Passing Test Evidence (Zero-Mock Local PostgreSQL 18 + Redis 7 + Real Git + Real SSH)
1. `ox-repository/internal/collab`: `TestM13WebhooksLifecycleAndDispatch` -> PASS (0.07s) — PostgreSQL 18 `repo_webhooks` and `webhook_deliveries` tables, HMAC-SHA256 signature verification (`X-OX-Signature-256`), simulated remote receiver, exponential backoff retry on 5xx, delivery recording, and cascading deletion.
2. `ox-repository/internal/server`: `TestM13HTTPWebhooksOpenAPIAndGraphQL` -> PASS (0.05s) — OpenAPI 3.1 JSON specification (`GET /api/v1/openapi.json`), GraphQL query engine (`POST /api/v1/graphql`) resolving viewer, repo, and search, plus webhook HTTP lifecycle (create, list, ping with signature, deliveries inspection, redelivery, and deletion).
3. `ox-engine/cmd/ox`: `TestOXCLICommandsAgainstAPI` -> PASS (0.00s) — Real Go CLI binary `ox` (`ox repo list/create/view`, `ox pr list/create/view`, `ox run list/view`, `ox hook list/create`, `ox version`).
4. `ox-repository`: Full test suite -> ALL PASS (`internal/collab`, `internal/gitstore`, `internal/repo`, `internal/server`, `internal/ssh`).
5. `ox-api`: `TestLiveFourServiceHubE2E` -> PASS **x2 consecutively** (Run 1: 12.86s, Run 2: 13.17s) across full 4-binary live stack.
6. Cross-repo Law 7 check (`-LiteralPath`, all `.go`/`.ts`/`.tsx`/`.sol` files): `0 files >= 385 lines` across all 10 repos.

## Next Vertical Slice
**M12 — Git-backed Wiki + Static Pages with Caddy TLS (`OX-059`):**
- Git-backed `.wiki.git` repository store for Markdown documentation
- Static pages publishing with custom domains and Caddy TLS
- Code snippets and syntax-highlighted embeds
