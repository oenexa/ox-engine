package testing

import (
	"errors"
	"testing"

	"github.com/oenexa/ox-engine/internal/core"
	"github.com/oenexa/ox-engine/internal/evidence"
	"github.com/oenexa/ox-engine/internal/governance"
	"github.com/oenexa/ox-engine/internal/workflow"
)

func TestFourEyesGovernance(t *testing.T) {
	guard := governance.NewGuard()

	// Valid separation
	res := guard.ValidateFourEyes("developer-alice", "reviewer-bob", "architect-carol")
	if !res.IsValid {
		t.Fatalf("expected four-eyes check to pass, got violation: %s", res.Violation)
	}

	// Invalid: creator == reviewer
	invalid := guard.ValidateFourEyes("developer-alice", "developer-alice", "architect-carol")
	if invalid.IsValid {
		t.Fatalf("expected four-eyes check to fail when creator equals reviewer")
	}

	// Invalid: reviewer == approver
	invalid2 := guard.ValidateFourEyes("developer-alice", "reviewer-bob", "reviewer-bob")
	if invalid2.IsValid {
		t.Fatalf("expected four-eyes check to fail when reviewer equals approver")
	}
}

func TestLaw7LineCeiling(t *testing.T) {
	guard := governance.NewGuard()

	files := map[string]int{
		"cmd/ox/main.go": 142,
		"internal/core/types.go": 80,
		"internal/governance/guard.go": 87,
		"internal/evidence/collector.go": 102,
		"oversized_file.go": 450,
	}

	results := guard.ValidateLaw7(files)
	compliantCount := 0
	nonCompliantCount := 0

	for _, r := range results {
		if r.IsCompliant {
			compliantCount++
		} else {
			nonCompliantCount++
			if r.FilePath != "oversized_file.go" {
				t.Errorf("unexpected non-compliant file: %s", r.FilePath)
			}
		}
	}

	if compliantCount != 4 || nonCompliantCount != 1 {
		t.Fatalf("expected 4 compliant and 1 non-compliant, got %d and %d", compliantCount, nonCompliantCount)
	}
}

func TestZeroLegacyPresence(t *testing.T) {
	guard := governance.NewGuard()

	cleanSnippets := []string{
		"package core",
		"Oenexa Exchange Institutional Gateway",
		"https://oenexa.com/api/v1/trade",
	}

	ok, violations := guard.ScanZeroLegacyPresence(cleanSnippets)
	if !ok || len(violations) > 0 {
		t.Fatalf("expected clean snippets to pass, got violations: %v", violations)
	}

	dirtySnippets := []string{
		"Clean snippet",
		"import github.com/oenexa/oengo-api",
	}

	ok2, violations2 := guard.ScanZeroLegacyPresence(dirtySnippets)
	if ok2 || len(violations2) == 0 {
		t.Fatalf("expected legacy snippet to be detected and flagged")
	}
}

func TestCanonicalEvidenceDigest(t *testing.T) {
	collector := evidence.NewCollector()

	// RFC 8785 Order Independence Test
	dataA := map[string]interface{}{"b": 2, "a": 1}
	dataB := map[string]interface{}{"a": 1, "b": 2}

	jsonA, err := collector.CanonicalJSON(dataA)
	if err != nil {
		t.Fatalf("failed to serialize dataA: %v", err)
	}

	jsonB, err := collector.CanonicalJSON(dataB)
	if err != nil {
		t.Fatalf("failed to serialize dataB: %v", err)
	}

	if string(jsonA) != string(jsonB) {
		t.Fatalf("expected canonical JSON to be identical regardless of key order, got %s vs %s", jsonA, jsonB)
	}

	digestA := collector.ComputeDigest(jsonA)
	digestB := collector.ComputeDigest(jsonB)
	if digestA != digestB {
		t.Fatalf("expected matching SHA-256 digests, got %s vs %s", digestA, digestB)
	}

	record, err := collector.CreateRecord("EV-OX-001", "TC-OX-001", "REQ-PLAT-01", "ox-engine",
		core.EnvProduction, "v1.0.0", "d7ab410", "alice", "bob", "carol", "PASS", dataA)
	if err != nil {
		t.Fatalf("failed to create evidence record: %v", err)
	}

	if len(record.Sha256Digest) != 64 {
		t.Fatalf("expected 64-char SHA-256 digest, got len %d", len(record.Sha256Digest))
	}
}

func TestWorkflowEngineRun(t *testing.T) {
	eng := workflow.NewEngine()

	// Default full run
	res := eng.Run("ox-engine", nil)
	if res.OverallStatus != "PASSED" {
		t.Fatalf("expected pipeline to pass, got %s", res.OverallStatus)
	}
	if len(res.Gates) != 8 {
		t.Fatalf("expected 8 gates, got %d", len(res.Gates))
	}

	// Halting on gate failure
	resFail := eng.Run("ox-engine", map[string]func() (bool, string, error){
		"test": func() (bool, string, error) {
			return false, "", errors.New("unit test failed in module")
		},
	})

	if resFail.OverallStatus != "FAILED" {
		t.Fatalf("expected pipeline to fail, got %s", resFail.OverallStatus)
	}
	if len(resFail.Gates) != 3 { // validate -> security -> test (fails) -> halts
		t.Fatalf("expected pipeline to halt at gate 3, got %d gates", len(resFail.Gates))
	}
}
