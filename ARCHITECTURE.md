# OX Engine Architecture & Domain Boundaries

OX Engine is structured as a clean-architecture Golang application:

- **`cmd/ox`**: Unified CLI application executing `ox [validate|security|test|build|deploy|audit|evidence]`.
- **`cmd/ox-server`**: Daemon process exposing gRPC and REST endpoints to OENEXAHUB.
- **`internal/core`**: Core domain entities, contracts, and engine state machines.
- **`internal/workflow`**: DAG pipeline parser, job dependency graph solver, and step runner.
- **`internal/governance`**: Law 7 validator, Four-Eyes enforcer, and zero-legacy scanner.
- **`internal/evidence`**: RFC 8785 Canonical JSON generator and SHA-256 evidence hasher.
- **`internal/security`**: Secret scanning, SAST rules, and token binding verifier.
- **`proto/`**: Protocol Buffers v3 contracts for gRPC inter-service communication.
- **`workflows/`**: Canonical `ox.yaml` specifications.
