package evidence

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/oenexa/ox-engine/internal/core"
)

// Collector handles cryptographic evidence hashing and formatting
type Collector struct{}

func NewCollector() *Collector {
	return &Collector{}
}

// CanonicalJSON recursively serializes key-sorted JSON (RFC 8785)
func (c *Collector) CanonicalJSON(v interface{}) ([]byte, error) {
	switch val := v.(type) {
	case map[string]interface{}:
		keys := make([]string, 0, len(val))
		for k := range val {
			keys = append(keys, k)
		}
		sort.Strings(keys)

		buf := []byte("{")
		for i, k := range keys {
			if i > 0 {
				buf = append(buf, ',')
			}
			kb, _ := json.Marshal(k)
			vb, err := c.CanonicalJSON(val[k])
			if err != nil {
				return nil, err
			}
			buf = append(buf, kb...)
			buf = append(buf, ':')
			buf = append(buf, vb...)
		}
		buf = append(buf, '}')
		return buf, nil
	default:
		return json.Marshal(v)
	}
}

// ComputeDigest computes hex-encoded SHA-256
func (c *Collector) ComputeDigest(data []byte) string {
	hash := sha256.Sum256(data)
	return hex.EncodeToString(hash[:])
}

// CreateRecord constructs and seals a validated evidence entry
func (c *Collector) CreateRecord(
	evidenceID, testID, reqID, repo string,
	env core.RuntimeEnvironment,
	version, commitHash, creator, reviewer, approver, status string,
	data map[string]interface{},
) (*core.EvidenceRecord, error) {
	if creator == reviewer || creator == approver || reviewer == approver {
		return nil, errors.New("Four-Eyes Violation: Creator, Reviewer, and Approver must be distinct for evidence generation")
	}

	record := &core.EvidenceRecord{
		EvidenceID:    evidenceID,
		TestID:        testID,
		RequirementID: reqID,
		Repository:    repo,
		Environment:   env,
		Version:       version,
		CommitHash:    commitHash,
		Creator:       creator,
		Reviewer:      reviewer,
		Approver:      approver,
		ExecutionTime: time.Now().UTC(),
		Status:        status,
		Data:          data,
	}

	serialized, err := c.CanonicalJSON(data)
	if err != nil {
		return nil, err
	}
	record.Sha256Digest = c.ComputeDigest(serialized)

	return record, nil
}

// FormatMatrixRow generates standard markdown row for traceability matrix
func (c *Collector) FormatMatrixRow(rec *core.EvidenceRecord, spec, file string) string {
	commitShort := rec.CommitHash
	if len(commitShort) > 7 {
		commitShort = commitShort[:7]
	}
	return fmt.Sprintf("| **%s** | %s | %s | `%s` | `%s` | `%s` | `%s` | %s | %s | **APPROVED** |",
		rec.RequirementID, rec.Repository, spec, file, commitShort, rec.TestID, rec.EvidenceID, rec.Reviewer, rec.Approver)
}
