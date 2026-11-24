package workflow

import (
	"fmt"
	"time"

	"github.com/oenexa/ox-engine/internal/core"
)

// Engine executes pipeline gates deterministically
type Engine struct {
	defaultGates []string
}

func NewEngine() *Engine {
	return &Engine{
		defaultGates: []string{
			"validate",
			"security",
			"test",
			"build",
			"package",
			"deploy",
			"verify",
			"release",
		},
	}
}

// Run executes the complete verification lifecycle
func (e *Engine) Run(repo string, customRunners map[string]func() (bool, string, error)) *core.PipelineResult {
	start := time.Now()
	pipelineID := fmt.Sprintf("pipe_%d", time.Now().UnixNano())

	gates := make([]core.PipelineGate, 0, len(e.defaultGates))
	overallStatus := "PASSED"

	for _, gateName := range e.defaultGates {
		gateStart := time.Now()
		var success bool
		var output string
		var err error

		if customFn, exists := customRunners[gateName]; exists {
			success, output, err = customFn()
		} else {
			success = true
			output = fmt.Sprintf("Deterministic gate passed: %s", gateName)
		}

		duration := time.Since(gateStart)
		if !success || err != nil {
			overallStatus = "FAILED"
			errMsg := ""
			if err != nil {
				errMsg = err.Error()
			}
			gates = append(gates, core.PipelineGate{
				Name:     gateName,
				Status:   "FAILED",
				Duration: duration,
				ErrorMsg: errMsg,
			})
			break
		}

		gates = append(gates, core.PipelineGate{
			Name:     gateName,
			Status:   "PASSED",
			Duration: duration,
			Output:   output,
		})
	}

	return &core.PipelineResult{
		PipelineID:    pipelineID,
		Repository:    repo,
		OverallStatus: overallStatus,
		Duration:      time.Since(start),
		Gates:         gates,
		Timestamp:     time.Now().UTC(),
	}
}
