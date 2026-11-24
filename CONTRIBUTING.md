# Contributing to OX Engine

## Invariant Rules
1. **Law 7 Ceiling**: Strictly $< 385$ lines of code per implementation file across `.go`, `.ts`, `.tsx`, and `.sol`.
2. **Law 6 Zero-Mock**: 100% test pass rate in zero-mock deterministic test suites.
3. **Four-Eyes Governance**: Creator $\neq$ Reviewer $\neq$ Approver across all commits, PRs, and evidence records.
4. **Zero Legacy Presence**: Absolute zero tolerance for legacy terms (`oengo`) across files, directories, git history, and databases.

## Branching & Commit Conventions
- Use conventional commits: `feat:`, `fix:`, `perf:`, `refactor:`, `docs:`, `chore:`.
- Dual-push all commits to `origin/main` (GitHub) and `server/main` (VPS `62.210.92.60`).
