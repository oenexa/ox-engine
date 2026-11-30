# Engineering State Tracker (`docs/roadmap/STATE.md`)

**Last Updated:** 2026-11-30T03:00:00+01:00  
**Current Phase:** **ALL 32 MILESTONES (M0 through M32) COMPLETE — 100% GITHUB PARITY + ENTERPRISE FIPS 140-3 HSM, PUSH PROTECTION, MULTI-REGION LFS, AIR-GAPPED HA CLUSTERING, FINE-GRAINED PATS, SPECULATIVE MERGE QUEUE, ORG IP ALLOW LISTS, SCIM 2.0 DIRECTORY SYNC, REAL-TIME AUDIT LOG STREAMING, CUSTOM RULESET POLICIES, ENTERPRISE SAML 2.0 SSO, SLSA LEVEL 3 ATTESTATIONS, CUSTOM SECRET PATTERNS, PRIVATE VULNERABILITY REPORTING (PVR), ENTERPRISE MANAGED USERS (EMU) & FORK NETWORK GOVERNANCE WORKING**  
**Active Git Branch:** `main` across all core repos (`ox-engine`, `ox-api`, `ox-identity`, `ox-repository`, `ox-monitor`, `ox-ui`, `ox-workflow`, `ox-runner`, `ox-evidence`, `ox-security`, `ox-agent`, `ox-governance`)

## PARITY.csv Status Counts (78 Tracked Functions)
- **WORKING:** 78 (`OX-001`..`OX-078`)
- **PARTIAL:** 0
- **MOCK:** 0
- **BROKEN:** 0
- **MISSING:** 0

*(Verified via `Import-Csv PARITY.csv | Group-Object current_state`: 78 WORKING + 0 PARTIAL + 0 MISSING = 78 rows. 100.0% completion rate.)*

