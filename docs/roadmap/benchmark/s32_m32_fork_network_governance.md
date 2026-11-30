# Benchmark Dossier: Stage S32 / Milestone M32 — Enterprise Fork Network Governance & Code Detachment Policies

**Milestone:** M32  
**Capability ID:** `OX-EXT-016` / `OX-078`  
**Standard Reference:** GitHub Enterprise Fork Policies, Fork Network Hierarchy, Upstream Sync (`merge-upstream`), and Enterprise Code Detachment Workflows.

---

## 1. Industry Standard & GitHub Behavior Analysis
GitHub Enterprise Cloud and Server provide comprehensive governance over how code moves across organizational boundaries through fork networks:

1. **Fork Network Graph & Ancestry Tracking:**
   - Every fork retains a direct `parent` reference and a `source` (root) reference.
   - When a user views a repository, the upstream link (`forked from <parent>`) and the entire fork tree (`/network/members`) are navigable.
2. **Enterprise Code Detachment ("Detach from Fork Network"):**
   - High-compliance enterprises frequently require severing a repository's link to its upstream parent (e.g. following vendor spin-outs, contractual IP isolation, or transitioning an internal clone to an autonomous project).
   - In GitHub Enterprise, detaching a fork severs the `parent` and `source` links, converting the fork into a standalone root repository.
   - Detachment preserves all repository history, commit graphs, refs, tags, and Git LFS objects, but permanently closes/detaches cross-repo pull requests to prevent accidental code leakage back upstream.
3. **Data Loss Prevention (DLP) Fork Restrictions:**
   - Organizations can enforce strict policies on where repositories can be forked:
     - `allow_forking = false`: Completely disables forking for the organization or repository.
     - `fork_target_policy = "org_only"`: Restricts forks to the same organization, blocking users from creating forks in personal accounts or unapproved external orgs.
4. **Automated Upstream Syncing (`merge-upstream`):**
   - Allows fork maintainers to synchronize their branch directly with the upstream parent's default branch via the UI or API (`POST /repos/{owner}/{repo}/merge-upstream`).
   - If the branch is behind and can be fast-forwarded, it updates the branch ref immediately.
   - If divergent, it cleanly performs a merge or signals merge conflict state.

---

## 2. OX Hub Pure Proprietary Architecture

OX Hub implements Enterprise Fork Network Governance natively without relying on any external packages:

### 2.1 Pure Go Fork Network Engine (`ox-repository/internal/forks`)
- **Package:** `ox-repository/internal/forks`
- **Ancestry Graph Engine:** Computes fork tree hierarchies, calculates root nodes, detects cycles, and generates fork network membership views.
- **Detachment State Machine:**
  - Validates repository ownership and admin privileges (Four-Eyes access).
  - Performs atomic detachment: clears `parent_id` / `forked_from_id`, promotes repository to a standalone root.
  - Updates associated pull request records to sever cross-network merge targets.
  - Generates immutable RFC 8785 audit ledger events for every detachment action.
- **DLP Fork Policy Evaluator:**
  - Evaluates repository-level and organization-level `allow_forking` and `fork_target_policy` rules.
  - Enforces rejection when an EMU user or non-enterprise namespace attempts to fork restricted intellectual property.
- **Upstream Sync Engine:**
  - Compares Git commit trees between the upstream branch and the fork branch using the local Git repository store.
  - Supports fast-forward sync (`fast_forward`), merge commit generation (`merge`), or conflict reporting (`conflict`).

### 2.2 PostgreSQL 18 Multi-Tenant Schema
Migration `029_m32_fork_network_governance.sql`:
- Extends `repositories` with:
  - `fork_root_id VARCHAR(64) REFERENCES repositories(id) ON DELETE SET NULL`
  - `allow_forking BOOLEAN NOT NULL DEFAULT TRUE`
  - `fork_target_policy VARCHAR(32) NOT NULL DEFAULT 'all'` (`all`, `org_only`, `enterprise_only`)
  - `is_detached BOOLEAN NOT NULL DEFAULT FALSE`
  - `detached_at TIMESTAMPTZ`
  - `detached_by VARCHAR(64)`
- Creates `fork_sync_events` to log all upstream sync actions with source SHA, target SHA, and merge outcome.

### 2.3 API Gateway & Repository Endpoints
- `GET /api/v1/repos/{name}/forks/network`: Retrieve the full fork network tree.
- `GET /api/v1/repos/{name}/forks/policy`: Get fork policy settings.
- `PUT /api/v1/repos/{name}/forks/policy`: Update fork governance policy (`allow_forking`, `fork_target_policy`).
- `POST /api/v1/repos/{name}/forks/detach`: Sever fork network link and make standalone.
- `POST /api/v1/repos/{name}/forks/sync`: Synchronize branch with upstream parent.

### 2.4 Unified `ox` CLI
- `ox fork network <repo>`: Inspect fork hierarchy.
- `ox fork policy <repo> [--allow-forking] [--policy=all|org_only|enterprise_only]`: View or configure fork DLP policy.
- `ox fork detach <repo>`: Detach fork from upstream network.
- `ox fork sync <repo> [--branch=main]`: Sync fork branch from upstream parent.

### 2.5 Next.js 15 UI Integration
- `ox-ui/components/repo/ForkNetworkTab.tsx` providing visual tree rendering of the fork network, upstream synchronization status ("This branch is 2 commits behind upstream/main"), one-click "Sync Fork" action, and danger-zone "Detach from Fork Network" button.

---

## 3. Parity Validation Plan
- Multi-layer automated testing:
  1. Engine unit tests (`ox-repository/internal/forks/forks_test.go`).
  2. PostgreSQL 18 integration tests with real DB queries.
  3. Repository HTTP handler tests (`ox-repository/internal/server/m32_forks_http_test.go`).
  4. CLI integration tests in `ox-engine`.
  5. UI build verification in `ox-ui`.
  6. Live Gateway E2E in `ox-api` (`TestLiveFourServiceHubE2E`).
