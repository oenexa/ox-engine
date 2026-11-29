# S29 / M29 Benchmark Dossier: Enterprise Secret Scanning Custom Patterns Engine with Push Protection Dry-Run & Live Validation

**Milestone:** M29  
**Stage:** S29  
**Function ID:** `OX-075` / `OX-EXT-013`  
**Parity Target:** GitHub Enterprise Secret Scanning Custom Patterns (`gh secret-scanning`, push protection dry-run metrics, live validation)

---

## 1. Architectural Analysis & GitHub 1:1 Parity Comparison

### 1.1 GitHub Enterprise Functionality
In GitHub Enterprise, organizations and repositories can define **Custom Secret Patterns**:
1. **Proprietary Token Detection:** Define regex patterns for company-specific API tokens, database connection strings, and internal credentials.
2. **Performance Optimizations:** Keyword pre-filters and surrounding context patterns (before/after secret).
3. **Entropy Filtering:** Shannon entropy threshold to eliminate false positives in tests and code identifiers.
4. **Enforcement Modes:**
   - `dry-run`: Scans commits and tracks match metrics without blocking developers.
   - `push-protection`: Actively blocks pushes containing matched secrets during pre-receive.
5. **Live Validation:** Optional HTTP webhook to check if detected credentials are active in production.

### 1.2 OX Hub Pure Native Architecture
In accordance with Law 1 (Full Parity) and banking-grade resilience:
1. **Pure Native Go Regex & Entropy Evaluator:** `ox-repository/internal/custompatterns/evaluator.go` computes Shannon entropy ($H = -\sum p_i \log_2 p_i$), keyword containment, prefix/suffix context, and regex extraction.
2. **PostgreSQL 18 Storage:** `027_m29_custom_secret_patterns.sql` storing patterns, metric counters (`match_count`, `blocked_count`), and incident match ledgers with SHA-256 hashes of matched secrets (zero plaintext storage).
3. **Integrated Push Protection:** Evaluator plugs directly into push protection scanning for pre-receive git hooks.
4. **Live Verification Webhooks:** Built-in validator capable of dispatching verification requests to third-party or internal identity providers.
5. **Full Surface Parity:** API Gateway routes, `ox secret-pattern` CLI commands, and Next.js 15 UI (`CustomPatternsTab.tsx`).
