# OXHUB Stage Gate Tracker (`docs/roadmap/STAGE.md`)

**Last Updated:** 2026-11-30T03:00:00+01:00  
**Current Active Stage:** **STAGE S33 / MILESTONE M33 (OX-EXT-017, OX-079): ENTERPRISE GLOBAL CUSTOM PROPERTIES & METADATA SCHEMA GOVERNANCE** (78/78 Prior Functions 100% COMPLETE & VERIFIED)  
**Active Git Branch:** `main` (Tagged: `v1.0.0-parity`) across all core microservices repos

---

## Stage Progression Status

| Stage | Milestone | Scope | State | Exit Proof / Verification |
|---|---|---|---|---|
| **S0** | M0 | Security hardening, inventory, mock audit, fail-closed auth, connection pools | **DONE** | Live DB/Redis connection pools, fail-closed 401 on write/push |
| **S1** | M1 | Identity: WebAuthn, OAuth 2.1 PKCE, 5-tier RBAC/ABAC, GPG, recovery codes | **DONE** | Permission matrix passes, ECDSA P-256 passkey verification |
| **S2** | M2 | Repositories: create, import/mirror, fork, settings, topics, deploy keys, collaborators, Git LFS, storage quotas, visibility | **DONE** | `TestM2PGCollaboratorsAndLFSOperations` (0.05s), `TestM2HTTPCollaboratorsLFSAndStorage` (0.07s), `TestM2GitMirrorAndImportLifecycle` (1.05s) |
| **S3** | M3 | Git transport over HTTPS and Native Go SSH, protocol v2, hooks | **DONE** | Real clone, fetch, push, protocol v2, Ed25519 host key auth |
| **S4** | M4 | Code browsing: git blame porcelain, tree, raw blobs, archive zip/tar.gz | **DONE** | Output bit-for-bit matches Git CLI; streaming archives pass |
| **S5** | M6 Core | Branch protection rulesets, force push block, Four-Eyes separation | **DONE** | Cannot bypass through web, API, or Git push |
| **S6** | M5 | Pull requests, reviews, merge methods (merge --no-ff, squash, rebase) | **DONE** | Four-Eyes enforced (Creator != Reviewer != Approver); merge passes |
| **S7** | M7 | Issues, templates/forms, reactions, mentions, attachments, labels, milestones | **DONE** | `TestM7IssueAdvancedLifecycle` (0.05s), `TestM7HTTPIssueAdvancedLifecycle` (0.06s), `TestOXCLIIssuesCommands` (0.00s) |
| **S8** | M8 | CI/CD workflow YAML engine, runner registration/heartbeat, secrets, artifacts | **DONE** | Pure YAML DAG runner; encrypted secrets; runner heartbeat |
| **S9** | M14 | Service catalog read from repo metadata, RFC 8785 evidence ledger | **DONE** | SHA-256 hash chaining, adversarial tamper detection passes |
| **S10** | M9 | Releases, binary asset downloads, package registries (OCI, npm, PyPI, Maven) | **DONE** | Git tag release publishing, streaming downloads with SHA-256 |
| **S11** | M10 | DevSecOps, lockfile dependency graph, SARIF v2.1.0 ingestion, advisories | **DONE** | Planted vulnerabilities and SARIF alerts matched and alerted |
| **S12** | M11 | Permission-filtered search, notifications feed, unread filter | **DONE** | Private repos and issues strictly invisible to unauthorized users |
| **S13** | M13 | OpenAPI 3.1, GraphQL query engine, signed webhooks with retry, `ox` CLI | **DONE** | `TestM13WebhooksLifecycleAndDispatch`, `TestM13HTTPWebhooksOpenAPIAndGraphQL`, `TestOXCLICommandsAgainstAPI` |
| **S14** | M12 | Git-backed Wiki (`.wiki.git`), static pages with custom domains & TLS, snippets | **DONE** | `TestWikiGitLifecycleAndEdits` (2.24s), `TestM12PagesAndSnippetsLifecycle` (0.04s), `TestM12HTTPWikiPagesAndSnippets` (0.92s) |
| **S15** | M15 | Administration console, audit log export, feature flags, backup/restore drills | **DONE** | `TestM15AdminOperationsAuditAndFlags` (0.04s), `TestM15HTTPAdminConsoleAuditFlagsAndBackup` (0.06s) |
| **S16** | M16 | Permission-aware AI code suggestions with audit trail (advisory only) | **DONE** | `TestM16AssistantLifecycleAndBoundaries` (0.04s), `TestM16HTTPAssistantEndpointsAndBoundary` (0.05s) |
| **S17** | M17 | Enterprise Hardware Security Module (HSM) FIPS 140-3 & Cryptographic Commit Verification | **DONE** | `TestM17HTTPHSMAndCommitSignatures` (0.16s), `TestHSMEngineSigningAndVerification` (0.00s), `TestOXCLIHSMAndCommitCommands` (0.00s) |
| **S18** | M18 | Real-Time Git Push Protection & Automated Secret Revocation Webhooks | **DONE** | `TestM18HTTPPushProtectionAndSecretRevocation` (0.18s), `TestPushProtectionEngineBlockingAndBypass` (0.19s), `TestOXCLIPushProtectionCommands` (0.00s) |
| **S19** | M19 | Multi-Region Git LFS Geo-Replication & Multi-Backend Storage Engine | **DONE** | `TestM19HTTPLFSStorageAndGeoReplication` (0.04s), `TestLFSStoragePutGetExists` (0.05s), `TestOXCLILFSCommands` (0.00s), `TestLiveFourServiceHubE2E` (7.84s) |
| **S20** | M20 | Air-Gapped High-Availability Clustering & Active-Active Go SSH Daemon Balancing | **DONE** | `TestClusterConsensusAndState` (0.04s), `TestM20HTTPClusterConsensusAndFailover` (0.04s), `TestOXCLIClusterCommands` (0.00s), `TestLiveFourServiceHubE2E` (9.94s, 6.70s) |
| **S21** | M21 | Fine-Grained Repository-Scoped Personal Access Tokens & Granular Permission Delegation | **DONE** | `TestM21FineGrainedTokensHTTPAndGovernance` (0.06s), `TestOXCLITokenCommands` (0.00s), `TestLiveFourServiceHubE2E` (8.80s, 6.79s) |
| **S22** | M22 | Speculative Merge Queue Execution & CI Batching with Auto-Ejection | **DONE** | `TestMergeQueueEngineSpeculativeExecution` (0.05s), `TestM22HTTPMergeQueueAndSpeculativeExecution` (4.11s), `TestOXCLIQueueCommands` (0.00s), `TestLiveFourServiceHubE2E` (11.25s) |
| **S23** | M23 | Organization IP Allow Lists & CIDR Network Policy Enforcement | **DONE** | `TestIPAllowListLifecycleAndEvaluation` (0.05s), `TestM23IPAllowListsHTTPAndEvaluation` (0.06s), `TestOXCLIOrgIPAllowListCommands` (0.00s), `TestLiveFourServiceHubE2E` (8.95s) |
| **S24** | M24 | SCIM 2.0 & Enterprise Directory Synchronization with Automated Deprovisioning | **DONE** | `TestSCIMLifecycleAndDirectorySync` (0.21s), `TestM24SCIMHTTPAndDirectorySync` (0.09s), `TestOXCLISCIMCommands` (0.00s), `TestLiveFourServiceHubE2E` (11.94s) |
| **S25** | M25 | Real-Time Enterprise Audit Log Streaming to SIEMs with HMAC-SHA256 Signatures | **DONE** | `TestAuditStreamDispatchAndHMACSignature` (0.00s), `TestM25AuditStreamsHTTPAndDispatch` (0.07s), `TestOXCLIAuditStreamCommands` (0.00s), `TestLiveFourServiceHubE2E` (14.89s) |
| **S26** | M26 | Enterprise Custom Ruleset Policies with Dry-Run Evaluation & Path Gating | **DONE** | `TestRulesetEngineEvaluationLogic` (0.00s), `TestRulesetStoreLifecycle` (0.04s), `TestM26HTTPRulesetsAndEvaluation` (0.04s), `TestOXCLIRulesetCommands` (0.00s), `TestLiveFourServiceHubE2E` (13.70s) |
| **S27** | M27 | Enterprise SAML 2.0 Single Sign-On (SSO) with Cryptographic Assertion Verification & JIT Provisioning | **DONE** | `TestSAMLMetadataGeneration` (0.00s), `TestSAMLAssertionValidationAndSignature` (0.00s), `TestSAMLPGStoreLifecycleAndJIT` (0.08s), `TestM27SAMLHTTPAndDirectorySSO` (0.49s), `TestOXCLISAMLCommands` (0.00s), `TestLiveFourServiceHubE2E` (12.22s) |
| **S28** | M28 | SLSA Level 3 In-Toto Cryptographic Software Supply Chain Attestations & Artifact Provenance Ledger | **DONE** | `TestAttestationPAEAndInTotoStatement` (0.00s), `TestAttestationRSAPSSSigningAndVerification` (0.02s), `TestAttestationStorePG18Lifecycle` (0.05s), `TestM28HTTPAttestationsAndVerification` (0.10s), `TestOXCLIAttestationCommands` (0.07s), `TestLiveFourServiceHubE2E` (10.78s) |
| **S29** | M29 | Enterprise Secret Scanning Custom Patterns Engine with Push Protection Dry-Run & Live Validation | **DONE** | `TestShannonEntropy` (0.00s), `TestCustomPatternEvaluationAndKeywordPruning` (0.00s), `TestCustomPatternPushProtectionVsDryRun` (0.00s), `TestCustomPatternInteractiveTesting` (0.00s), `TestCustomPatternStorePG18Lifecycle` (0.04s), `TestM29HTTPCustomPatternsAndEnforcement` (0.04s), `TestOXCLICustomPatternCommands` (0.00s), `TestLiveFourServiceHubE2E` (8.08s) |
| **S30** | M30 | Private Vulnerability Reporting (PVR) & Collaborative Security Advisory Workspaces with Coordinated Disclosure | **DONE** | `TestAdvisoryIDGenerationAndValidation` (0.00s), `TestAdvisoryStateTransitions` (0.00s), `TestAdvisoryStorePG18Lifecycle` (0.05s), `TestM30HTTPAdvisoriesAndPVR` (0.15s), `TestOXCLIAdvisoryCommands` (0.00s), `TestLiveFourServiceHubE2E` (14.90s) |
| **S31** | M31 | Enterprise Managed Users (EMU) & OIDC Identity Provider Attribute Mapping | **DONE** | `TestEMUUsernameNormalization` (0.00s), `TestEvaluateClaimMappings` (0.00s), `TestEMUStorePG18Lifecycle` (3.08s), `TestM31EnterpriseManagedUsersHTTP` (0.04s), `TestCLIEmuSubcommands` (3.07s), `TestLiveFourServiceHubE2E` (7.00s) |
| **S32** | M32 | Enterprise Fork Network Governance & Code Detachment Policies | **DONE** | `TestForkPolicyValidation` (0.00s), `TestBuildNetworkTree` (0.00s), `TestEvaluateSyncStatus` (0.00s), `TestForkStorePG18Lifecycle` (0.04s), `TestM32ForkNetworkHTTP` (0.06s), `TestCLIForkSubcommands` (0.00s), `TestLiveFourServiceHubE2E` (10.96s) |
| **S33** | M33 | Enterprise Global Custom Properties & Metadata Schema Governance | **IN PROGRESS** | Typed metadata properties (string, number, date, single-select, multi-select), required property enforcement, ruleset targeting by property |

---

## Active Gate Verification Rules (Section 4 Strict Gating)
1. Every function in all stages works through UI, API, and CLI (and Git client where relevant).
2. Zero mocks, zero stubs, zero hardcoded fixtures in production execution paths.
3. Unit, integration, and full live 4-service E2E integration test suite pass consecutively with loopback isolation (`127.0.0.1`).
