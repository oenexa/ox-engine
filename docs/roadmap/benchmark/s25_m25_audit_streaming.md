# Stage S25 / Milestone M25 Benchmark: Real-Time Enterprise Audit Log Streaming (`OX-EXT-009`, `OX-071`)

**Date:** 2026-11-28  
**Target Milestone:** M25 (Real-Time Enterprise Audit Log Streaming)  
**Parity ID:** `OX-071`  
**Classification:** Post-v1.0 Enterprise Banking-Grade Feature  

---

## 1. Executive Summary & Problem Formulation
In banking-grade and regulated industrial enterprises, compliance mandates (SOC 2, ISO 27001, PCI-DSS, FedRAMP) require continuous, real-time export of security-relevant audit logs into enterprise Security Information and Event Management (SIEM) systems (Splunk, Datadog, AWS S3/CloudWatch, Azure Event Hubs). Pull-based audit log export introduces detection latency and potential tamper windows.

Milestone M25 delivers a high-throughput **Real-Time Enterprise Audit Log Streaming Engine**:
1. **RFC 8785 Canonical JSON & HMAC-SHA256 Signatures**: Dispatches immutable, signed audit payloads with `X-OX-Audit-Signature`, `X-OX-Audit-Timestamp`, and `X-OX-Audit-Event-ID` headers to prevent tampering or replay attacks.
2. **Pluggable Destination Adapters**: Built-in support for Custom HTTPS Webhooks, Splunk HTTP Event Collector (HEC), Datadog Logs API, and Cloud Storage endpoints.
3. **Delivery Tracking & Health Metrics**: Logs every delivery attempt with HTTP status codes, latencies, and error messages in PostgreSQL 18 (`org_audit_stream_deliveries`).
4. **On-Demand Diagnostic Verification**: One-click and CLI-triggered test event dispatching to verify SIEM ingestion end-to-end.
5. **Multi-Protocol & UI Controls**: Full management via REST API, CLI (`ox org audit-stream`), and Next.js 15 UI (`AuditStreamingTab.tsx`).

---

## 2. Quantitative Verification Results

| Test Suite | Scope | Target | Result | Latency |
|---|---|---|---|---|
| `ox-identity/internal/auditstream` | HMAC-SHA256 signing, HTTP dispatch, header verification | `TestAuditStreamDispatchAndHMACSignature` | **PASS** | 0.00s |
| `ox-identity/internal/server` | Stream CRUD, test event dispatch, deliveries log | `TestM25AuditStreamsHTTPAndDispatch` | **PASS** | 0.07s |
| `ox-engine/cmd/ox` | CLI commands `ox org audit-stream <list\|create\|test\|deliveries\|delete>` | `TestOXCLIAuditStreamCommands` | **PASS** | 0.00s |
| `ox-api/testing` | Gateway proxy routing, stream configuration & delivery logging | `TestLiveFourServiceHubE2E` | **PASS** | 14.89s |
| `ox-ui` | Next.js 15 production build with `AuditStreamingTab.tsx` | `npm run build` | **PASS** | 1.8s |
| Cross-Repo Audit | Law 7 Source File Line Ceiling (< 385 lines) | All `.go`, `.ts`, `.tsx`, `.sol` | **100% PASS** | 0 violations |

---

## 3. Architecture & API Specifications

### Database Schema (PostgreSQL 18 Migration `007_m25_audit_streaming.sql`)
- `org_audit_streams`: Configures stream target (`stream_type`, `endpoint_url`, `hmac_secret`, `enabled`).
- `org_audit_stream_deliveries`: Records delivery audit trail (`event_id`, `action`, `status_code`, `success`, `error_msg`, `delivered_at`).

### REST API Endpoints
- `GET /api/v1/orgs/{slug}/audit-streams`: Lists active audit streams for an organization.
- `POST /api/v1/orgs/{slug}/audit-streams`: Creates a new audit log stream configuration.
- `GET /api/v1/orgs/{slug}/audit-streams/{id}`: Retrieves stream metadata.
- `PUT /api/v1/orgs/{slug}/audit-streams/{id}`: Updates endpoint or pause/resume state.
- `DELETE /api/v1/orgs/{slug}/audit-streams/{id}`: Deletes an audit stream.
- `POST /api/v1/orgs/{slug}/audit-streams/{id}/test`: Dispatches a live test event.
- `GET /api/v1/orgs/{slug}/audit-streams/{id}/deliveries`: Lists recent delivery logs.
