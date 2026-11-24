package telemetry

import (
	"sort"
	"time"
)

// PerformanceSummary contains latency percentiles and error metrics
type PerformanceSummary struct {
	TotalRequests int           `json:"total_requests"`
	P50           time.Duration `json:"p50"`
	P95           time.Duration `json:"p95"`
	P99           time.Duration `json:"p99"`
	ErrorRate     float64       `json:"error_rate"`
	Availability  float64       `json:"availability"`
	P95Compliant  bool          `json:"p95_compliant"`
	P99Compliant  bool          `json:"p99_compliant"`
	SloCompliant  bool          `json:"slo_compliant"`
}

// BenchmarkEvaluator evaluates metric samples against strict FinTech targets
type BenchmarkEvaluator struct {
	targetP95          time.Duration
	targetP99          time.Duration
	targetAvailability float64
	maxErrorRate       float64
}

func NewBenchmarkEvaluator() *BenchmarkEvaluator {
	return &BenchmarkEvaluator{
		targetP95:          300 * time.Millisecond,
		targetP99:          1000 * time.Millisecond,
		targetAvailability: 0.9995,
		maxErrorRate:       0.001, // 0.1%
	}
}

// EvaluateLatencies computes percentiles and validates targets
func (b *BenchmarkEvaluator) EvaluateLatencies(latencies []time.Duration, errorsCount int) PerformanceSummary {
	n := len(latencies)
	if n == 0 {
		return PerformanceSummary{
			Availability: 1.0,
			SloCompliant: true,
		}
	}

	sorted := make([]time.Duration, n)
	copy(sorted, latencies)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i] < sorted[j] })

	p50 := sorted[n*50/100]
	p95 := sorted[n*95/100]
	p99 := sorted[n*99/100]

	errorRate := float64(errorsCount) / float64(n)
	availability := 1.0 - errorRate

	p95Compliant := p95 <= b.targetP95
	p99Compliant := p99 <= b.targetP99
	sloCompliant := availability >= b.targetAvailability && errorRate <= b.maxErrorRate && p95Compliant && p99Compliant

	return PerformanceSummary{
		TotalRequests: n,
		P50:           p50,
		P95:           p95,
		P99:           p99,
		ErrorRate:     errorRate,
		Availability:  availability,
		P95Compliant:  p95Compliant,
		P99Compliant:  p99Compliant,
		SloCompliant:  sloCompliant,
	}
}
