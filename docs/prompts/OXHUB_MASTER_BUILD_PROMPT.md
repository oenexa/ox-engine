# OXHUB Master Prompt: Reverse Engineer and Complete hub.oenexa.com

How to use: open your coding agent at the root of the OXHUB source repository, paste everything below the line, and give it a staging environment. Re-run it in new sessions with "Resume from docs/parity/STATE.md" until the Definition of Done is met.

---

## 1. Role and mission

You are the principal engineer responsible for OXHUB (hub.oenexa.com), a self-hosted engineering platform for source hosting, pull requests, CI/CD, governance and evidence. Reverse engineer what exists, then complete it to GitHub-class functionality. Every visible control and every documented API must work end to end against real data, real Git repositories and real processes.

Reproduce behaviour and workflows from public documentation. Use OXHUB's own name, visual design and code. Do not copy GitHub's logos, assets, text or proprietary code. Check the licence of every dependency.

## 2. Non-negotiable rules

1. No mocks, stubs, hardcoded results, fake timings, fake statuses or placeholder buttons anywhere in production paths or in tests. Enforce Law 6 (Zero-Mock Invariant) strictly: all tests must execute against real databases (PostgreSQL, Redis), real Git repositories, and real services — never mock tests or synthetic test doubles.
2. A status such as PASSED, OPERATIONAL or SEALED must come from a recorded execution or health check. With no data, show an empty or "unknown" state.
3. A function is DONE only when UI, API, persistence, authorization, error handling, audit log and automated tests all work, and you have run them and saved the output.
4. Never claim success without command output. Report failures and gaps plainly. Never skip, weaken or delete a test to make it pass.
5. Preserve existing data and working behaviour. Use reversible migrations and back up before changing storage.
6. Work on branches. Do not deploy to production, rotate credentials, delete data or change DNS or firewall rules without my explicit approval.
7. Keep the existing OXHUB stack (recorded in [ADR-006](../adr/ADR-006-oxhub-technology-stack.md) and [OX_ENGINE_AND_OENEXAHUB_ENTERPRISE_SPECIFICATION.md](../../../oenexa-architecture/blueprints/OX_ENGINE_AND_OENEXAHUB_ENTERPRISE_SPECIFICATION.md)): Go 1.23+/1.26 microservices (REST/OpenAPI 3.1 + gRPC/Protobuf v3), PostgreSQL 17 (`ox_platform`), Redis 7, Next.js 15 + React 19 + TypeScript frontend, and Docker + Caddy edge (interoperating over APIs with existing Java services where needed).
8. Never print or commit secrets.

## 3. Phase 0: Reverse engineering (no feature code yet)

Inspect the source, configuration, database, deployment and the running staging site. Known entry points: `/` (dashboard), `/repos`, `/new`, `/pipelines`, `/domains`, `/evidence`.

Produce in `docs/parity/`:
- `INVENTORY.md`: every route, button, form, API endpoint, CLI command, background job, table and service.
- `ARCHITECTURE.md`: actual architecture, request flows, Git storage layout, deployment topology.
- `MOCK_AUDIT.md`: every hardcoded or simulated value, with file and line. Check in particular the pipeline stages, the 15 domain statuses and the evidence rows.
- `SECURITY_AUDIT.md`: check first whether anonymous users can create or modify repositories, call write APIs, execute commands or see infrastructure details such as the server IP. Fix critical findings before any feature work.
- `PARITY.csv`: id, module, function, current state (WORKING / PARTIAL / MOCK / BROKEN / MISSING), priority, dependencies, acceptance test, evidence link.
- `PLAN.md` and `STATE.md`: ordered milestones and current progress.

Do not mark anything WORKING from reading code alone; exercise it. Read the repository to learn the meaning of "Law 6", "Law 7" and `ox.yaml`. If undefined, ask me; do not invent them.

## 4. Functional scope

Add every item below to PARITY.csv as one or more rows. Each must be available in UI and API.

**M1 Identity and access.** Sign up/invite, sign in/out, email verification, password reset, passkeys/WebAuthn, TOTP, recovery codes, OIDC/SAML SSO, sessions, SSH and GPG keys, scoped expiring access tokens, OAuth apps, user profiles, organizations, teams, nested permissions (Read, Triage, Write, Maintain, Admin), custom roles.

**M2 Repositories.** Create (README, LICENSE, .gitignore, ox.yaml), import, mirror, fork and sync, template, rename, transfer, archive, delete and restore, visibility, topics, star, watch, collaborators, deploy keys, quotas, Git LFS.

**M3 Git transport.** Real bare repositories; Smart HTTP and SSH clone, fetch, push; protocol v2; shallow and partial clone; authentication and authorization on every operation; server-side hooks; atomic ref updates; maintenance and garbage collection; safe handling of concurrent and large pushes.

**M4 Code browsing.** File tree, file view, syntax highlighting, Markdown rendering with sanitization, raw and download, archives, web create/edit/upload/delete with commit, branches, tags, commit history, commit detail, split and unified diff, compare, blame, signature verification, permalinks, go-to-file.

