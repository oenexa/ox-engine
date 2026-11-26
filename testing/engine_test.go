package testing

import (
	"errors"
	"testing"
	"time"

	"github.com/oenexa/ox-engine/internal/catalog"
	"github.com/oenexa/ox-engine/internal/compliance"
	"github.com/oenexa/ox-engine/internal/core"
	"github.com/oenexa/ox-engine/internal/evidence"
	"github.com/oenexa/ox-engine/internal/governance"
	"github.com/oenexa/ox-engine/internal/telemetry"
	"github.com/oenexa/ox-engine/internal/workflow"
)

func TestFourEyesGovernance(t *testing.T) {
	guard := governance.NewGuard()
	res := guard.ValidateFourEyes("developer-alice", "reviewer-bob", "architect-carol")
	if !res.IsValid {
		t.Fatalf("expected four-eyes check to pass, got: %s", res.Violation)
	}

	invalid := guard.ValidateFourEyes("alice", "alice", "carol")
	if invalid.IsValid {
		t.Fatalf("expected four-eyes failure when creator equals reviewer")
	}
}

func TestLaw7LineCeiling(t *testing.T) {
	guard := governance.NewGuard()
	files := map[string]int{
		"cmd/ox/main.go":                   210,
		"internal/core/types.go":            156,
		"internal/governance/guard.go":      85,
		"internal/workflow/engine.go":       185,
		"internal/catalog/domains.go":       172,
		"internal/compliance/matrix.go":     87,
		"internal/telemetry/benchmark.go":   75,
		"internal/evidence/collector.go":    103,
		"testing/engine_test.go":            240,
	}

	results := guard.ValidateLaw7(files)
	for _, r := range results {
		if !r.IsCompliant {
			t.Errorf("file %s exceeded Law 7 line limit: %d lines", r.FilePath, r.LineCount)
		}
	}
}

func TestZeroLegacyPresence(t *testing.T) {
	guard := governance.NewGuard()
	ok, violations := guard.ScanZeroLegacyPresence([]string{"Clean codebase", "Oenexa ecosystem"})
	if !ok || len(violations) > 0 {
		t.Fatalf("expected clean snippets to pass, got: %v", violations)
	}

	ok2, _ := guard.ScanZeroLegacyPresence([]string{"legacy oengo package found"})
	if ok2 {
		t.Fatalf("expected legacy token to be detected")
	}
}

func TestCanonicalEvidenceDigest(t *testing.T) {
	collector := evidence.NewCollector()
	dataA := map[string]interface{}{"b": 2, "a": 1}
	dataB := map[string]interface{}{"a": 1, "b": 2}

	jsonA, _ := collector.CanonicalJSON(dataA)
	jsonB, _ := collector.CanonicalJSON(dataB)
	if string(jsonA) != string(jsonB) {
		t.Fatalf("RFC 8785 canonical JSON order independence failed: %s vs %s", jsonA, jsonB)
	}

	record, err := collector.CreateRecord("EV-OX-001", "TC-OX-001", "REQ-PLAT-01", "ox-engine",
		core.EnvProduction, "v1.0.0", "d7ab410", "alice", "bob", "carol", "PASS", dataA)
	if err != nil {
		t.Fatalf("evidence creation failed: %v", err)
	}
	if len(record.Sha256Digest) != 64 {
		t.Fatalf("expected 64-char hex digest, got %d", len(record.Sha256Digest))
	}
}

