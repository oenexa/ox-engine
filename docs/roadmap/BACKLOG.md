# Future Enterprise Backlog (`docs/roadmap/BACKLOG.md`)

In accordance with Section 6 of `OXHUB_STAGE_GATED_DEV_PROMPT.md`, all core GitHub 1:1 parity milestones (**M0 through M16**, stages **S0 through S16**, 62/62 functions) are **100% COMPLETE**.

The following capabilities are enterprise expansion candidates proposed for future banking-grade releases beyond 1:1 parity:

---

## Proposed Future Items

| ID | Title | Description | Target Phase | State |
|---|---|---|---|---|
| **OX-EXT-001** | Hardware Security Module (HSM) FIPS 140-3 | Native integration with PKCS#11 hardware security modules for commit signing and deploy keys | Post-v1.0 Enterprise | **COMPLETED (S17 / M17)** |
| **OX-EXT-002** | Multi-Region Git LFS Geo-Replication | S3/GCS/MinIO backend abstraction with cross-region deduplication for global clusters | Post-v1.0 Enterprise | **COMPLETED (S19 / M19)** |
| **OX-EXT-003** | Automated Secret Revocation Webhooks | Real-time push-protection webhooks alerting secret managers (Vault, AWS Secrets Manager) on commit | Post-v1.0 Enterprise | **COMPLETED (S18 / M18)** |
| **OX-EXT-004** | Air-Gapped High-Availability Clustering | Raft-replicated metadata and active-active Go SSH daemon load balancing | Post-v1.0 Enterprise | **COMPLETED (S20 / M20)** |
| **OX-EXT-005** | Fine-Grained Personal Access Tokens | Resource-level repository targeting, granular permission maps, and organization approvals | Post-v1.0 Enterprise | **COMPLETED (S21 / M21)** |
| **OX-EXT-006** | Speculative Merge Queue Execution | Speculative rollups, optimistic concurrent CI execution, and automated ejection cascades | Post-v1.0 Enterprise | **COMPLETED (S22 / M22)** |
| **OX-EXT-007** | Organization IP Allow Lists & CIDR Policy Enforcement | Strict IPv4/IPv6 CIDR subnet filtering across API Gateway and native Go SSH daemon | Post-v1.0 Enterprise | **COMPLETED (S23 / M23)** |
| **OX-EXT-008** | SCIM 2.0 & SAML 2.0 Enterprise Directory Sync | Automated JIT user provisioning, group-to-team synchronization, token-based SCIM endpoints, and instant deprovisioning | Post-v1.0 Enterprise | **COMPLETED (S24 / M24)** |
| **OX-EXT-009** | Real-Time Enterprise Audit Log Streaming | Streaming RFC 8785 audit events to SIEMs (Splunk, Datadog, AWS S3/CloudWatch, Azure Event Hubs) with HMAC-SHA256 signatures | Post-v1.0 Enterprise | **COMPLETED (S25 / M25)** |
| **OX-EXT-010** | Enterprise Custom Ruleset Policies with Dry-Run Evaluation | Evaluation of commit metadata, branch rules, and path-based code ownership rules with dry-run audit mode before strict rejection | Post-v1.0 Enterprise | **COMPLETED (S26 / M26)** |
| **OX-EXT-011** | Enterprise SAML 2.0 Single Sign-On (SSO) with Cryptographic Assertion Verification | Enterprise IdP federation (Okta, Entra ID, PingFederate), XML digital signatures, JIT user provisioning, and org-level enforcement | Post-v1.0 Enterprise | **COMPLETED (S27 / M27)** |
| **OX-EXT-012** | SLSA Level 3 In-Toto Cryptographic Software Supply Chain Attestations & Artifact Provenance Ledger | In-toto v1.0 Statement & SLSA v1.0 Provenance predicate, RSA/Ed25519 cryptographic signing & bundle verification, PG18 ledger, ox CLI, UI | Post-v1.0 Enterprise | **COMPLETED (S28 / M28)** |
| **OX-EXT-013** | Enterprise Secret Scanning Custom Patterns Engine with Push Protection Dry-Run | Proprietary regex and Shannon entropy pattern definition, dry-run audit metrics vs blocking push protection, live validation hooks | Post-v1.0 Enterprise | **COMPLETED (S29 / M29)** |
| **OX-EXT-014** | Private Vulnerability Reporting (PVR) & Collaborative Security Advisory Workspaces | Confidential external zero-day reporting, ephemeral git branch workspaces, multi-maintainer discussion, CVE allocation, coordinated public disclosure | Post-v1.0 Enterprise | **COMPLETED (S30 / M30)** |
| **OX-EXT-015** | Enterprise Managed Users (EMU) & OIDC Identity Provider Attribute Mapping | Enterprise user lifecycle governance, OIDC claim-to-role mappings, directory-managed enterprise accounts, restriction of external repository creation and collaboration | Post-v1.0 Enterprise | **COMPLETED (S31 / M31)** |
| **OX-EXT-016** | Enterprise Fork Network Governance & Code Detachment Policies | Complete fork network visualization, upstream tracking, parent-child detachment, cross-org upstream sync, and fork creation DLP policies | Post-v1.0 Enterprise | **COMPLETED (S32 / M32)** |
| **OX-EXT-017** | Enterprise Global Custom Properties & Metadata Schema Governance | Schema definition for custom properties (string, number, date, single-select, multi-select), mandatory repository property policies, ruleset targeting by custom property | Post-v1.0 Enterprise | In Progress (S33 / M33) |
