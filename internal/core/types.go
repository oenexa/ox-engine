package core

import "time"

// RuntimeEnvironment designates deployment tier
type RuntimeEnvironment string

const (
	EnvDevelopment RuntimeEnvironment = "development"
	EnvStaging     RuntimeEnvironment = "staging"
	EnvProduction  RuntimeEnvironment = "production"
)

// PipelineStage defines the 10 canonical lifecycle phases
type PipelineStage string

const (
	StageValidate   PipelineStage = "validate"
	StageSecurity   PipelineStage = "security"
	StageTest       PipelineStage = "test"
	StagePerf       PipelineStage = "performance"
	StageCompliance PipelineStage = "compliance"
	StageBuild      PipelineStage = "build"
	StagePackage    PipelineStage = "package"
	StageDeploy     PipelineStage = "deploy"
	StageVerify     PipelineStage = "verify"
	StageRelease    PipelineStage = "release"
)

// CanonicalStages returns the ordered 10-stage pipeline execution path
func CanonicalStages() []PipelineStage {
	return []PipelineStage{
		StageValidate,
		StageSecurity,
		StageTest,
		StagePerf,
		StageCompliance,
		StageBuild,
		StagePackage,
		StageDeploy,
		StageVerify,
		StageRelease,
	}
}

// Job represents an execution unit in the DAG
type Job struct {
	ID           string                 `json:"id"`
	Name         string                 `json:"name"`
	Stage        PipelineStage          `json:"stage"`
	Commands     []string               `json:"commands"`
	Matrix       map[string][]string    `json:"matrix,omitempty"`
	Needs        []string               `json:"needs,omitempty"`
	Retries      int                    `json:"retries,omitempty"`
	Parallel     bool                   `json:"parallel,omitempty"`
	Artifacts    []string               `json:"artifacts,omitempty"`
	CacheKey     string                 `json:"cache_key,omitempty"`
	ApprovalReq  *ApprovalRequirement   `json:"approval_req,omitempty"`
	RollbackStep *RollbackAction        `json:"rollback_step,omitempty"`
}

// ApprovalRequirement configures Four-Eyes gates before stage entry
type ApprovalRequirement struct {
	RequiredRoles []string `json:"required_roles"`
	MinimumCount  int      `json:"minimum_count"`
	ApprovedBy    []string `json:"approved_by,omitempty"`
}

// RollbackAction represents automated recovery invocation
type RollbackAction struct {
	ActionName string   `json:"action_name"`
	Commands   []string `json:"commands"`
	TriggerOn  string   `json:"trigger_on"` // "failure" or "error"
}

// JobExecutionResult tracks status of a single job instance
type JobExecutionResult struct {
	JobID       string            `json:"job_id"`
	Stage       PipelineStage     `json:"stage"`
	MatrixVars  map[string]string `json:"matrix_vars,omitempty"`
	Status      string            `json:"status"` // PASSED, FAILED, RETRIED, ROLLED_BACK
	RetriesUsed int               `json:"retries_used"`
	Duration    time.Duration     `json:"duration"`
	Output      string            `json:"output,omitempty"`
	ErrorMsg    string            `json:"error,omitempty"`
}

// PipelineResult represents full execution of an ox.yaml pipeline
type PipelineResult struct {
	PipelineID    string               `json:"pipeline_id"`
	Repository    string               `json:"repository"`
	OverallStatus string               `json:"overall_status"`
	Duration      time.Duration        `json:"duration"`
	JobResults    []JobExecutionResult `json:"job_results"`
	Timestamp     time.Time            `json:"timestamp"`
	RollbackRun   bool                 `json:"rollback_run"`
}

// DomainDescriptor represents one of the 15 OX Engine domains
type DomainDescriptor struct {
	DomainID     string   `json:"domain_id"`
	Name         string   `json:"name"`
	Repository   string   `json:"repository"`
	OwnerTeam    string   `json:"owner_team"`
	Boundaries   string   `json:"boundaries"`
	APIType      string   `json:"api_type"` // gRPC, REST, CLI
	Events       []string `json:"events"`
	Status       string   `json:"status"`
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

// ComplianceFrameworkReport covers ISO 27001, SOC 2, NIST CSF, CIS, OWASP, GDPR
type ComplianceFrameworkReport struct {
	Framework string   `json:"framework"`
	Passed    bool     `json:"passed"`
	Score     float64  `json:"score"`
	Controls  []string `json:"controls"`
	Findings  []string `json:"findings,omitempty"`
}
