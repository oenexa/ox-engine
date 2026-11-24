package core

import "time"

// RuntimeEnvironment designates deployment tier
type RuntimeEnvironment string

const (
	EnvDevelopment RuntimeEnvironment = "development"
	EnvStaging     RuntimeEnvironment = "staging"
	EnvProduction  RuntimeEnvironment = "production"
)

// SystemHealthSummary encapsulates current engine state
type SystemHealthSummary struct {
	Version             string    `json:"version"`
	Status              string    `json:"status"`
	ManagedReposCount   int       `json:"managed_repos_count"`
	ActiveAgentsCount   int       `json:"active_agents_count"`
	GovernanceCompliant bool      `json:"governance_compliant"`
	Timestamp           time.Time `json:"timestamp"`
}

// PipelineGate represents an individual verification phase
type PipelineGate struct {
	Name       string        `json:"name"`
	Status     string        `json:"status"`
	Duration   time.Duration `json:"duration"`
	Output     string        `json:"output,omitempty"`
	ErrorMsg   string        `json:"error,omitempty"`
}

// PipelineResult represents full execution of an ox.yaml pipeline
type PipelineResult struct {
	PipelineID    string         `json:"pipeline_id"`
	Repository    string         `json:"repository"`
	OverallStatus string         `json:"overall_status"`
	Duration      time.Duration  `json:"duration"`
	Gates         []PipelineGate `json:"gates"`
	Timestamp     time.Time      `json:"timestamp"`
}

// FourEyesCheck represents non-negotiable governance separation
type FourEyesCheck struct {
	Creator   string `json:"creator"`
	Reviewer  string `json:"reviewer"`
	Approver  string `json:"approver"`
	IsValid   bool   `json:"is_valid"`
	Violation string `json:"violation,omitempty"`
}

// Law7Result tracks compliance with the < 385 LoC ceiling
type Law7Result struct {
	FilePath    string `json:"file_path"`
	LineCount   int    `json:"line_count"`
	MaxAllowed  int    `json:"max_allowed"`
	IsCompliant bool   `json:"is_compliant"`
}

// EvidenceRecord represents an immutable audit entry
type EvidenceRecord struct {
	EvidenceID    string                 `json:"evidence_id"`
	TestID        string                 `json:"test_id"`
	RequirementID string                 `json:"requirement_id"`
	Repository    string                 `json:"repository"`
	Environment   RuntimeEnvironment     `json:"environment"`
	Version       string                 `json:"version"`
	CommitHash    string                 `json:"commit_hash"`
	Creator       string                 `json:"creator"`
	Reviewer      string                 `json:"reviewer"`
	Approver      string                 `json:"approver"`
	ExecutionTime time.Time              `json:"execution_time"`
	Status        string                 `json:"status"`
	Sha256Digest  string                 `json:"sha256_digest"`
	Data          map[string]interface{} `json:"data"`
}
