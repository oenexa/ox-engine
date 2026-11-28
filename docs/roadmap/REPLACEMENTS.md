# GitHub Component Replacements Audit (`docs/roadmap/REPLACEMENTS.md`)

In accordance with Section 2 of `OXHUB_STAGE_GATED_DEV_PROMPT.md`, OXHUB operates independently with zero dependencies on GitHub-owned packages, proprietary runtimes, or external SaaS services. All domain logic is implemented in-house under `com.oenexa.hub.*` / `github.com/oenexa/*`.

---

## Component Replacement Inventory

| GitHub Component | Reason for Avoidance | OXHUB In-House Replacement | Architecture & Package |
|---|---|---|---|
| **Octokit / `@octokit/*`** | Proprietary GitHub API client SDK | Native `APIClient` & `ox` Go CLI | `ox-engine/cmd/ox/client.go` |
| **GitHub Actions Runner (`actions/runner`)** | Microsoft/GitHub proprietary runner daemon | In-tree pure YAML DAG engine & runner daemon | `ox-runner` & `ox-repository/internal/collab/pg_ci.go` |
| **Primer Design System (`@primer/*`)** | Proprietary GitHub visual design and icons | Custom banking-grade dark aesthetic built on Tailwind CSS & Next.js 15 | `ox-ui/components/*` |
| **GitHub Linguist** | Ruby-based proprietary repo language analyzer | High-performance Go language detector with MIME sniffing | `ox-repository/internal/gitstore/browse.go` |
| **cmark-gfm** | C library with GitHub-specific fork | Safe pure Go markdown parser & mention extractor | `ox-repository/internal/collab/pg_issue_advanced.go` |
| **CodeQL / Dependabot** | SaaS cloud vulnerability scanners | Native SARIF v2.1.0 ingestion engine & lockfile dependency scanner | `ox-repository/internal/collab/pg_security.go` |
| **GitHub Copilot / Review AI** | Cloud SaaS with autonomous permissions | Advisory-only local AI suggestions with immutable statutory Anti-Approval Boundary | `ox-repository/internal/collab/pg_assistant.go` |
| **Git LFS SaaS Storage** | Cloud-hosted proprietary pointer sinks | RFC-compliant Git LFS v1 batch protocol with local SHA-256 content-addressing & quotas | `ox-repository/internal/repo/pg_collaborators_lfs.go` |
