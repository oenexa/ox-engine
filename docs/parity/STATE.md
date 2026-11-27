# Engineering State Tracker (`docs/parity/STATE.md`)

**Last Updated:** 2026-11-27T09:27:00+01:00  
**Current Phase:** M0 (Security) + M1 (Identity) + M2 (Repository) + M3 (Git Engine & Custom SSH Server) COMPLETE on Feature Branches  
**Branches:** `feat/m3-git-engine-ssh` across `ox-engine`, `ox-api`, `ox-identity`, `ox-repository`, `ox-monitor`, `ox-ui`

## PARITY.csv Status Counts (62 Tracked Functions)
- **WORKING:** 32 (`OX-001`..`OX-020`, `OX-022`..`OX-024`, `OX-026`..`OX-031`, `OX-034`, `OX-035`, `OX-061`)
- **PARTIAL:** 14
- **MOCK:** 0
- **BROKEN:** 0
- **MISSING:** 16 (down from 17)

*(Verified via `Import-Csv PARITY.csv | Group-Object current_state`: 32 WORKING + 14 PARTIAL + 16 MISSING = 62 rows.)*

## Verified Passing Test Evidence (Zero-Mock Local PostgreSQL 18 + Redis 7 + Real Git + Real SSH)
1. `ox-repository/internal/ssh`: `TestM3NativeGitSSHServerAndGitHubGreeting` -> PASS (0.78s) — Native Go SSH server (`golang.org/x/crypto/ssh`), host key generation, PostgreSQL 18 public key lookup by OpenSSH SHA256 fingerprint and base64 wire bytes, untrusted key rejection, GitHub-parity interactive shell greeting banner (`Hi <email>! You've successfully authenticated to OENEXAHUB, but interactive shell access is disabled.`), wire protocol `git-upload-pack` execution, archived repository write lock.
2. `ox-repository/internal/server`: `TestM3GitProtocolV2Advertisement` -> PASS (0.82s) — HTTP Git Protocol v2 capability advertisement (`version 2`, `ls-refs`, `fetch`).
3. `ox-repository/internal/gitstore`: `TestInstallHooksRealBareRepo` -> PASS (0.05s) — Pre-receive and post-receive server-side hook engine (branch protection against force pushes on `main`/`master`, secret scanning diff for private keys).
4. `ox-repository`: Full test suite -> ALL PASS (`internal/collab`, `internal/gitstore`, `internal/repo`, `internal/server`, `internal/ssh`).
5. `ox-api`: `TestLiveFourServiceHubE2E` -> PASS **x2 consecutively** (Run 1: 14.99s, Run 2: 12.90s) across full 4-binary live stack.
6. Cross-repo Law 7 check (`-LiteralPath`, all `.go`/`.ts`/`.tsx`/`.sol` files): `0 files >= 385 lines` across all repos.

## Next Vertical Slice
**M4 — Code Browsing & Developer Experience:**
- Syntax highlighting & sanitized Markdown rendering (README + docs)
- Raw file download & zip/tar archive export + permalinks + go-to-file
- Blame view with commit author & date tracking
- Code search / symbol navigation across repository tree
