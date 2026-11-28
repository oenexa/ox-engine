# Benchmark & ADR-017: Repository Import and Active Mirror Synchronization (`OX-021`)

## 1. Feature Benchmark: GitHub vs. OXHUB

| Function | GitHub Behavior (Documented) | OXHUB Design | Where Ours Differs & Why | Acceptance Test | Result |
|---|---|---|---|---|---|
| **Repository Import** | GitHub Importer (`POST /repos/{owner}/{repo}/import`) clones from remote URL into a new repo | `POST /api/v1/repos/import` initiates native `git clone --mirror` into bare store, records `import_origin` and creates metadata record | Ours creates pure bare Git mirror in one deterministic transaction, recording origin for provenance | `TestM2RepoImportLifecycle` | Pending |
| **Mirror Ongoing Sync** | GitHub Enterprise Server mirrors remote repos via background sync queue | `POST /api/v1/repos/{name}/mirror/sync` triggers native `git remote update --prune` against upstream, updating all refs | Exposes explicit on-demand sync API + CLI (`ox repo mirror-sync`) in addition to interval sync | `TestM2RepoMirrorSync` | Pending |
| **Mirror Status & Origin** | Displays "imported from <origin>" in UI and exposes import status endpoint | `GET /api/v1/repos/{name}/mirror` returns sync status, last error, last synced timestamp, and remote URL | Chained with RFC 8785 evidence ledger for cryptographic auditability of imported code | `TestM2HTTPMirrorEndpoints` | Pending |
| **SSRF / Injection Protection** | Sanitizes URLs, blocks loopback/internal hosts | Strictly validates URL scheme (`https://`, `http://`, `git://`, `ssh://`) and blocks shell argument injection | Custom URL parser and strict command execution without shell expansion | `TestM2ImportSecurityValidation` | Pending |

---

## 2. ADR-017: Native Bare Git Mirroring with Deterministic Ref Sync

### Context
Developers and enterprise institutions require importing existing repositories from GitHub, GitLab, or external Git servers into OXHUB, with optional ongoing one-way mirror synchronization to keep branches and tags up to date without manual pushes.

### Decision
1. **Bare Mirror Repository Storage:**
   When `is_mirror=true`, the repository is cloned using `git clone --mirror <remote_url> <dir>.git`. This preserves all branches, tags, notes, and remote tracking refs identically.
2. **Deterministic Background & On-Demand Sync:**
   Syncing runs `git remote update --prune` within the bare repository. It records `last_sync_at`, `last_sync_status` (`SUCCESS` or `FAILED`), and `last_sync_error`.
3. **Database Schema:**
   Add `015_m2_repo_import_mirror.sql` creating `repo_mirrors` table and adding `import_origin` to `repositories`.
4. **CLI Integration:**
   `ox repo import <name> <remote_url> [--mirror] [--interval=1h]`
   `ox repo mirror-sync <name>`
