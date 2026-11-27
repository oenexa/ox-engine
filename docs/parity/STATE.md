# Engineering State Tracker (`docs/parity/STATE.md`)

**Last Updated:** 2026-11-27T01:46:00+01:00  
**Current Phase:** M0 (Critical Security Hardening & DB/Redis Wiring) + Core M1 (Identity HTTP/UI, PATs, SSH Keys, MFA) COMPLETE on Feature Branches  
**Branches:** `fix/m0-security-hardening` across `ox-engine`, `ox-api`, `ox-identity`, `ox-repository`, `ox-monitor`, `ox-ui` (`docs/adr-006-stack` in `oenexa-architecture`)

## PARITY.csv Status Counts (62 Tracked Functions)
- **WORKING:** 16 (`OX-001`..`OX-007`, `OX-013`, `OX-015`, `OX-026`, `OX-027`, `OX-030`, `OX-031`, `OX-034`, `OX-035`, `OX-061`)
- **PARTIAL:** 22
- **MOCK:** 0 (down from 3)
- **BROKEN:** 0 (down from 4)
- **MISSING:** 24 (down from 30)

*(Verified via `Import-Csv PARITY.csv | Group-Object current_state`: 16 WORKING + 22 PARTIAL + 24 MISSING = 62 rows.)*

## Verified Passing Test Evidence (Zero-Mock Local PostgreSQL 18 + Redis 7 + Real Git)
1. `ox-engine`: `go test -v -cover ./...` -> PASS (`pkg/auth` 91.7%, `pkg/config` 96.6%, `pkg/db` 95.0%, `pkg/errors` 100%, `pkg/events` 100%, `pkg/logger` 100%, `testing` 100%); `bin/ox.exe validate` -> `Law 7 Checked: All 21 real source files strictly < 385 lines. SUCCESS.`
2. `ox-identity`: `go test -v -cover ./...` -> PASS (`internal/identity` 86.3%, `internal/server` 47.7% against PostgreSQL 18 & Redis 7).
3. `ox-monitor`: `go test -v -cover ./...` -> PASS (`cmd/ox-monitor` 52.2%, `internal/telemetry` 86.4%).
4. `ox-repository`: `go test -v -cover ./...` -> PASS (`internal/collab` 45.7%, `internal/gitstore` 74.7%, `internal/repo` 95.8%, `internal/server` 38.2% against PostgreSQL 18 & real bare Git repos).
5. `ox-api`: `go test -v -cover ./...` -> PASS (`TestM0GatewaySecurityAndRateLimit` 0.01s + `TestLiveFourServiceHubE2E` 13.27s: live 4-binary stack behind `ox-api` covering telemetry, 401 anonymous block, signup/cookie/`/me`, PAT creation & Git HTTPS clone+push, PR open -> Four-Eyes self-review 409 -> 2 distinct reviewers -> merge, security scan, workflow trigger -> `/api/v1/actions`, web commit, SSH key add, logout Redis revocation -> 401).
6. `ox-ui`: `node --test __tests__\console.test.ts` -> 3/3 PASS against real ephemeral HTTP server; `next build` -> 0 errors, 11/11 routes built cleanly.
7. Cross-repo Law 7 check (`-LiteralPath`, all `.go`/`.ts`/`.tsx`/`.sol` files): `0 files >= 385 lines`.

## Immediate Blockers & Decisions Needed
1. **Production Deploy Approval (Rule 6):** Live server (`hub.oenexa.com`) still runs pre-M0 code until user explicitly approves staging/production deployment of M0+M1 fixes (with PostgreSQL migrations `001`–`003`, `OX_AUTH_SECRET`, `OX_GATEWAY_SECRET`, and Redis connectivity).
2. **Next Vertical Slice (`M1 completion + M2 Repository Persistence & Visibility`):** Complete OAuth 2.1 PKCE HTTP endpoints, WebAuthn HTTP endpoints, repo metadata/visibility (`public`/`private`/`internal`) in PostgreSQL `repositories` table, fork/star/watch persistence, and merge to next milestone slice.
