# S28 / M28 Benchmark Dossier: SLSA Level 3 In-Toto Cryptographic Software Supply Chain Attestations & Artifact Provenance Ledger

**Milestone:** M28  
**Stage:** S28  
**Function ID:** `OX-074` / `OX-EXT-012`  
**Parity Target:** GitHub Artifact Attestations (`gh attestation create`, `gh attestation verify`, Sigstore/in-toto provenance ledger)

---

## 1. Architectural Analysis & GitHub 1:1 Parity Comparison

### 1.1 GitHub Enterprise Functionality
GitHub provides **Artifact Attestations** powered by Sigstore and the in-toto v1.0 specification:
1. **Provenance Generation:** Workflows generate verifiable statements binding built binaries/packages to the exact workflow run, commit SHA, and repository identity.
2. **DSSE Envelope:** Dead Simple Signing Envelope (`application/vnd.in-toto+json`) encapsulates the in-toto Statement with digital signatures.
3. **Artifact Verification:** Users and consumers run `gh attestation verify <artifact-path> --repo <owner/repo>` to verify that a downloaded artifact was indeed built by that repository and workflow without tampering.
4. **Attestation Query API:** Query by artifact SHA-256 digest to retrieve all matching attestations.

### 1.2 OX Hub Architecture (Pure Native Go)
In accordance with Law 1 (Full Parity) and human-engineered genius architecture:
1. **Pure Native Go in-toto & SLSA v1.0 Generator:** Generates compliant in-toto statement `https://in-toto.io/Statement/v1` with predicate `https://slsa.dev/provenance/v1`.
2. **Cryptographic Signing:** Built-in RSA-PSS and Ed25519 signing engine that cryptographically signs the canonical Pre-Authentication Encoding `PAE("application/vnd.in-toto+json", payload)`.
3. **PostgreSQL 18 Attestation Ledger:** `repo_artifact_attestations` table with subject digest index and JSONB attestation bundle.
4. **Verification Engine:** Cryptographic signature verification, digest matching, and predicate validation.
5. **Gateway & Microservice Routing:** REST endpoints under `ox-repository` routed transparently via `ox-api`.
6. **Multi-Interface Support:** API, Next.js 15 UI (`AttestationsTab.tsx`), and `ox attestation` CLI.
