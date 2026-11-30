# Stage S31 / Milestone M31 Benchmark: Enterprise Managed Users (EMU) & OIDC Identity Provider Attribute Mapping

**Function ID:** `OX-EXT-015` / `OX-077`  
**GitHub Benchmark:** GitHub Enterprise Managed Users (EMU) & OIDC / SAML Attribute Mapping  
**Target Parity:** 1:1 Pure Own Logic Implementation  
**Execution Phase:** S31 / M31  

---

## 1. Enterprise Problem & Motivation
In banking, institutional capital markets, and defense-grade environments, enterprises cannot allow developers to use unmanaged personal accounts or freely create uncontrolled repositories. Under strict compliance frameworks (SOC 2 Type II, ISO 27001, FFIEC, GDPR):
1. **Centralized Lifecycle Authority:** The enterprise Identity Provider (Entra ID, Okta, PingFederate, Keycloak) must be the sole authority that provisions, updates, and suspends accounts.
2. **Deterministic Role & Department Mapping:** Enterprise OIDC ID token claims (such as `roles`, `department`, `groups`, `job_title`) must automatically translate into internal repository permissions and organization roles without manual intervention.
3. **Data Loss Prevention (DLP) Containment:** Enterprise Managed Users must be strictly prohibited from creating personal/untracked repositories, forking enterprise repositories into personal namespaces, or joining outside untrusted organizations.
4. **Namespace Governance:** Managed usernames must carry deterministic identifiers (e.g., `alice_corp` or `user@corp.internal`) to cleanly distinguish enterprise users from external contributors.

---

## 2. GitHub 1:1 Architectural Parity Comparison

| Feature Capability | GitHub Enterprise EMU | OX HUB Native Implementation (`ox-identity`) | Parity Status |
|---|---|---|---|
| **Identity Source of Truth** | OIDC / SAML 2.0 IdP Claims | Pure Go OIDC Claims Evaluator (`internal/emu`) | 1:1 Match (Pure Go) |
| **Namespace Suffixing** | `<username>_<enterprise>` suffix | Configurable prefix/suffix pattern (`user_corp`, `<name>@corp`) | 1:1 Match |
| **Claim-to-Role Mapping** | Group and role attribute mapping | Flexible JSONB rule mappings (`groups:sec-leads -> security_manager`) | 1:1 Match |
| **Repository Creation Guard** | Disallows personal repo creation | Gateway & Service-level EMU enforcement check | 1:1 Match (Fail-Closed) |
| **Enterprise Isolation** | Restricts external org membership | Institutional tenant boundaries enforced in PostgreSQL 18 | 1:1 Match |
| **Deprovisioning Cascade** | Suspends user on IdP session revocation | Instant session invalidation in Redis 7 + PG18 status flag | 1:1 Match |
| **Administration Console** | Enterprise settings UI + API | Next.js 15 `EMUTab.tsx` + `ox emu` CLI | 1:1 Match |

---

## 3. Database Schema Blueprint (`029_m31_enterprise_managed_users.sql`)
1. `org_emu_configs`:
   - `org_id` / `org_slug` (VARCHAR PK)
   - `enabled` (BOOLEAN)
   - `enforce_namespace_suffix` (VARCHAR)
   - `allow_personal_repos` (BOOLEAN DEFAULT FALSE)
   - `claim_mappings` (JSONB)
   - `oidc_issuer_url` (VARCHAR)
   - `oidc_client_id` (VARCHAR)
   - `created_at`, `updated_at` (TIMESTAMPTZ)
2. `emu_user_profiles`:
   - `user_id` (VARCHAR PK)
   - `org_slug` (VARCHAR)
   - `external_id` (VARCHAR)
   - `managed_username` (VARCHAR)
   - `department` (VARCHAR)
   - `cost_center` (VARCHAR)
   - `assigned_roles` (TEXT[])
   - `is_managed` (BOOLEAN DEFAULT TRUE)
   - `synced_at` (TIMESTAMPTZ)

---

## 4. Verification Gate Criteria
1. PostgreSQL 18 migration `029_m31_enterprise_managed_users.sql` applied to `ox_platform_test`.
2. Pure Go evaluator in `ox-identity/internal/emu/` verifying claim mapping, namespace validation, and personal repo gating.
3. HTTP handlers in `ox-identity` for EMU settings, profile provisioning, and claim sync.
4. CLI command `ox emu` in `ox-engine`.
5. Next.js 15 UI component in `ox-ui`.
6. Live Gateway E2E integration test verifying EMU token evaluation through `ox-api`.
