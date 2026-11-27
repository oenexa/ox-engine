# Phase 0: Parity State Tracker (`docs/parity/STATE.md`)

**Last Updated:** 2026-11-27T01:22:00+01:00  
**Current Phase:** Phase 0 (Reverse Engineering Audit Complete — No Feature Code Written)  
**Next Required Phase:** M0 (Critical Security Hardening & Persistence Wiring) on branch `fix/m0-security-hardening`

## PARITY.csv Status Counts (62 Tracked Functions)
- **WORKING:** 4 (`OX-026` bare Git & Smart HTTP clone, `OX-030` file tree browsing, `OX-031` file view & Law 7 count, `OX-035` branches/commits/unified diff)
- **PARTIAL:** 21 (`OX-007`, `OX-010`, `OX-011`, `OX-017`, `OX-018`, `OX-019`, `OX-024`, `OX-027`, `OX-029`, `OX-034`, `OX-036`, `OX-038`, `OX-040`, `OX-043`, `OX-044`, `OX-048`, `OX-049`, `OX-053`, `OX-056`, `OX-058`, `OX-062`)
- **MOCK:** 3 (`OX-050` 8-stage pipeline mock in `ox-ui`/CLI, `OX-052` 15-domain catalog mock, `OX-061` hardcoded Prometheus metric `42`)
- **BROKEN:** 4 (`OX-001` anonymous write APIs, `OX-002` `/commands/dispatch` stub + `*` CORS, `OX-003` spoofable PR/commit actor, `OX-004` bare VPS IP leakage)
- **MISSING:** 30

*(Verified via `Import-Csv PARITY.csv | Group-Object current_state`: 4 WORKING + 21 PARTIAL + 3 MOCK + 4 BROKEN + 30 MISSING = 62 rows.)*

## Immediate Blockers & Decisions Needed
1. **Approval to start M0 Security Fixes on feature branches (`fix/m0-security-hardening`)**:
   - Locks down all write endpoints with `401 Unauthorized` until `ox-identity` session/PAT verification is implemented, removes `/api/v1/commands/dispatch`, strips `62.210.92.60` leaks from UI/CLI, and cleans up production UI mocks (`/pipelines`, `/domains`, `/evidence`).
2. **Database Dependencies Policy:** Adding PostgreSQL (`github.com/jackc/pgx/v5`) and Redis (`github.com/redis/go-redis/v9`) Go libraries (MIT/BSD-2-Clause licenses) to `ox-identity` / `ox-repository` / `ox-api` requires Go module download access during container builds.
3. **Production Deployment Hold (Rule 6):** Live `hub.oenexa.com` currently exposes anonymous write APIs (`CRITICAL-01`). Under Rule 6, we do not deploy to production or mutate VPS state without explicit user approval, though urgent patching/staging rollout of M0 fixes is strongly recommended once M0 is tested on the branch.
