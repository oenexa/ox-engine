# S21 / M21 Milestone Benchmark: Fine-Grained Repository-Scoped Personal Access Tokens

**Milestone:** M21 / S21  
**Target Feature:** `OX-EXT-005` / `OX-067`  
**GitHub Reference:** GitHub Fine-Grained Personal Access Tokens (beta/GA), Resource-level repository targeting (`all_repositories` vs `selected_repositories`), Granular repository permissions (read/write per resource), Organization approval requests  
**Security Standard:** Principle of Least Privilege (PoLP), Zero Trust Architecture, Non-Repudiation, Scoped Expiration

---

## 1. GitHub Architecture vs Oenexa Hub Native Implementation

| Dimension | GitHub Fine-Grained PATs | Oenexa Hub (`ox-platform`) Native Implementation |
|---|---|---|
| **Token Prefix & Format** | `github_pat_` prefix with base62/base64 encoded payloads | `ox_pat_` prefix with cryptographically random hex payload and SHA-256 server hash |
| **Repository Scoping** | All repositories vs Selected specific repositories | Native `target_all_repos` boolean and `selected_repos` string array filtering on every request |
| **Resource Granularity** | Repository permissions: Contents, Issues, Pull Requests, Secrets, Actions | Granular permissions map: `code` (`read`/`write`), `issues` (`read`/`write`), `pull_requests` (`read`/`write`), `secrets` (`read`/`write`), `workflows` (`read`/`write`) |
| **Organization Governance** | Organization owner approval required before token becomes active for org resources | Native `token_approval_requests` table with pending, approved, and rejected states |
| **Approval Flow** | Org admin web interface and REST API | Dedicated endpoints: `GET /api/v1/orgs/{org}/token-requests` and `POST /review` |
| **Verification Latency** | Centralized auth gateway check | High-performance in-memory and PostgreSQL index lookup (`token_hash`) with atomic validation |
| **Lifecycle & Revocation** | User or organization revocation with immediate session termination | Instant revocation in PostgreSQL and Redis session invalidation cache |

---

## 2. Parity Test Cases & Verification Gate
1. **`TC-M21-01` (Unit & Token Store):** Creation of fine-grained tokens with resource constraints, target repository validation, expiration enforcement, and granular permission checking.
2. **`TC-M21-02` (Organization Approvals):** Token approval request generation for org-scoped tokens, admin review approval/rejection, and access blocking while pending.
3. **`TC-M21-03` (HTTP REST Endpoints):** `POST /api/v1/auth/fine-grained-tokens`, `GET /api/v1/auth/fine-grained-tokens`, `DELETE /api/v1/auth/fine-grained-tokens/{id}`, `POST /api/v1/auth/fine-grained-tokens/{id}/verify`, `GET /api/v1/orgs/{org}/token-requests`.
4. **`TC-M21-04` (CLI Integration):** Real Go CLI commands `ox auth token create-fg`, `ox auth token list-fg`, `ox auth token revoke-fg`, `ox auth token verify-fg`.
5. **`TC-M21-05` (Live 4-Service E2E):** Verification through live gateway proxy with real PostgreSQL 18 and Redis 7 under loopback isolation (`127.0.0.1`).
