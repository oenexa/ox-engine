# Benchmark & ADR-018: Collaborators, Git LFS, and Storage Quotas (`OX-025`)

## 1. Feature Benchmark: GitHub vs. OXHUB

| Function | GitHub Behavior (Documented) | OXHUB Design | Where Ours Differs & Why | Acceptance Test | Result |
|---|---|---|---|---|---|
| **Collaborator Management** | `GET/PUT/DELETE /repos/{owner}/{repo}/collaborators/{username}` with permission levels | `GET/PUT/DELETE /api/v1/repos/{name}/collaborators/{user}` supporting `read`, `write`, `admin` roles | Native 3-tier RBAC directly integrated with repository authorization checks | `TestM2CollaboratorLifecycle` | Pending |
| **Git LFS v1 Batch Protocol** | `POST /info/lfs/objects/batch` with `operation` (`upload` / `download`) | `POST /api/v1/repos/{name}/info/lfs/objects/batch` with SHA-256 content addressing | In-tree SHA-256 hash verified object store with zero external cloud SaaS lock-in | `TestM2GitLFSBatchLifecycle` | Pending |
| **LFS Content Upload & Download** | Basic transfer adapter (`PUT /lfs/objects/{oid}`, `GET /lfs/objects/{oid}`) | Streaming raw object transfer with strict SHA-256 digest validation upon receipt | Rejects corrupt or mismatched OID payloads with 400 Bad Request | `TestM2LFSStreamUploadDownload` | Pending |
| **Storage Quota Enforcement** | Blocks pushes and LFS uploads when account quota is exceeded | Enforces `platform_quotas` limits against combined Git disk size + LFS objects | Rejects uploads with 413 Payload Too Large / Storage Quota Exceeded | `TestM2StorageQuotaEnforcement` | Pending |

---

## 2. ADR-018: In-Tree Git LFS Content Addressable Storage and Multi-Tier Quota Gate

### Context
Enterprises and banking systems handle binary model weights, datasets, and release artifacts that exceed standard Git repository thresholds. These assets require Git LFS v1 compatibility, collaborator delegation, and deterministic quota enforcement.

### Decision
1. **Database Schema:**
   - Create `repo_collaborators` (`repo_name`, `user_id`, `permission`, `created_at`).
   - Create `repo_lfs_objects` (`id`, `repo_name`, `oid`, `size_bytes`, `storage_path`, `created_at`).
2. **Git LFS Protocol v1:**
   Implement Git LFS Batch API (`POST /api/v1/repos/{name}/info/lfs/objects/batch`) and object streaming endpoints (`PUT/GET /api/v1/repos/{name}/info/lfs/objects/{oid}`).
3. **Storage Quota:**
   Provide `GET /api/v1/repos/{name}/storage` and enforce `platform_quotas` limits during LFS uploads.
4. **CLI Integration:**
   `ox repo collaborator list/add/remove`
   `ox repo lfs list`
   `ox repo storage <name>`