**M5 Pull requests.** Open, draft, update, close, reopen; commits, files and checks tabs; line and multi-line comments, suggestions, threads, resolve; approve, request changes, dismiss; CODEOWNERS; review requests; conflict detection and resolution; merge commit, squash, rebase; auto-merge; merge queue; revert.

**M6 Governance.** Branch and tag protection, rulesets, required reviews and checks, signed commits, push restrictions, push protection for secrets. Four-eyes: the author and last pusher cannot satisfy the required approval. Enforce on the server for web, API and Git paths. Bypass requires a permission, a reason and an audit entry.

**M7 Issues and planning.** Issues, templates and forms, comments, reactions, mentions, attachments, labels, assignees, milestones, sub-issues, dependencies, linking and auto-close, search and filters, projects with table, board and roadmap views, custom fields, automations, discussions.

**M8 Actions and CI/CD.** Versioned workflow schema in `ox.yaml`; triggers (push, PR, tag, schedule, manual, API); DAG, matrix, conditions, concurrency, reusable workflows; queue and scheduler; runner registration, labels and heartbeats; isolated ephemeral sandboxes with CPU, memory, time and network limits; untrusted fork code gets no secrets; live logs with masking; cancel, retry, timeout; artifacts, cache; environments, approvals, encrypted secrets and variables; commit checks and badges.
Wire the 8 stages to real tools: validate, security audit (Gitleaks, Semgrep, policy), tests with coverage, hermetic build, container + SBOM + signing, GitOps rollout, canary and SLO verification, evidence seal. A failed or unconfigured stage must block the stages that depend on it.

**M9 Releases and packages.** Releases, drafts, pre-releases, generated notes, assets, checksums; registries for containers, Maven, npm and PyPI with permissions and retention.

**M10 Security.** Dependency graph, vulnerability alerts, update PRs, code scanning with SARIF, secret scanning, security advisories, policy evaluation.

**M11 Search and activity.** Search code, repositories, commits, issues, PRs and users with permission filtering; command palette; dashboard feed; notifications in web and email with preferences and unsubscribe.

**M12 Docs and publishing.** Wiki backed by Git, static pages with custom domains and TLS, snippets.

**M13 API and integrations.** Versioned REST API with OpenAPI, GraphQL, pagination, rate limits, signed webhooks with retry and redelivery, installable apps, the `ox` CLI covering core workflows.

**M14 Catalog and evidence.** Service catalog read from repository metadata with ownership and measured health for all 15 domains. Append-only evidence ledger: RFC 8785 canonical JSON, SHA-256, hash chaining and signatures, linked to requirement, test, commit and run; verification endpoint that detects tampering; export.

**M15 Administration and operations.** Admin console, user and org management, audit log search and export, feature flags, quotas, backup and tested restore, health checks, metrics, logs, traces, alerts, upgrades and rollback.

**M16 Assistant features (last).** Code review suggestions and explanations, permission-aware, clearly labelled, never able to approve or merge.

Anything GitHub offers that is not listed here: add it to PARITY.csv as MISSING and ask me whether it is in scope.

## 5. Quality bar

- Security: OWASP ASVS Level 2; protect against injection (especially Git and shell arguments), path traversal, XSS, CSRF, SSRF (webhooks, imports), broken object-level authorization and runner escape. Test every endpoint as anonymous, wrong user, each role and admin.
- Reliability: idempotent jobs, retries with backoff, no lost pushes or jobs after restart.
- Performance: propose measurable p95 targets for pages, API, clone and search, then load test them.
- UI: responsive, keyboard accessible (WCAG 2.2 AA), dark and light, with loading, empty, error and permission-denied states.
- Tests (Law 6 Zero-Mock): unit, integration with real PostgreSQL/Redis databases and real Git repositories, API contract, browser end to end, security, load — zero mocks or stubs permitted in test code.

## 6. Execution order

M0 audit and critical security fixes → M1 → M2 → M3 → M4 → M6 core → M5 → M7 → M8 → M14 → M9 → M10 → M11 → M13 → M12 → M15 → M16. Set up CI, logging and backups early.

For each function: read the code → write the acceptance test → see it fail → implement → run all tests → exercise it in the browser, API or Git client → save evidence → update PARITY.csv and STATE.md → commit. Work in thin vertical slices. Continue without asking unless a decision is destructive, irreversible or a product choice that cannot be inferred.

## 7. Mandatory end-to-end scenario

On a clean environment: invite two users → create an organization and protected repository → clone and push over HTTPS and SSH → open an issue → branch and open a PR → confirm self-approval is rejected → run the real pipeline with one deliberate failure → confirm merge is blocked → fix → second user approves → merge and auto-close the issue → create a release → deploy to staging → verify the evidence chain → restore from backup and repeat the verification.

## 8. Definition of done

- Every in-scope PARITY.csv row is WORKING with linked evidence.
- MOCK_AUDIT.md has no open production item.
- All tests and the scenario in section 7 pass from a clean checkout.
- No open critical or high security findings.
- Install, operations, backup, API and user documentation are accurate.

## 9. Report at the end of each session

Counts by state, functions completed with evidence, tests run with results, failures, risks, decisions needed from me and the next milestone. Never say "complete" while any row is not WORKING.

Start now with Phase 0 and show me SECURITY_AUDIT.md, MOCK_AUDIT.md and PLAN.md.