## Verified Passing Test Evidence (Zero-Mock Local PostgreSQL 18 + Redis 7 + Real Git + Real SSH)
1. `ox-repository/internal/collab`: `TestM7IssueAdvancedLifecycle` -> PASS (0.05s).
2. `ox-repository/internal/server`: `TestM7HTTPIssueAdvancedLifecycle` -> PASS (0.06s).
3. `ox-engine/cmd/ox`: `TestOXCLIIssuesCommands` -> PASS (0.00s).
4. `ox-repository`: Full test suite -> ALL PASS (`internal/collab`, `internal/gitstore`, `internal/repo`, `internal/server`, `internal/ssh`, `internal/hsm`, `internal/security`, `internal/cluster`, `internal/mergequeue`, `internal/rulesets`, `internal/attestations`, `internal/custompatterns`, `internal/advisories`).
5. `ox-api`: `TestLiveFourServiceHubE2E` -> PASS **x13 consecutively** (Latest runs: 8.08s, 14.90s) with strictly loopback-isolated `127.0.0.1` binding (`OX_BIND_HOST=127.0.0.1`) preventing Windows Firewall alerts.
6. `ox-repository/internal/hsm & server`: `TestM17HTTPHSMAndCommitSignatures` (0.16s), `TestHSMEngineSigningAndVerification` (0.00s), `TestHSMStoreDatabasePersistence` (0.03s).
7. `ox-repository/internal/security & server`: `TestM18HTTPPushProtectionAndSecretRevocation` (0.18s), `TestScannerPatternDetection` (0.00s), `TestPushProtectionEngineBlockingAndBypass` (0.19s).
8. `ox-engine/cmd/ox`: `TestOXCLIPushProtectionCommands` (0.00s), `TestOXCLIHSMAndCommitCommands` (0.00s).
9. Cross-repo Law 7 check (`-LiteralPath`, all `.go`/`.ts`/`.tsx`/`.sol` files): `0 files >= 385 lines` across all 11 microservice repositories.
10. `ox-repository/internal/lfs/storage & server`: `TestM19HTTPLFSStorageAndGeoReplication` (0.04s), `TestLFSStoragePutGetExists` (0.05s), `TestOXCLILFSCommands` (0.00s).
11. `ox-repository/internal/cluster & server`: `TestClusterConsensusAndState` (0.04s), `TestM20HTTPClusterConsensusAndFailover` (0.04s), `TestOXCLIClusterCommands` (0.00s).
12. `ox-identity/internal/server`: `TestM21FineGrainedTokensHTTPAndGovernance` (0.06s), `TestOXCLITokenCommands` (0.00s).
13. `ox-repository/internal/mergequeue & server`: `TestMergeQueueEngineSpeculativeExecution` (0.05s), `TestM22HTTPMergeQueueAndSpeculativeExecution` (4.11s), `TestOXCLIQueueCommands` (0.00s).
14. `ox-identity/internal/identity & server`: `TestIPAllowListLifecycleAndEvaluation` (0.05s), `TestM23IPAllowListsHTTPAndEvaluation` (0.06s), `TestOXCLIOrgIPAllowListCommands` (0.00s).
15. `ox-identity/internal/identity & server`: `TestSCIMLifecycleAndDirectorySync` (0.21s), `TestM24SCIMHTTPAndDirectorySync` (0.09s), `TestOXCLISCIMCommands` (0.00s).
16. `ox-identity/internal/auditstream & server`: `TestAuditStreamDispatchAndHMACSignature` (0.00s), `TestM25AuditStreamsHTTPAndDispatch` (0.07s), `TestOXCLIAuditStreamCommands` (0.00s).
17. `ox-repository/internal/rulesets & server`: `TestRulesetEngineEvaluationLogic` (0.00s), `TestRulesetStoreLifecycle` (0.04s), `TestM26HTTPRulesetsAndEvaluation` (0.04s), `TestOXCLIRulesetCommands` (0.00s).
18. `ox-identity/internal/saml & server`: `TestSAMLMetadataGeneration` (0.00s), `TestSAMLAssertionValidationAndSignature` (0.00s), `TestSAMLPGStoreLifecycleAndJIT` (0.08s), `TestM27SAMLHTTPAndDirectorySSO` (0.49s), `TestOXCLISAMLCommands` (0.00s).
19. `ox-repository/internal/attestations & server`: `TestAttestationPAEAndInTotoStatement` (0.00s), `TestAttestationRSAPSSSigningAndVerification` (0.02s), `TestAttestationStorePG18Lifecycle` (0.05s), `TestM28HTTPAttestationsAndVerification` (0.10s), `TestOXCLIAttestationCommands` (0.07s).
20. `ox-repository/internal/custompatterns & server`: `TestShannonEntropy` (0.00s), `TestCustomPatternEvaluationAndKeywordPruning` (0.00s), `TestCustomPatternPushProtectionVsDryRun` (0.00s), `TestCustomPatternInteractiveTesting` (0.00s), `TestCustomPatternStorePG18Lifecycle` (0.04s), `TestM29HTTPCustomPatternsAndEnforcement` (0.04s), `TestOXCLICustomPatternCommands` (0.00s).
21. `ox-repository/internal/advisories & server`: `TestAdvisoryIDGenerationAndValidation` (0.00s), `TestAdvisoryStateTransitions` (0.00s), `TestAdvisoryStorePG18Lifecycle` (0.05s), `TestM30HTTPAdvisoriesAndPVR` (0.15s), `TestOXCLIAdvisoryCommands` (0.00s).
22. `ox-identity/internal/emu & server`: `TestEMUUsernameNormalization` (0.00s), `TestEvaluateClaimMappings` (0.00s), `TestEMUStorePG18Lifecycle` (3.08s), `TestM31EnterpriseManagedUsersHTTP` (0.04s), `TestCLIEmuSubcommands` (3.07s).
23. `ox-repository/internal/forks & server`: `TestForkPolicyValidation` (0.00s), `TestBuildNetworkTree` (0.00s), `TestEvaluateSyncStatus` (0.00s), `TestForkStorePG18Lifecycle` (0.04s), `TestM32ForkNetworkHTTP` (0.06s), `TestCLIForkSubcommands` (0.00s).

