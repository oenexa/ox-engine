package catalog

import (
	"fmt"
	"github.com/oenexa/ox-engine/internal/core"
)

// DomainRegistry tracks the 15 canonical OX platform domains
type DomainRegistry struct {
	domains map[string]core.DomainDescriptor
}

func NewDomainRegistry() *DomainRegistry {
	r := &DomainRegistry{
		domains: make(map[string]core.DomainDescriptor),
	}
	r.registerCanonicalDomains()
	return r
}

func (r *DomainRegistry) registerCanonicalDomains() {
	domains := []core.DomainDescriptor{
		{
			DomainID:   "ox-identity",
			Name:       "OX Identity Authority",
			Repository: "ox-identity",
			OwnerTeam:  "Security Team",
			Boundaries: "Authentication, Passkeys, WebAuthn, MFA, SSO, Device Trust, DPoP (RFC 9449)",
			APIType:    "gRPC / OIDC",
			Events:     []string{"com.ox.identity.session.authenticated.v1", "com.ox.identity.passkey.enrolled.v1"},
			Status:     "OPERATIONAL",
		},
		{
			DomainID:   "ox-workflow",
			Name:       "OX Workflow Engine",
			Repository: "ox-workflow",
			OwnerTeam:  "Platform Team",
			Boundaries: "Pipeline DAG parsing, job scheduling, dependency resolution, execution tracking",
			APIType:    "gRPC / REST",
			Events:     []string{"com.ox.workflow.pipeline.started.v1", "com.ox.workflow.pipeline.completed.v1"},
			Status:     "OPERATIONAL",
		},
		{
			DomainID:   "ox-runner",
			Name:       "OX Runner Runtime",
			Repository: "ox-runner",
			OwnerTeam:  "Platform Team",
			Boundaries: "Job execution sandboxes, Docker isolation, Kubernetes ephemeral pods, gVisor",
			APIType:    "gRPC",
			Events:     []string{"com.ox.runner.job.dispatched.v1", "com.ox.runner.job.finished.v1"},
			Status:     "OPERATIONAL",
		},
		{
			DomainID:   "ox-agent",
			Name:       "OX Autonomous AI Swarm",
			Repository: "ox-agent",
			OwnerTeam:  "AI Engineering Team",
			Boundaries: "Autonomous code review, architecture evaluation, auto-refactoring, compliance watchdog",
			APIType:    "gRPC / REST",
			Events:     []string{"com.ox.agent.review.completed.v1", "com.ox.agent.task.executed.v1"},
			Status:     "OPERATIONAL",
		},
		{
			DomainID:   "ox-build",
			Name:       "OX Hermetic Build Service",
			Repository: "ox-build",
			OwnerTeam:  "Platform Team",
			Boundaries: "Deterministic binary compilation, hermetic cache, container building, SBOM export",
			APIType:    "gRPC",
			Events:     []string{"com.ox.build.artifact.produced.v1"},
			Status:     "OPERATIONAL",
		},
		{
			DomainID:   "ox-deploy",
			Name:       "OX GitOps Deployment Engine",
			Repository: "ox-deploy",
			OwnerTeam:  "Infrastructure Team",
			Boundaries: "ArgoCD declarative sync, canary rollouts, health probes, automated rollbacks",
			APIType:    "gRPC / REST",
			Events:     []string{"com.ox.deploy.rollout.synced.v1", "com.ox.deploy.rollback.triggered.v1"},
			Status:     "OPERATIONAL",
		},
		{
			DomainID:   "ox-security",
			Name:       "OX Security Control Plane",
			Repository: "ox-security",
			OwnerTeam:  "Security Team",
			Boundaries: "SAST (Semgrep), Secret scan (Gitleaks), Vulnerabilities (Trivy), OPA Gatekeeper",
			APIType:    "gRPC / REST",
			Events:     []string{"com.ox.security.scan.passed.v1", "com.ox.security.violation.detected.v1"},
			Status:     "OPERATIONAL",
		},
		{
			DomainID:   "ox-evidence",
			Name:       "OX Evidence Ledger Platform",
			Repository: "ox-evidence",
			OwnerTeam:  "Governance Team",
			Boundaries: "RFC 8785 Canonical JSON generation, SHA-256 evidence hashing, Traceability Matrix",
			APIType:    "gRPC / REST",
			Events:     []string{"com.ox.evidence.record.sealed.v1"},
			Status:     "OPERATIONAL",
		},
		{
			DomainID:   "ox-governance",
			Name:       "OX Governance & Constitutional Guard",
			Repository: "ox-governance",
			OwnerTeam:  "Governance Team",
			Boundaries: "Law 7 (<385 LoC), Law 6 (zero-mock), Four-Eyes verification, zero legacy presence",
			APIType:    "gRPC / CLI",
			Events:     []string{"com.ox.governance.attestation.approved.v1"},
			Status:     "OPERATIONAL",
		},
		{
			DomainID:   "ox-compliance",
			Name:       "OX FinTech & Standards Compliance",
			Repository: "ox-compliance",
			OwnerTeam:  "Security Team",
			Boundaries: "ISO 20022 (pain.001/camt.053), FATF Travel Rule IVMS 101, MiCA, SOC 2, ISO 27001",
			APIType:    "gRPC / REST",
			Events:     []string{"com.ox.compliance.audit.certified.v1"},
			Status:     "OPERATIONAL",
		},
		{
			DomainID:   "ox-monitor",
			Name:       "OX Telemetry & Observability",
			Repository: "ox-monitoring",
			OwnerTeam:  "Infrastructure Team",
			Boundaries: "Prometheus scraping, OpenTelemetry distributed tracing, Grafana Loki, SLO tracker",
			APIType:    "gRPC / Metrics",
			Events:     []string{"com.ox.monitor.slo.breached.v1"},
			Status:     "OPERATIONAL",
		},
		{
			DomainID:   "ox-catalog",
			Name:       "OX Service & Component Catalog",
			Repository: "ox-catalog",
			OwnerTeam:  "DevEx Team",
			Boundaries: "Service dependency graph, Backstage-compatible entity descriptor, API registry",
			APIType:    "REST / GraphQL",
			Events:     []string{"com.ox.catalog.entity.registered.v1"},
			Status:     "OPERATIONAL",
		},
		{
			DomainID:   "ox-api",
			Name:       "OX Gateway API Authority",
			Repository: "ox-api",
			OwnerTeam:  "DevEx Team",
			Boundaries: "Kong / Envoy Gateway configuration, OpenAPI 3.1 specifications, Protobuf v3 schemas",
			APIType:    "OpenAPI / gRPC",
			Events:     []string{"com.ox.api.route.updated.v1"},
			Status:     "OPERATIONAL",
		},
		{
			DomainID:   "ox-ui",
			Name:       "OENEXAHUB Web Console",
			Repository: "ox-ui",
			OwnerTeam:  "DevEx Team",
			Boundaries: "Developer portal, Next.js / React 19 UI, streaming logs, execution visualization",
			APIType:    "Web UI / SSR",
			Events:     []string{"com.ox.ui.view.rendered.v1"},
			Status:     "OPERATIONAL",
		},
		{
			DomainID:   "ox-cli",
			Name:       "OX Universal Command Line Interface",
			Repository: "ox-cli",
			OwnerTeam:  "DevEx Team",
			Boundaries: "Universal CLI tool `ox` executing identically in local dev, CI, and production",
			APIType:    "CLI Binary",
			Events:     []string{"com.ox.cli.command.invoked.v1"},
			Status:     "OPERATIONAL",
		},
	}

	for _, d := range domains {
		r.domains[d.DomainID] = d
	}
}

// GetDomain retrieves domain descriptor by ID
func (r *DomainRegistry) GetDomain(domainID string) (*core.DomainDescriptor, error) {
	d, exists := r.domains[domainID]
	if !exists {
		return nil, fmt.Errorf("domain not found in canonical registry: %s", domainID)
	}
	return &d, nil
}

// ListDomains returns all 15 registered domains
func (r *DomainRegistry) ListDomains() []core.DomainDescriptor {
	result := make([]core.DomainDescriptor, 0, len(r.domains))
	for _, d := range r.domains {
		result = append(result, d)
	}
	return result
}