func TestTenStageWorkflowWithParallelAndMatrix(t *testing.T) {
	eng := workflow.NewEngine()

	// 10-stage execution with parallel jobs and matrix expansion
	jobs := []core.Job{
		{
			ID:       "job_validate",
			Stage:    core.StageValidate,
			Commands: []string{"ox validate"},
		},
		{
			ID:       "job_matrix_test",
			Stage:    core.StageTest,
			Parallel: true,
			Matrix: map[string][]string{
				"os":   {"linux", "windows"},
				"arch": {"amd64", "arm64"},
			},
			Commands: []string{"go test ./..."},
		},
		{
			ID:      "job_deploy_with_retry",
			Stage:   core.StageDeploy,
			Retries: 2,
			RollbackStep: &core.RollbackAction{
				ActionName: "revert_last_image",
				TriggerOn:  "failure",
			},
			Commands: []string{"ox deploy"},
		},
	}

	res := eng.RunWorkflow("ox-engine", jobs, nil)
	if res.OverallStatus != "PASSED" {
		t.Fatalf("expected workflow to pass, got: %s", res.OverallStatus)
	}

	// Matrix expansion produced 4 jobs (2 os * 2 arch) + validate + deploy + 7 auto stages = 13 jobs
	if len(res.JobResults) < 10 {
		t.Fatalf("expected at least 10 job results, got %d", len(res.JobResults))
	}

	// Test Rollback triggering on failure
	failJobs := []core.Job{
		{
			ID:    "failing_deploy",
			Stage: core.StageDeploy,
			RollbackStep: &core.RollbackAction{
				ActionName: "rollback_to_stable_commit",
				TriggerOn:  "failure",
			},
			Commands: []string{"failing deploy command"},
		},
	}

	resFail := eng.RunWorkflow("ox-engine", failJobs, func(job core.Job, vars map[string]string) (bool, string, error) {
		if job.ID == "failing_deploy" {
			return false, "", errors.New("deployment verification failed")
		}
		return true, "ok", nil
	})

	if resFail.OverallStatus != "FAILED" {
		t.Fatalf("expected pipeline to fail, got %s", resFail.OverallStatus)
	}
	if !resFail.RollbackRun {
		t.Fatalf("expected rollback to be executed on deployment failure")
	}
}

func TestCanonicalFifteenDomainsRegistry(t *testing.T) {
	reg := catalog.NewDomainRegistry()
	domains := reg.ListDomains()
	if len(domains) != 15 {
		t.Fatalf("expected exactly 15 canonical domains, got %d", len(domains))
	}

	identity, err := reg.GetDomain("ox-identity")
	if err != nil || identity.OwnerTeam != "Security Team" {
		t.Fatalf("failed to retrieve ox-identity: %v", err)
	}

	workflow, err := reg.GetDomain("ox-workflow")
	if err != nil || workflow.OwnerTeam != "Platform Team" {
		t.Fatalf("failed to retrieve ox-workflow: %v", err)
	}
}

func TestComplianceFrameworkEvaluator(t *testing.T) {
	eval := compliance.NewEvaluator()
	reports := eval.EvaluateAllFrameworks()
	if len(reports) != 6 {
		t.Fatalf("expected 6 compliance frameworks, got %d", len(reports))
	}

	for _, rep := range reports {
		if !rep.Passed || rep.Score < 95.0 {
			t.Errorf("framework %s failed with score %.2f", rep.Framework, rep.Score)
		}
	}
}

func TestTelemetryPerformanceBenchmark(t *testing.T) {
	bench := telemetry.NewBenchmarkEvaluator()

	// Simulate 100 requests meeting banking targets
	latencies := make([]time.Duration, 100)
	for i := 0; i < 95; i++ {
		latencies[i] = time.Duration(10+i) * time.Millisecond // 10ms - 104ms
	}
	for i := 95; i < 99; i++ {
		latencies[i] = time.Duration(150+i) * time.Millisecond // < 300ms
	}
	latencies[99] = 450 * time.Millisecond // < 1000ms

	summary := bench.EvaluateLatencies(latencies, 0)
	if !summary.SloCompliant {
		t.Fatalf("expected SLO compliance, got P95: %v, P99: %v", summary.P95, summary.P99)
	}
	if summary.Availability < 0.9995 {
		t.Fatalf("availability below target: %f", summary.Availability)
	}
}

func TestCanonicalStagesAndPipelineSpecs(t *testing.T) {
	stages := core.CanonicalStages()
	if len(stages) != 10 {
		t.Fatalf("expected 10 canonical stages, got %d", len(stages))
	}

	expected := []core.PipelineStage{
		core.StageValidate,
		core.StageSecurity,
		core.StageTest,
		core.StagePerf,
		core.StageCompliance,
		core.StageBuild,
		core.StagePackage,
		core.StageDeploy,
		core.StageVerify,
		core.StageRelease,
	}

	for i, stage := range stages {
		if stage != expected[i] {
			t.Errorf("stage mismatch at index %d: expected %s, got %s", i, expected[i], stage)
		}
	}
}