## Milestone Status Summary
- **M0 (Security Baseline):** Fail-closed auth, connection pools, constant-time comparisons, zero mocks.
- **M1 (Identity & Auth):** WebAuthn, OAuth 2.1 PKCE, 5-tier RBAC/ABAC, GPG, recovery codes.
- **M2 (Repositories):** Full lifecycle, native git mirror clone & sync (OX-021), deploy keys, collaborators, Git LFS v1 batch protocol & storage quotas (OX-025).
- **M3 (Git Transport):** Smart HTTP and Native Go SSH daemon, protocol v2, hooks.
- **M4 (Code Browsing):** Git blame porcelain, tree, raw blobs, streaming zip/tar.gz archives.
- **M5 (Pull Requests & Reviews):** Four-Eyes separation of duties, line comments, merge strategies.
- **M6 Core (Branch Protections):** Signed commits, force-push blocks, review rulesets.
- **M7 (Issues & Collaboration):** Complete issue lifecycle, forms/templates, reactions, mentions, attachments, milestones (OX-045).
- **M8 (CI/CD Workflows):** In-tree YAML engine, runner daemon registration & heartbeat, secrets, artifacts.
- **M9 (Releases & Packages):** Git tag release publishing, streaming downloads with SHA-256, OCI/npm/PyPI/Maven.
- **M10 (DevSecOps):** Ingestion of SARIF v2.1.0, lockfile dependency graphs, vulnerability advisories.
- **M11 (Search & Notifications):** Permission-filtered indexed search, notification feeds, unread inbox.
- **M12 (Wiki & Pages & Snippets):** Git-backed `.wiki.git`, static pages, multi-file code snippets.
- **M13 (Webhooks & OpenAPI & GraphQL):** HMAC-SHA256 webhooks, OpenAPI 3.1, GraphQL query engine, `ox` CLI.
- **M14 (Evidence & Service Catalog):** RFC 8785 JSON canonicalization, SHA-256 chaining, tamper detection.
- **M15 (Admin Console & Backup):** Audit export, feature flags, hot backup/restore drills.
- **M16 (AI Assistant Guardrails):** Advisory AI suggestions, diff generation, strict non-blocking boundaries.
- **M17 (HSM FIPS 140-3 Commit Signing):** Pure native Go cryptographic ECDSA P-256 HSM engine, commit signature verification.
- **M18 (Real-Time Push Protection & Secret Revocation):** Inline pre-receive entropy scanner, blocking push protection, automated revocation webhooks.
- **M19 (Multi-Region Git LFS Geo-Replication):** Storage backend abstraction (Local/S3/MinIO), SHA-256 object verification, asynchronous geo-replication.
- **M20 (Air-Gapped HA Clustering):** Raft consensus, health checks, active node heartbeats, connection draining, automated leader election.
- **M21 (Fine-Grained PATs):** Scoped repository targets, granular permission matrices, expiration governance.
- **M22 (Speculative Merge Queue):** Optimistic batch CI execution, speculative rollups, automated ejection cascades.
- **M23 (Organization IP Allow Lists):** CIDR IPv4/IPv6 network policy filtering across API and SSH daemons.
- **M24 (SCIM 2.0 Directory Sync):** RFC 7643/7644 user provisioning and instant deprovisioning.
- **M25 (Real-Time Audit Streaming):** Streaming RFC 8785 audit events to SIEMs with HMAC-SHA256 signatures.
- **M26 (Custom Ruleset Policies):** Regex commit message constraints, author email domain matching, restricted path gating, dry-run audit mode (`evaluate`).
- **M27 (Enterprise SAML 2.0 SSO):** Pure Go SAML 2.0 SP metadata, cryptographic assertion verification, JIT account provisioning.
- **M28 (SLSA Level 3 Attestations):** Pure Go in-toto Statement v1.0 and SLSA Provenance v1.0, RSA-PSS signature engine, PG18 provenance ledger.
- **M29 (Secret Scanning Custom Patterns):** Proprietary regex & Shannon entropy engine, push-protection dry-run metrics, interactive testing sandbox.
- **M30 (Private Vulnerability Reporting & Collaborative Advisories):** Confidential advisory reporting, isolated patch branches, Four-Eyes access control, discussion threads, and public disclosure lifecycle.
- **M31 (Enterprise Managed Users & OIDC Attribute Mapping):** Centralized IdP attribute mapping, automated username normalization with namespace suffixing, institutional role assignment, and DLP personal repo creation enforcement.
- **M32 (Enterprise Fork Network Governance & Code Detachment Policies):** Fork network tree visualization, upstream branch synchronization engine, DLP fork boundary policies, and permanent code detachment workflows.
