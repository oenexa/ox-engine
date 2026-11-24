package governance

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/oenexa/ox-engine/internal/core"
)

const Law7MaxLines = 384

var legacyPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)\boengo\b`),
	regexp.MustCompile(`(?i)oengo-`),
}

// Guard enforcer for enterprise invariants
type Guard struct{}

func NewGuard() *Guard {
	return &Guard{}
}

// ValidateFourEyes ensures disjoint actors for Creator, Reviewer, and Approver
func (g *Guard) ValidateFourEyes(creator, reviewer, approver string) core.FourEyesCheck {
	c := strings.ToLower(strings.TrimSpace(creator))
	r := strings.ToLower(strings.TrimSpace(reviewer))
	a := strings.ToLower(strings.TrimSpace(approver))

	if c == "" || r == "" || a == "" {
		return core.FourEyesCheck{
			Creator:   creator,
			Reviewer:  reviewer,
			Approver:  approver,
			IsValid:   false,
			Violation: "Creator, Reviewer, and Approver must all be specified",
		}
	}

	if c == r || c == a || r == a {
		return core.FourEyesCheck{
			Creator:   creator,
			Reviewer:  reviewer,
			Approver:  approver,
			IsValid:   false,
			Violation: "Four-Eyes Violation: Creator, Reviewer, and Approver must be mutually distinct actors",
		}
	}

	return core.FourEyesCheck{
		Creator:  creator,
		Reviewer: reviewer,
		Approver: approver,
		IsValid:  true,
	}
}

// ValidateLaw7 verifies line counts are strictly < 385
func (g *Guard) ValidateLaw7(files map[string]int) []core.Law7Result {
	results := make([]core.Law7Result, 0, len(files))
	for path, lines := range files {
		isCompliant := lines <= Law7MaxLines
		results = append(results, core.Law7Result{
			FilePath:    path,
			LineCount:   lines,
			MaxAllowed:  Law7MaxLines,
			IsCompliant: isCompliant,
		})
	}
	return results
}

// ScanZeroLegacyPresence verifies zero occurrence of forbidden legacy terms
func (g *Guard) ScanZeroLegacyPresence(snippets []string) (bool, []string) {
	var violations []string
	for idx, text := range snippets {
		for _, p := range legacyPatterns {
			if p.MatchString(text) {
				violations = append(violations, fmt.Sprintf("Forbidden legacy pattern matched at snippet %d: %s", idx, p.String()))
			}
		}
	}
	return len(violations) == 0, violations
}
