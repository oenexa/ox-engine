# S26 / M26 Technical Benchmark & Verification Dossier: Enterprise Custom Ruleset Policies with Dry-Run Evaluation

## Executive Overview
Milestone M26 delivers complete GitHub Enterprise Ruleset parity for `hub.oenexa.com`, introducing fine-grained repository policy enforcement with dry-run evaluation.

## Key Capabilities Delivered
1. **Target Ref Matching:** Supports exact branch names, glob patterns (`refs/heads/*`, `release/*`), and wildcard matches.
2. **Multi-Constraint Policy Checks:**
   - Conventional Commit / Custom Regex commit message validation.
   - Author Email domain / regex restrictions (e.g. `@oenexa\.com$`).
   - Force Push block prevention.
   - Cryptographic commit signature requirement.
   - Restricted paths gating (glob patterns preventing push to sensitive directories like `production/*`).
3. **Dry-Run Evaluation Mode (`enforcement: "evaluate"`):**
   - Allows pushes to succeed while collecting violation metrics.
   - Records audit evaluation records in PostgreSQL 18 with JSONB violation details.
4. **Active Blocking Mode (`enforcement: "active"`):**
   - Strictly blocks non-compliant git push operations.
5. **Real-Time Simulation API:**
   - `POST /api/v1/repos/{name}/rulesets/evaluate` simulates push events against configured rulesets without modifying repository state.
6. **Command-Line Interface:**
   - `ox repo ruleset list <repo>`
   - `ox repo ruleset create <repo> <name> [flags]`
   - `ox repo ruleset evaluations <repo> <id>`
   - `ox repo ruleset delete <repo> <id>`
7. **Next.js 15 UI:**
   - `RulesetsTab.tsx` providing policy overview, creation form, dry-run test simulation runner, and evaluation audit history drawer.

## Benchmark & Test Evidence
- `ox-repository/internal/rulesets`: `TestRulesetEngineEvaluationLogic` -> PASS (0.00s)
- `ox-repository/internal/rulesets`: `TestRulesetStoreLifecycle` -> PASS (0.04s)
- `ox-repository/internal/server`: `TestM26HTTPRulesetsAndEvaluation` -> PASS (0.04s)
- `ox-engine/cmd/ox`: `TestOXCLIRulesetCommands` -> PASS (0.00s)
- `ox-ui`: `npm run build` -> PASS (2.7s)
- `ox-api/testing`: `TestLiveFourServiceHubE2E` -> PASS (13.70s)
- Cross-repo line count check: 0 files >= 385 lines.
