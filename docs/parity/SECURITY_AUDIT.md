# Security Audit Tracker (`docs/parity/SECURITY_AUDIT.md`)

**Updated:** 2026-11-27 (Post-M0 + Core M1 Local Verification)  
**Target Codebase:** `ox-api`, `ox-identity`, `ox-repository`, `ox-monitor`, `ox-ui`, `ox-engine` (`fix/m0-security-hardening` branches).  
**Production Note (Rule 6):** Production server (`hub.oenexa.com`) has NOT been mutated or deployed yet; awaiting user deployment approval.

---

## Verification Matrix (Branch `fix/m0-security-hardening`)

| Finding | Severity | Branch Status | Evidence |
| :--- | :--- | :--- | :--- |
| `[CRITICAL-01]` Anonymous write APIs (`POST/PATCH/PUT/DELETE`, `git-receive-pack`) | CRITICAL | **FIXED ON BRANCH** | Gateway `requiresAuth` (`middleware.go`) + `ox-repository` `requireAuth` & `handleGitHTTP` reject unauthenticated requests with `401 Unauthorized` (`WWW-Authenticate: Basic realm="OXHUB"` on `/git/`). Verified in `TestM0GatewaySecurityAndRateLimit`, `TestServerRealPostgresAndAuthEnforcement`, `TestLiveFourServiceHubE2E`. |
| `[CRITICAL-02]` `/api/v1/commands/dispatch` stub & `*` CORS | CRITICAL | **FIXED ON BRANCH** | Dispatch endpoint removed; strict CORS allowlist enforced (`evil.com` denied `ACAO`, `hub.oenexa.com` allowed). Verified in `TestM0GatewaySecurityAndRateLimit`. |
| `[CRITICAL-03]` Spoofable Actor Identity & Four-Eyes bypass | CRITICAL | **FIXED ON BRANCH** | Gateway strips untrusted `X-OX-*` headers (`auth.StripUntrustedHeaders`), signs verified claims with HMAC-SHA256 (`auth.SignGatewayIdentity`), backend services verify signature and ignore client actor fields. Verified across 3 distinct users in `TestLiveFourServiceHubE2E`. |
| `[HIGH-01]` Infrastructure IP (`62.210.92.60`) & OS paths leaked in UI/CLI | HIGH | **FIXED ON BRANCH** | Removed from `Navbar.tsx`, `CodeTab.tsx`, `apiClient.ts`, `app/new/page.tsx`, `app/repos/page.tsx`, `ox-engine/cmd/ox/main.go`. |
| `[HIGH-02]` Unthrottled `/security` & `/actions/run` DoS & missing Identity HTTP auth | HIGH | **PARTIAL-FIXED ON BRANCH** | Redis per-IP rate limiting (`20/min` expensive endpoints) implemented & tested (`TestM0GatewaySecurityAndRateLimit`). `ox-identity` HTTP signup/login/logout/`me`/MFA/PAT/SSH-keys endpoints & Redis lockout/revocation tested (`TestIdentityHTTPRealPostgresIntegration`). Repo private/public visibility & Git pre-receive secret hook remain for M2/M6. |
| `[MEDIUM-01]` Cookie flags & CSRF hardening | MEDIUM | **PARTIAL-FIXED ON BRANCH** | Session cookies use `HttpOnly`, `SameSite=Lax`, `Secure` in `OX_ENV=production`, and Redis `jti` revocation on logout. Double-submit/origin CSRF token check on browser mutations recommended alongside M2. |
