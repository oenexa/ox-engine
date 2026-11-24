# Changelog

All notable changes to **OX Engine** will be documented in this file.
The format is based on [Keep a Changelog](https://keepachangelog.com/),
and this project adheres to [Semantic Versioning](https://semver.org/).

## [1.0.0] - 2026-11-24
### Added
- **Core Engine**: Initialized Golang 1.23+ kernel with gRPC Protocol Buffers v3 contract.
- **Workflow DAG**: 10-stage execution pipeline (`validate`, `security`, `test`, `performance`, `compliance`, `build`, `package`, `deploy`, `verify`, `release`).
- **Parallel & Matrix Execution**: Added parallel goroutine execution and matrix variable expansion.
- **Governance Guard**: Strict enforcement of Law 7 ($< 385$ LoC), Law 6 (zero-mock), Four-Eyes principle, and zero legacy tokens.
- **Evidence Collector**: RFC 8785 Canonical JSON order-independent hashing with immutable SHA-256 digests.
- **CLI Binary**: Universal `ox` command line interface with standardized command structure.
- **Compliance Evaluator**: Continuous scoring for ISO 27001, SOC 2, NIST CSF, CIS Controls, OWASP ASVS, and GDPR.
- **Telemetry Benchmark**: Institutional SLO verification (P95 $\le 300$ms, P99 $\le 1000$ms, error rate $\le 0.1\%$).
