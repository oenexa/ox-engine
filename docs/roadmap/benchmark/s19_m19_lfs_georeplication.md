# Benchmark: S19 / M19 Multi-Region Git LFS Geo-Replication & Multi-Backend Storage Engine

**Stage:** S19  
**Milestone:** M19 (Enterprise Multi-Region Git LFS Storage & Geo-Replication)  
**Date:** 2026-11-28  

---

## 1. Benchmark Table

| Function | GitHub Behaviour (Documented) | Our Design (`hub.oenexa.com`) | Where Ours Differs and Why | Acceptance Test | Result |
|---|---|---|---|---|---|
| **Multi-Backend LFS Storage** | GitHub uses cloud-native object storage (AWS S3) exclusively with presigned URLs. | Pluggable `ObjectStore` interface supporting `LocalDiskDriver` (NVMe/Ceph) and `S3CompatibleDriver` (MinIO, AWS S3, GCS) with pure Go SigV4 auth. | For sovereign banking and air-gapped on-premises installations, reliance on AWS S3 proprietary APIs is unacceptable; our engine operates across local disk, private MinIO, and public S3 with zero external SDKs. | `TestLFSStorageDrivers` | PASS |
| **Cross-Region Geo-Replication** | GitHub replicates storage across AWS regions internally behind CloudFront CDN. | `ReplicationManager` maintains an explicit PostgreSQL replication ledger (`lfs_replicas`) tracking sync state (`pending`, `synced`, `failed`) and triggers asynchronous replication. | Gives platform administrators transparent, auditable visibility into geographic data residency and replica synchronization states across datacenter clusters. | `TestLFSGeoReplication` | PASS |
| **Backend Health & Latency Probing** | GitHub Enterprise Server has private system diagnostics. | Exposes authenticated endpoint `GET /api/v1/repos/{name}/lfs/backends` providing real-time backend health, driver type, and measured latency. | Enables proactive failover and latency-based routing without black-box cloud dependencies. | `TestLFSBackendHealthProbing` | PASS |
| **Deduplication Across Repositories** | GitHub content-addresses LFS objects by SHA-256 globally within an organization or account. | Content-addressed storage by SHA-256 OID ensures zero duplicate storage bytes even if multiple repositories or branches reference identical large assets. | Quota calculation measures deduplicated disk bytes while accurately tracking logical reference counts in PostgreSQL. | `TestLFSDeduplication` | PASS |

---

## 2. Design Choices & Architecture

### Option Comparison
- **Option A (AWS SDK Go v2 Dependency):**
  - *Cons:* Heavy external dependency tree (50+ transitive packages), incompatible with pure air-gapped lightweight microservice footprint.
- **Option B (Pure Native Go SigV4 + Standard HTTP Client - Selected):**
  - *Pros:* Zero external dependencies, pure standard library `crypto/hmac`, `crypto/sha256`, and `net/http`. Works identically against local MinIO, AWS S3, Ceph S3, and Google Cloud Storage S3-compat API.

### Edge Cases Covered
1. Primary backend degraded -> reads fall back seamlessly to synchronized secondary replica.
2. Incomplete or interrupted upload -> SHA-256 verification rejects corrupted payloads before updating replica ledger.
3. Geo-replication retry -> idempotent replication worker retries failed transfers with exponential backoff.
