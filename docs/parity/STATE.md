# Engineering State Tracker (`docs/parity/STATE.md`)

**Last Updated:** 2026-11-27T02:08:00+01:00  
**Current Phase:** M0 (Security Hardening) + M1 (Identity & Access Complete) COMPLETE on Feature Branches  
**Branches:** `feat/m1-identity-complete` across `ox-engine`, `ox-api`, `ox-identity`, `ox-repository`, `ox-monitor`, `ox-ui`

## PARITY.csv Status Counts (62 Tracked Functions)
- **WORKING:** 25 (`OX-001`..`OX-018`, `OX-026`, `OX-027`, `OX-030`, `OX-031`, `OX-034`, `OX-035`, `OX-061`)
- **PARTIAL:** 16
- **MOCK:** 0
- **BROKEN:** 0
- **MISSING:** 21 (down from 24)

*(Verified via `Import-Csv PARITY.csv | Group-Object current_state`: 25 WORKING + 16 PARTIAL + 21 MISSING = 62 rows.)*

## Verified Passing Test Evidence (Zero-Mock Local PostgreSQL 18 + Redis 7 + Real Git)
1. `ox-identity`: `TestM1IdentityDeepSlice` -> PASS (11 full vertical scenarios: Org creation, profile update, email verify token, password reset token, 8-code recovery regen & consumption, GPG armored key add/list/delete, session record & Redis revocation, OAuth 2.1 PKCE S256 code issue & exchange, org invites & accept, team PG member management, custom roles & 5-tier role hierarchy / ABAC evaluation, SSO provider lookup & login begin).
2. `ox-identity`: `TestIdentityHTTPRealPostgresIntegration` -> PASS (HTTP signup, session cookie, me profile, PAT create).
3. `ox-identity`: `TestPGStoreRealDatabaseAndRedis` -> PASS (User lifecycle, salted SHA-256 passwords, TOTP MFA, PATs, SSH keys, audit logs).
4. `ox-api`: `TestLiveFourServiceHubE2E` -> PASS **x2 consecutively** (Run 1: 13.68s, Run 2: 11.97s) — live 4-binary stack behind `ox-api` covering telemetry, 401 anonymous block, signup/cookie/`/me`, PAT creation & Git HTTPS clone+push, PR open -> Four-Eyes self-review 409 -> 2 distinct reviewers -> merge, security scan, workflow trigger -> `/api/v1/actions`, web commit, SSH key add, logout Redis revocation -> 401.
5. `ox-ui`: `node --test __tests__\console.test.ts` -> 3/3 PASS; `next build` -> 0 errors, 11/11 routes built cleanly.
6. Cross-repo Law 7 check (`-LiteralPath`, all `.go`/`.ts`/`.tsx`/`.sol` files): `0 files >= 385 lines` across all repos.

## Next Vertical Slice
**M2 — Repository Management & Persistence:**
- Extended `repositories` schema with visibility (`public`/`private`/`internal`), `default_branch`, `is_fork`, `forked_from`, `is_archived`, `is_template`, `topics`, `license_spdx`, `language`.
- PostgreSQL repo catalog replacement of in-memory store in `ox-repository`.
- Repository visibility enforcement across UI, API, and Git Smart HTTP clone/push.
- Fork & upstream tracking, star/watch tables, deploy keys.
