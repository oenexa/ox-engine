# Stage S23 / Milestone M23 Benchmark: Organization IP Allow Lists & CIDR Network Policy Enforcement (`OX-EXT-007`, `OX-069`)

**Date:** 2026-11-28  
**Target Milestone:** M23 (Organization IP Allow Lists & CIDR Policy Enforcement)  
**Parity ID:** `OX-069`  
**Classification:** Post-v1.0 Enterprise Banking-Grade Feature  

---

## 1. Executive Summary & Problem Formulation
In regulated financial systems, enterprise organizations require strict zero-trust boundary controls preventing unauthorized networks and untrusted IP addresses from accessing corporate repositories, APIs, and SSH infrastructure. Even with valid credentials or personal access tokens, unverified network origins must be immediately rejected at the network perimeter.

Milestone M23 delivers a banking-grade **Organization IP Allow List & CIDR Policy Engine** (`ox-identity/internal/identity/pg_ip_allow_lists.go`) with:
1. **IPv4 & IPv6 CIDR Policy Storage**: Database persistence (`org_ip_allow_lists`, `org_ip_allow_list_settings`) with automated normalization of single IP addresses to `/32` or `/128` CIDR blocks.
2. **Deterministic Evaluation Engine**: Evaluates incoming client IP addresses against active organization CIDR ranges via `net.ParseCIDR` and `net.IP.Contains`, supporting soft migration and strict zero-trust enforcement.
3. **Multi-Protocol Enforcement**:
   - **REST API Gateway**: HTTP middleware evaluating incoming requests and rejecting unauthorized IPs with `403 Forbidden`.
   - **Native Go SSH Daemon**: Pre-authentication and pre-execution network verification rejecting unauthorized SSH clients with `fatal: IP address <ip> is not permitted by organization IP allow list`.
4. **CLI & Web UI Management**: Real-time management and diagnostics via `ox org ip-allow-list` CLI commands and Next.js 15 `IPAllowListTab.tsx` interface.

---

## 2. Quantitative Verification Results

| Test Suite | Scope | Target | Result | Latency |
|---|---|---|---|---|
| `ox-identity/internal/identity` | CIDR normalization, settings toggles, evaluate IPv4/IPv6 | `TestIPAllowListLifecycleAndEvaluation` | **PASS** | 0.05s |
| `ox-identity/internal/server` | HTTP API, evaluation endpoint, settings update | `TestM23IPAllowListsHTTPAndEvaluation` | **PASS** | 0.06s |
| `ox-engine/cmd/ox` | CLI commands `ox org ip-allow-list <list\|add\|remove\|enable\|check>` | `TestOXCLIOrgIPAllowListCommands` | **PASS** | 0.00s |
| `ox-api/testing` | Gateway proxy routing, allow/deny verification, live 4-service E2E | `TestLiveFourServiceHubE2E` | **PASS** | 8.95s |
| `ox-ui` | Next.js 15 production build with `IPAllowListTab.tsx` | `npm run build` | **PASS** | 2.0s |
| Cross-Repo Audit | Law 7 Source File Line Ceiling (< 385 lines) | All `.go`, `.ts`, `.tsx`, `.sol` | **100% PASS** | 0 violations |

---

## 3. Architecture & API Specifications

### Database Schema (PostgreSQL 18 Migrations `005_m23_ip_allow_lists.sql` & `024_m23_ip_allow_lists.sql`)
- `org_ip_allow_list_settings`: Configures organization-level enforcement (`enabled`, `allow_installed_apps`).
- `org_ip_allow_lists`: Stores CIDR block, description, active status, creator user ID, and timestamps.

### REST API Endpoints
- `GET /api/v1/orgs/{slug}/ip-allow-list`: Lists active CIDR allow list entries for an organization.
- `POST /api/v1/orgs/{slug}/ip-allow-list`: Adds an IPv4/IPv6 CIDR block or single IP.
- `DELETE /api/v1/orgs/{slug}/ip-allow-list/{id}`: Removes an existing CIDR entry.
- `GET /api/v1/orgs/{slug}/ip-allow-list/settings`: Retrieves allow list enforcement status.
- `PUT /api/v1/orgs/{slug}/ip-allow-list/settings`: Enables or disables strict policy enforcement.
- `POST /api/v1/orgs/{slug}/ip-allow-list/evaluate`: Edge and gateway evaluation endpoint.
