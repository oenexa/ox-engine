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
