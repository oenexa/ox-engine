# OX Engine (`ox-engine`)
> **The Cloud-Native, Banking-Grade Engineering Operating System Powering OENEXAHUB**

## Overview
OX Engine is the core engine, daemon, and unified command-line interface (`ox`) orchestrating the entire OENEXA polyrepo network. It unifies repository management, deterministic CI/CD workflows, infrastructure automation, DevSecOps security scanning, governance validation, autonomous AI agents, cryptographic evidence collection, and production releases.

## Core Capabilities
- **`ox validate`**: Code formatting, syntax analysis, and strict Law 7 line ceiling enforcement (< 385 LoC).
- **`ox security`**: Secret leakage prevention (Gitleaks), SAST (Semgrep), and container vulnerability scans (Trivy).
- **`ox test`**: Deterministic zero-mock verification enforcing Law 6 (100% test pass rate).
- **`ox build`**: Hermetic, reproducible binary compilation.
- **`ox deploy`**: Declarative GitOps rollout via ArgoCD and zero-downtime rolling updates.
- **`ox audit`**: Four-Eyes validation ($\text{Creator} \neq \text{Reviewer} \neq \text{Approver}$) and zero legacy presence scanning.
- **`ox evidence`**: RFC 8785 Canonical JSON generation with immutable SHA-256 cryptographic digests.

## Quickstart
```bash
# Build the ox CLI binary
go build -o bin/ox ./cmd/ox

# Inspect system health
./bin/ox status

# Run ecosystem verification
./bin/ox validate
./bin/ox test
```

## Governance
Governed by the OENEXA Chief Technology Office and Enterprise Architecture Council under **ADR-005**.

## Documentation
- [Documentation Index](docs/README.md)
- [Architecture](docs/ARCHITECTURE.md)
- [Changelog](docs/CHANGELOG.md)
- [Security](docs/SECURITY.md)
- [Roadmap & Milestone State](docs/roadmap/STATE.md)
