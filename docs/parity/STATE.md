# Engineering State Tracker (`docs/parity/STATE.md`)

**Last Updated:** 2026-11-27T02:15:00+01:00  
**Current Phase:** M0 (Security) + M1 (Identity) + M2 (Repository Persistence & Visibility) COMPLETE on Feature Branches  
**Branches:** `feat/m2-repository-persistence` across `ox-engine`, `ox-api`, `ox-identity`, `ox-repository`, `ox-monitor`, `ox-ui`

## PARITY.csv Status Counts (62 Tracked Functions)
- **WORKING:** 30 (`OX-001`..`OX-020`, `OX-022`..`OX-024`, `OX-026`, `OX-027`, `OX-030`, `OX-031`, `OX-034`, `OX-035`, `OX-061`)
- **PARTIAL:** 15
- **MOCK:** 0
- **BROKEN:** 0
- **MISSING:** 17 (down from 21)

*(Verified via `Import-Csv PARITY.csv | Group-Object current_state`: 30 WORKING + 15 PARTIAL + 17 MISSING = 62 rows.)*

## Verified Passing Test Evidence (Zero-Mock Local PostgreSQL 18 + Redis 7 + Real Git)
1. `ox-repository`: `TestM2RepositoryPersistenceAndVisibility` -> PASS (0.10s) — Public vs Private repo creation, GitHub visibility parity (404 for unauthorized on private repo), visibility-filtered List, settings update (description, default_branch, archive flag), Fork tracking with `forked_from_id`, Watch/Unwatch count tracking, Topics management (add/list/delete), Deploy keys management (add/fingerprint/list/delete).
2. `ox-repository`: `TestM2HTTPServerVisibilityAndGitChallenge` -> PASS (0.73s) — Private repo HTTP creation, Anonymous 404, Owner 200, Anonymous Git clone challenge with `401 WWW-Authenticate: Basic realm="OXHUB"`, Topics HTTP endpoints, Deploy keys HTTP endpoints.
3. `ox-repository`: `TestCollabPersistenceIssuesPRsRunsStars` + `TestGitStoreRealBareRepoWorkflow` + `TestServerRealPostgresAndAuthEnforcement` -> ALL PASS.
4. `ox-identity`: `TestM1IdentityDeepSlice` -> PASS (Org hierarchy, WebAuthn, OAuth 2.1 PKCE, RBAC 5-tier role evaluation, SSO, recovery codes, sessions, GPG keys).
5. `ox-api`: `TestLiveFourServiceHubE2E` -> PASS **x2 consecutively** (Run 1: 13.88s, Run 2: 12.55s) across full 4-binary live stack.
6. `ox-ui`: `node --test __tests__\console.test.ts` -> 3/3 PASS; `next build` -> 0 errors, 11/11 routes statically rendered.
7. Cross-repo Law 7 check (`-LiteralPath`, all `.go`/`.ts`/`.tsx`/`.sol` files): `0 files >= 385 lines` across all repos.

## Next Vertical Slice
**M3 — Git Engine, Protocol v2 & Custom SSH Server:**
- Custom Go SSH server or authorized_keys force-command handler with PAM/PostgreSQL key matching
- Smart HTTP Git protocol v2 negotiation (`ls-refs`, `fetch`, `object-format`)
- Server-side pre-receive, update, and post-receive hooks (Four-Eyes enforcement at git wire level, secret scanning)
- Shallow/partial clone support (`--filter=blob:none`), Git GC and pack-objects optimization
