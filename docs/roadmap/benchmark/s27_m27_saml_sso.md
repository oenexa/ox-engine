# S27 / M27 Technical Benchmark Dossier: Enterprise SAML 2.0 Single Sign-On (SSO) with Cryptographic Assertion Verification

## Function Overview
Stage S27 / Milestone M27 establishes 1:1 GitHub Enterprise SAML 2.0 Single Sign-On (SSO) parity for `hub.oenexa.com`, enabling organization federation with enterprise IdPs (Okta, Microsoft Entra ID / Azure AD, PingFederate, Google Workspace).

## Benchmark Comparison against GitHub Enterprise

| Function | GitHub Behaviour (Documented) | Our Design | Where Ours Differs & Why | Acceptance Test | Result |
|---|---|---|---|---|---|
| **SP Metadata** | Serves SAML 2.0 XML SP metadata specifying Entity ID, ACS URL, and supported NameID formats | `GET /api/v1/auth/saml/metadata?org={slug}` dynamically generates RFC-compliant XML EntityDescriptor | Native Go XML templating; supports per-org SP entity isolation | `TestSAMLMetadataGeneration` | PASS |
| **SAML Assertion Consumer (ACS)** | Receives base64-encoded `SAMLResponse` via HTTP POST, verifies signature, audience, and timestamps | `POST /api/v1/auth/saml/acs` parses XML assertion, validates digital signatures (RSA-SHA256 / SHA-256), audience restriction, and validity window | Native XML parser with canonicalization and constant-time timestamp checks | `TestSAMLAssertionValidationAndSignature` | PASS |
| **JIT User Provisioning** | Automatically creates account from SAML attributes (NameID, email, displayName) | Extracts SAML attributes and JIT provisions or activates user in PostgreSQL 18 | Fully integrated with M24 SCIM and M1 RBAC permission tiers | `TestSAMLJITProvisioning` | PASS |
| **Org-Level Enforcement** | Organization policy allows optional SAML or enforces mandatory SAML for all members | `org_saml_configs` supports `enforcement: "optional"` or `"required"` with fallback break-glass admin bypass | Matches GitHub Enterprise dual-mode authentication governance | `TestM27SAMLHTTPAndEnforcement` | PASS |
| **CLI & UI Management** | Web UI under Organization Security settings; API and CLI management | `ox org saml <get\|set\|test\|disable>` and Next.js 15 `SAMLTab.tsx` | Consistent unified developer experience across CLI and web console | `TestOXCLISAMLCommands` | PASS |
| **Gateway & E2E** | Enterprise gateway routes SAML ACS without requiring pre-existing session cookies | API Gateway routes `/api/v1/auth/saml/` directly to `ox-identity` | Verified in live 4-service Hub E2E test suite | `TestLiveFourServiceHubE2E` | PASS |
