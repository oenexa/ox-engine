# Engineering State Tracker (`docs/parity/STATE.md`)

**Last Updated:** 2026-11-27T09:36:00+01:00  
**Current Phase:** M0 (Security) + M1 (Identity) + M2 (Repository) + M3 (Git SSH) + M4 (Code Browsing & Developer Experience) COMPLETE on Feature Branches  
**Branches:** `feat/m4-code-browsing` across `ox-engine`, `ox-api`, `ox-identity`, `ox-repository`, `ox-monitor`, `ox-ui`

## PARITY.csv Status Counts (62 Tracked Functions)
- **WORKING:** 35 (`OX-001`..`OX-020`, `OX-022`..`OX-024`, `OX-026`..`OX-036`, `OX-061`)
- **PARTIAL:** 13
- **MOCK:** 0
- **BROKEN:** 0
- **MISSING:** 14 (down from 17)

*(Verified via `Import-Csv PARITY.csv | Group-Object current_state`: 35 WORKING + 13 PARTIAL + 14 MISSING = 62 rows.)*

## Verified Passing Test Evidence (Zero-Mock Local PostgreSQL 18 + Redis 7 + Real Git + Real SSH)
1. `ox-repository/internal/gitstore`: `TestM4GitStoreBrowsingFeatures` -> PASS (1.69s) — Real Git Blame (`--line-porcelain`), Raw Blob streaming with MIME detection, high-performance streaming ZIP archive export (`git archive`), and multi-file code grep search.
2. `ox-repository/internal/server`: `TestM4HTTPBrowsingEndpoints` -> PASS (0.96s) — HTTP Blame endpoint, Raw Blob inline & attachment download, streaming ZIP archive with Content-Disposition headers, and real-time code search API.
3. `ox-ui`: `node --test __tests__\console.test.ts` -> 3/3 PASS (165ms); `next build` -> 11/11 static/dynamic pages compiled without error. Added modular `BlameViewer.tsx` (commit SHA, author, date, code gutter) and `MarkdownViewer.tsx` (sanitized headings, code blocks, lists, quotes) with Download ZIP / TAR.GZ dropdown options.
4. `ox-repository`: Full test suite -> ALL PASS (`internal/collab`, `internal/gitstore`, `internal/repo`, `internal/server`, `internal/ssh`).
5. `ox-api`: `TestLiveFourServiceHubE2E` -> PASS **x2 consecutively** (Run 1: 13.73s, Run 2: 13.74s) across full 4-binary live stack.
6. Cross-repo Law 7 check (`-LiteralPath`, all `.go`/`.ts`/`.tsx`/`.sol` files): `0 files >= 385 lines` across all repos.

## Next Vertical Slice
**M6 Core — Branch Protections & Governance Rulesets:**
- Branch & tag protection rulesets (enforce required reviews, status checks, signed commits, zero force push)
- Protected branch CRUD API (`/api/v1/repos/{name}/branches/{branch}/protection`)
- Four-Eyes rule enforcement at PR merge and Git pre-receive wire level
- Integration with live PostgreSQL 18 and audit logging
