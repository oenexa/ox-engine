# Phase 0: Security Audit (`docs/parity/SECURITY_AUDIT.md`)

**Audit Date:** 2026-11-27  
**Audited Live Target:** `https://hub.oenexa.com` & `https://ox-api.oenexa.com` + Source Code (`ox-api`, `ox-repository`, `ox-identity`, `ox-ui`).  
**Policy:** Fix all CRITICAL findings before any M1+ feature work (`Master Prompt §3 & §6`).

---

## Live Non-Destructive Probe Results (Anonymous Caller)

```text
GET  https://hub.oenexa.com/api/v1/repos             -> HTTP 200 (lists all 38 bare Git repos publicly)
POST https://hub.oenexa.com/api/v1/commands/dispatch -> HTTP 200 {"command":"id","dispatched":true,"status":"ACCEPTED"}
POST https://hub.oenexa.com/api/v1/repos             -> HTTP 400 {"error":"invalid repository name"}   (reached repo logic with NO auth!)
POST https://hub.oenexa.com/api/v1/repos/ox-engine/commit -> HTTP 400 {"error":"valid file path required"} (reached git write with NO auth!)
```

---

## Findings Matrix

### [CRITICAL-01] Unauthenticated Repository Creation, Git Write, Merge, Issue, PR, and Action Execution
- **Where:**
  - `ox-api/internal/server/server.go:69–79` (proxies all routes without verifying Bearer token / session cookie)
  - `ox-repository/internal/server/server.go:34–44` & `handlers_collab.go:12–187`
  - `ox-identity/internal/server/server.go:19–22` (`POST /api/v1/orgs`, `POST /api/v1/users`, `POST /api/v1/authz/check`)
- **Impact:** Any anonymous internet client can call:
  - `POST /api/v1/repos` to create arbitrary bare Git repositories on disk.
  - `POST /api/v1/repos/ox-engine/commit` to overwrite files directly on `main` in production source repositories!
  - `POST /api/v1/repos/{name}/pulls/{num}/merge` to merge branches, `POST .../actions/run` to trigger scans (DoS), `POST .../issues`, `POST /api/v1/orgs`, `POST /api/v1/users`.
- **M0 Fix:** Enforce fail-closed authentication middleware on `ox-api` and `ox-repository`/`ox-identity` for ALL write operations (`POST`, `PATCH`, `PUT`, `DELETE`, and `/api/v1/authz/*`). Public unauthenticated access must only permit safe read-only operations (or require login once visibility controls are added in M2). Reject missing/invalid credentials with `401 Unauthorized` before touching Git or state.

### [CRITICAL-02] Unauthenticated Command Dispatch Stub & Global Wildcard CORS
- **Where:** `ox-api/internal/server/server.go:84–91` (`Access-Control-Allow-Origin: *`) and `L130–L148` (`POST /api/v1/commands/dispatch`).
- **Impact:** Any third-party website or anonymous script can POST commands cross-origin to `https://hub.oenexa.com/api/v1/commands/dispatch` and receive `200 ACCEPTED`. Even though currently a stub, exposing an unauthenticated command endpoint and `*` CORS on a control plane violates OWASP ASVS L2.
- **M0 Fix:** Remove `/api/v1/commands/dispatch` stub cleanly; restrict CORS origins to `https://hub.oenexa.com` (and explicit dev origin `http://localhost:3000` only when `APP_ENV != production`), not `*` when credentials/cookies are sent.

### [CRITICAL-03] Spoofable Actor Identity & Four-Eyes Governance Bypass
- **Where:** `ox-ui/components/repo/PullRequestsTab.tsx:113` (client text input `actor`), `ox-repository/internal/server/handlers_collab.go:118`, `CodeTab.tsx:60`, `IssuesTab.tsx:20`.
- **Impact:** Even with Four-Eyes logic checking `creator != reviewer != approver`, an attacker simply sends `"creator":"alice"`, then `"actor":"bob"`, then `"actor":"carol"` in JSON payloads — completely defeating Four-Eyes approval enforcement on PR merges!
- **M0 Fix:** Server-side handlers must extract `actor` exclusively from the authenticated session / verified JWT (`X-OX-Subject` injected by gateway after validating cryptographic token / `ox-identity` session, stripped on untrusted ingress!).

### [HIGH-01] Infrastructure IP & Internal Filesystem Path Exposure in UI & CLI
- **Where:**
  - `ox-ui/components/Navbar.tsx:60`: exposes bare-metal server IP `<span>62.210.92.60</span>` in global public header!
  - `ox-ui/components/repo/CodeTab.tsx:130`: exposes `ubuntu@62.210.92.60:/opt/oenexa/repos/${repoName}.git` publicly on every repository page!
  - `ox-ui/lib/apiClient.ts:35`: exposes `node: "62.210.92.60 (Bare-Metal Cluster)"`.
  - `ox-engine/cmd/ox/main.go:149`: exposes `Target: Production VPS (62.210.92.60)`.
- **Impact:** Discloses origin server IP behind TLS/CDN, Linux SSH username (`ubuntu`), and internal disk layout (`/opt/oenexa/repos/`), aiding targeted SSH/IP brute-force and infrastructure reconnaissance.
- **M0 Fix:** Replace bare IP and `ubuntu@` host paths in UI/APIs with canonical hostnames (`hub.oenexa.com`, `git@hub.oenexa.com` or `ssh://git@hub.oenexa.com/...`).

### [HIGH-02] Git Smart HTTP Anonymous Exposure & Path Sanitization Gaps
- **Where:** `ox-repository/internal/server/git_http.go:25–39` (`/git/` CGI route) and `ox-repository/internal/gitstore/git.go:68`.
- **Impact:**
  1. `/git/` exposes all repositories anonymously (acceptable only for explicitly `public` repos once repo visibility is tracked; currently zero private-repo guard exists).
  2. `ox-repository/internal/gitstore/ops.go:205` calls `ScanRepo` synchronously on `GET /api/v1/repos/{name}/security` reading up to 250 files per HTTP request without rate limiting or caching — enabling CPU/I/O DoS via repeated anonymous GETs.
  3. `ox-identity` HTTP server does not expose login/logout/OAuth token/MFA endpoints yet, leaving `ox-ui` with zero real login flow.
- **M0/M1 Fix:** Add auth guard + Redis rate limiting in M0/M1, add private/public repo visibility enforcement in M2/M3, and verify Git ref/path arguments reject all option-injection (`--upload-pack=`, `-` prefix) in `gitstore`.

### [MEDIUM-01] No CSRF Protection, Audit Trail Non-Persistence, & Unsanitized HTML Future Risk
- When session cookies are introduced in M0/M1, enforce `HttpOnly`, `Secure`, `SameSite=Lax`, plus CSRF token validation on state-changing browser requests.
- `README.md` currently uses `<pre>` (safe text-only); when implementing Markdown rendering in M4, enforce strict HTML sanitization (`rehype-sanitize` / server allowlist) to prevent stored XSS.
