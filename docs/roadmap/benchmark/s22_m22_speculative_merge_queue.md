# Stage S22 / Milestone M22 Benchmark: Speculative Merge Queue Execution & CI Batching (`OX-EXT-006`, `OX-068`)

**Date:** 2026-11-28  
**Target Milestone:** M22 (Speculative Merge Queue Execution)  
**Parity ID:** `OX-068`  
**Classification:** Post-v1.0 Enterprise Banking-Grade Feature  

---

## 1. Executive Summary & Problem Formulation
In high-throughput enterprise monorepos and microservice fleets, traditional sequential pull request merging causes severe developer velocity bottlenecks. When multiple developers merge into `main`, each pull request invalidates the base branch of all subsequent PRs, leading to sequential retesting or broken production builds.

Milestone M22 delivers a banking-grade **Speculative Merge Queue Engine** (`ox-repository/internal/mergequeue`) with:
1. **Optimistic Rollup Speculation**: Concurrently constructs speculative merge commits $M_k = \text{Merge}(M_{k-1}, \text{PR}_k)$ for active pull requests up to the repository's configured concurrency limit.
2. **Concurrent Speculative CI Pipelines**: Triggers speculative test runs in parallel across speculative branches (`refs/heads/ox-merge-spec/{id}`).
3. **Automated Ejection & Speculative Rebase Cascade**: If an upstream speculative CI run fails, the offending PR is immediately ejected, its downstream descendants have their speculative states invalidated, and the engine automatically rebases remaining pull requests onto valid predecessors without developer intervention.
4. **Fast-Forward Finalization**: When position #1 passes speculative checks, the engine atomically updates the target branch ref and marks the PR merged in the collaboration store.
5. **Statutory Four-Eyes Governance**: Enforces mandatory reviewer and approver sign-offs prior to entering the merge queue.

---

## 2. Quantitative Verification Results

| Test Suite | Scope | Target | Result | Latency |
|---|---|---|---|---|
| `ox-repository/internal/mergequeue` | Speculative rollups, FIFO position tracking, parent link chains | `TestMergeQueueEngineSpeculativeExecution` | **PASS** | 0.05s |
| `ox-repository/internal/mergequeue` | CI failure handling, automatic ejection cascade, manual dequeue | `TestMergeQueueEngineEjectionAndCascade` | **PASS** | 0.04s |
| `ox-repository/internal/server` | HTTP API, Four-Eyes enforcement, CI callback, settings update | `TestM22HTTPMergeQueueAndSpeculativeExecution` | **PASS** | 4.11s |
| `ox-engine/cmd/ox` | CLI commands `ox pr queue`, `ox pr enqueue`, `ox pr dequeue` | `TestOXCLIQueueCommands` | **PASS** | 0.00s |
| `ox-api/testing` | Gateway proxy routing, settings update, full live 4-service E2E | `TestLiveFourServiceHubE2E` | **PASS** | 11.25s |
| `ox-ui` | Next.js 15 production build with `MergeQueueSection.tsx` | `npm run build` | **PASS** | 2.4s |
| Cross-Repo Audit | Law 7 Source File Line Ceiling (< 385 lines) | All `.go`, `.ts`, `.tsx`, `.sol` | **100% PASS** | 0 violations |

---

## 3. Architecture & API Specifications

### Database Schema (PostgreSQL 18 Migration `023_m22_merge_queue.sql`)
- `merge_queue_entries`: Tracks PR number, head/base SHA, speculative commit SHA, position, status (`queued`, `testing`, `merging`, `merged`, `ejected`), and ejection reasons.
- `merge_queue_settings`: Configures repository-level merge queue enablement, concurrency limits (default 4), batch size, and merge method (`merge`, `squash`, `rebase`).

### REST API Endpoints
- `GET /api/v1/repos/{name}/merge-queue`: Returns current queue status, settings, and active items.
- `GET /api/v1/repos/{name}/merge-queue/entries`: Lists active or historic queue items.
- `POST /api/v1/repos/{name}/pulls/{num}/enqueue`: Four-Eyes validated enqueue operation.
- `DELETE /api/v1/repos/{name}/pulls/{num}/dequeue`: Manually dequeues a pending or testing PR.
- `POST /api/v1/repos/{name}/merge-queue/ci`: Receives automated CI completion signals.
- `PUT /api/v1/repos/{name}/merge-queue/settings`: Updates repository merge queue automation parameters.
