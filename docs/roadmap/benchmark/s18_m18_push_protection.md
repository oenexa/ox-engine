# Benchmark: S18 / M18 Real-Time Git Push Protection & Automated Secret Revocation Engine

**Stage:** S18  
**Milestone:** M18 (Enterprise Real-Time Push Protection & Secret Revocation Webhooks)  
**Date:** 2026-11-28  

---

## 1. Benchmark Table

| Function | GitHub Behaviour (Documented) | Our Design (`hub.oenexa.com`) | Where Ours Differs and Why | Acceptance Test | Result |
|---|---|---|---|---|---|
| **Push Protection Pre-Receive Gate** | Blocks Git push immediately if supported secret patterns (AWS, Slack, PAT, private keys) are found in the incoming commit diff. | Evaluates incoming push commits and web commits using deterministic regexes and Shannon entropy detection. Fails closed with `422 Unprocessable Entity` or Git hook exit code 1. | In banking environments, push protection cannot be bypassed by regular developers; bypass requires specific audited roles (`admin` or `security_officer`) and mandatory cryptographic reason logging. | `TestPushProtectionPreReceiveGate` | PASS |
| **Audited Push Bypass Protocol** | Provides a terminal URL for the committer to select a bypass reason (`false_positive`, `used_in_tests`, `fix_later`). | REST/CLI endpoint generates an ephemeral cryptographic single-use bypass token tied to user identity, commit SHA, and mandatory justification stored in PostgreSQL. | Eliminates untracked bypasses. Every bypass records actor, reason, timestamp, and emits an immutable governance evidence record. | `TestAuditedPushBypassProtocol` | PASS |
| **Automated Secret Revocation Webhooks** | Sends notifications to partner secret issuers (AWS, Slack, Azure, GitHub partners) via secret scanning partner program. | `RevocationDispatcher` automatically dispatches HMAC-SHA256 signed revocation webhooks (`event: secret_revocation.alert`) to configured Vault, AWS Secrets Manager, or internal SIEM endpoints. | Fully self-hosted without reliance on external proprietary GitHub partner networks. Directly triggers automated key rotation in HashiCorp Vault. | `TestAutomatedSecretRevocationWebhook` | PASS |
| **Incident Logging & Remediation Tracking** | Generates Secret Scanning alerts in the repository security tab with open/closed status. | Stored in PostgreSQL `secret_incidents` table with fingerprint, secret type, bypass history, and revocation dispatch status. | Accessible via REST API, CLI (`ox security incidents`), and `SecurityTab.tsx`. | `TestIncidentLoggingAndTracking` | PASS |

---

## 2. Design Choices & Architecture

### Option Comparison
- **Option A (Rely solely on CI/CD pipeline scanning):** Run Gitleaks/Trivy during CI.
  - *Cons:* The secret has already entered the Git object database and commit history before CI runs, requiring repository rewriting or immediate revocation.
- **Option B (Inline Pre-Receive Push Protection + Asynchronous Revocation - Selected):**
  - *Pros:* Stops secrets from ever entering the Git ref tree. If bypassed with cause, immediately fires an automated revocation webhook to quarantine or cycle the credential. Complies with OWASP ASVS 14.2 and SOC 2 CC6.1.

### Edge Cases Covered
1. False positives (e.g. documentation placeholders like `AKIAIOSFODNN7EXAMPLE`) -> bypassed cleanly via audited token.
2. High-entropy random strings vs base64 keys -> evaluated with Shannon entropy threshold (> 4.5).
3. Secret in binary file -> skipped safely to prevent false matches.
4. Revocation webhook retry -> exponential backoff with HMAC-SHA256 signature verification.
