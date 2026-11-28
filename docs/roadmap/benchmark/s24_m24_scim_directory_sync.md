# Stage S24 / Milestone M24 Benchmark: SCIM 2.0 & Enterprise Directory Synchronization (`OX-EXT-008`, `OX-070`)

**Date:** 2026-11-28  
**Target Milestone:** M24 (SCIM 2.0 & Enterprise Directory Synchronization)  
**Parity ID:** `OX-070`  
**Classification:** Post-v1.0 Enterprise Banking-Grade Feature  

---

## 1. Executive Summary & Problem Formulation
Enterprise environments utilizing central identity providers (Okta, Microsoft Entra ID / Azure AD, PingFederate, OneLogin) require automated user lifecycle management. Manual user creation and revocation introduces significant operational overhead and catastrophic security risks (e.g. terminated personnel retaining active repository and token access).

Milestone M24 delivers a pure native Go **SCIM 2.0 Directory Synchronization Engine** conforming to RFC 7643 and RFC 7644:
1. **RFC 7643 Schema Compliance**: Implements standard `urn:ietf:params:scim:schemas:core:2.0:User`, `urn:ietf:params:scim:schemas:core:2.0:Group`, and `ListResponse` structures.
2. **Just-In-Time (JIT) Enterprise User Provisioning**: Automatically provisions local platform users and maps organization memberships on inbound IdP sync events.
3. **Automated Instant Deprovisioning**: Processing `active: false` or HTTP `DELETE` immediately revokes access, suspends account credentials, and invalidates active session tokens.
4. **Group-to-Team Mapping**: Synchronizes IdP security groups directly to organization teams.
5. **Secure Token Management**: Generates dedicated SHA-256 hashed bearer tokens (`ox_scim_...`) configured via CLI and web UI.

---

## 2. Quantitative Verification Results

| Test Suite | Scope | Target | Result | Latency |
|---|---|---|---|---|
| `ox-identity/internal/identity` | Token hashing, JIT provisioning, user patch, group membership | `TestSCIMLifecycleAndDirectorySync` | **PASS** | 0.21s |
| `ox-identity/internal/server` | SCIM 2.0 Users/Groups protocol, bearer auth, error schemas | `TestM24SCIMHTTPAndDirectorySync` | **PASS** | 0.09s |
| `ox-engine/cmd/ox` | CLI commands `ox org scim <tokens\|token-create\|token-revoke\|users>` | `TestOXCLISCIMCommands` | **PASS** | 0.00s |
| `ox-api/testing` | Gateway proxy routing, SCIM token issuance & JIT provisioning | `TestLiveFourServiceHubE2E` | **PASS** | 11.94s |
| `ox-ui` | Next.js 15 production build with `SCIMTab.tsx` | `npm run build` | **PASS** | 2.1s |
| Cross-Repo Audit | Law 7 Source File Line Ceiling (< 385 lines) | All `.go`, `.ts`, `.tsx`, `.sol` | **100% PASS** | 0 violations |

---

## 3. Architecture & API Specifications

### Database Schema (PostgreSQL 18 Migration `006_m24_scim_directory_sync.sql`)
- `org_scim_tokens`: Stores hashed IdP bearer tokens, preview strings, and expiration metadata.
- `org_scim_users`: Maps external IdP IDs to platform user IDs with JSONB SCIM attributes.
- `org_scim_groups`: Stores group definitions mapped to organizations.
- `org_scim_group_members`: Join table tracking group memberships.

### REST API Endpoints
- `GET /api/v1/orgs/{slug}/scim/tokens`: Lists active SCIM sync tokens for an organization.
- `POST /api/v1/orgs/{slug}/scim/tokens`: Issues a new SCIM bearer token (`ox_scim_...`).
- `DELETE /api/v1/orgs/{slug}/scim/tokens/{id}`: Revokes an active SCIM bearer token.
- `GET /api/v1/scim/v2/organizations/{slug}/Users`: SCIM 2.0 user search and pagination endpoint.
- `POST /api/v1/scim/v2/organizations/{slug}/Users`: SCIM 2.0 user provisioning endpoint.
- `GET /api/v1/scim/v2/organizations/{slug}/Users/{id}`: Retrieves single SCIM user representation.
- `PATCH /api/v1/scim/v2/organizations/{slug}/Users/{id}`: Updates user state (e.g. activation/deactivation).
- `DELETE /api/v1/scim/v2/organizations/{slug}/Users/{id}`: Deprovisions user from organization.
- `GET/POST /api/v1/scim/v2/organizations/{slug}/Groups`: Group query and provisioning endpoints.
