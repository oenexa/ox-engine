package logger

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestStructuredLoggerAndRedaction(t *testing.T) {
	var buf bytes.Buffer
	log := New("ox-engine", "debug", &buf)
	log.Info("auth attempt", "user", "alice", "password", "supersecret123", "token", "jwt-abc")
	log.Warn("rate limit approaching", "ip", "10.0.0.1")
	log.Error("connection dropped")
	log.Audit("alice", "DEPLOY", "ox-api", "SUCCESS")

	output := buf.String()
	if strings.Contains(output, "supersecret123") || strings.Contains(output, "jwt-abc") {
		t.Fatalf("sensitive values were not redacted: %s", output)
	}
	if !strings.Contains(output, "[REDACTED]") {
		t.Fatalf("expected [REDACTED] marker in logs: %s", output)
	}
	if !strings.Contains(output, "AUDIT_EVENT") {
		t.Fatalf("expected AUDIT_EVENT in logs: %s", output)
	}

	firstLine := strings.Split(strings.TrimSpace(output), "\n")[0]
	var parsed map[string]interface{}
	if err := json.Unmarshal([]byte(firstLine), &parsed); err != nil {
		t.Fatalf("expected valid JSON log line: %v", err)
	}
	if parsed["service"] != "ox-engine" {
		t.Fatalf("expected service=ox-engine, got %v", parsed["service"])
	}
	for _, lvl := range []string{"warn", "error", "info"} {
		l := New("ox-engine", lvl, nil)
		if l == nil {
			t.Fatalf("expected logger for level %s", lvl)
		}
	}
}
