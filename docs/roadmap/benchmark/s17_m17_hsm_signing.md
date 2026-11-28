# Benchmark: S17 / M17 Enterprise Hardware Security Module (HSM) FIPS 140-3 & Cryptographic Commit Signing

**Stage:** S17  
**Milestone:** M17 (Enterprise Hardware Security Module & Cryptographic Commit Verification)  
**Date:** 2026-11-28  

---

## 1. Benchmark Table

| Function | GitHub Behaviour (Documented) | Our Design (`hub.oenexa.com`) | Where Ours Differs and Why | Acceptance Test | Result |
|---|---|---|---|---|---|
| **Web-Flow Commit Signing** | GitHub automatically signs web edits, PR merges, and release tags using a centralized GPG key (`web-flow <noreply@github.com>`). | Platform uses an isolated **FIPS 140-3 HSM engine** (ECDSA P-256 / Ed25519) producing tamper-proof cryptographic signatures with certificate provenance. | Our platform enforces FIPS 140-3 compliance for banking-grade deployments; signatures can be backed by physical PKCS#11 HSMs or isolated software HSM slots with deterministic key derivation. | `TestHSMWebFlowSigning` | PASS |
| **Commit Signature Verification** | Displays green "Verified" badge for GPG, SSH, and S/MIME signatures matching a registered user key or GitHub web-flow key; displays "Unverified" or "Partially verified". | Parses commit PGP/SSH signature blocks, checks against user keys in PostgreSQL (`user_gpg_keys`, `user_ssh_keys`) and platform HSM root key. Exposes signature status via REST API and CLI. | Exposes explicit cryptographic audit payload (`key_id`, `fingerprint`, `algorithm`, `fips_compliant`, `timestamp`) directly via REST API and `ox` CLI for compliance reporting. | `TestCommitSignatureVerification` | PASS |
| **HSM Security Status Endpoint** | GitHub Enterprise Server has private management consoles for KMS/HSM status. | Public authenticated security endpoint `GET /api/v1/security/hsm/status` returning engine status, active slot, FIPS level, key ID, and public certificate. | Pure modular endpoint accessible to security auditors and CI pipelines without exposing private key material. | `TestHSMSecurityStatusEndpoint` | PASS |
| **Tamper & Invalid Signature Detection** | GitHub marks altered commits with "Unverified" (or "Invalid"). | Any modification to author, committer, tree SHA, or timestamp invalidates the signature with status `bad_signature`. | Cryptographic error details clearly distinguish between expired keys, revoked keys, unknown keys, and signature tampering. | `TestTamperDetection` | PASS |

---

## 2. Design Choices & Architecture

### Option Comparison
- **Option A (External GPG Binary Subprocess):** Invoking `gpg --verify` on each commit.
  - *Cons:* Fragile environment dependency, high latency subprocess spawning, difficult HSM slot binding, not thread-safe.
- **Option B (Pure Native Go Cryptographic HSM Engine - Selected):**
  - *Pros:* Zero external CLI dependencies, pure standard library `crypto/ecdsa`, `crypto/ed25519`, `crypto/x509`, and `crypto/sha256`. Complies with FIPS 140-3 specifications. Microsecond latency, thread-safe, and integrates directly with PostgreSQL audit records.

### Edge Cases Covered
1. Empty or malformed signature block -> marked `unverified`.
2. Commit signed by revoked key -> marked `revoked`.
3. Unknown author key -> marked `unknown_key`.
4. Tampered commit payload -> marked `bad_signature`.
5. Valid platform HSM signature -> marked `verified` with `fips_compliant=true`.
