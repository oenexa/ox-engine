package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestOXCLIAuditStreamCommands(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		p := r.URL.Path
		m := r.Method

		switch {
		case m == "GET" && p == "/api/v1/orgs/corp/audit-streams":
			_ = json.NewEncoder(w).Encode([]map[string]interface{}{
				{
					"id":           "astream_101",
					"org_id":       "org_123",
					"name":         "Splunk-SIEM",
					"stream_type":  "splunk",
					"endpoint_url": "https://splunk.internal:8088/services/collector",
					"enabled":      true,
					"created_at":   "2026-11-28T09:00:00Z",
				},
			})
		case m == "POST" && p == "/api/v1/orgs/corp/audit-streams":
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"id":           "astream_102",
				"org_id":       "org_123",
				"name":         "Datadog-Audit",
				"stream_type":  "datadog",
				"endpoint_url": "https://http-intake.logs.datadoghq.com/v1/input",
				"enabled":      true,
			})
		case m == "POST" && p == "/api/v1/orgs/corp/audit-streams/astream_101/test":
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"success":     true,
				"status_code": 200,
				"event_id":    "evt-test-999",
			})
		case m == "GET" && p == "/api/v1/orgs/corp/audit-streams/astream_101/deliveries":
			_ = json.NewEncoder(w).Encode([]map[string]interface{}{
				{
					"id":           "deliv_1",
					"event_id":     "evt-test-999",
					"action":       "AUDIT_STREAM_TEST",
					"status_code":  200,
					"success":      true,
					"delivered_at": "2026-11-28T09:05:00Z",
				},
			})
		case m == "DELETE" && p == "/api/v1/orgs/corp/audit-streams/astream_101":
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"deleted": true})
		default:
			http.NotFound(w, r)
		}
	}))
	defer ts.Close()

	client := &APIClient{BaseURL: ts.URL, Token: "mock-session-token", HTTPClient: ts.Client()}

	// 1. List streams
	if err := handleOrgCLI(client, []string{"audit-stream", "list", "corp"}); err != nil {
		t.Fatalf("ox org audit-stream list failed: %v", err)
	}

	// 2. Create stream
	if err := handleOrgCLI(client, []string{"audit-stream", "create", "corp", "Datadog-Audit", "https://http-intake.logs.datadoghq.com/v1/input", "datadog", "secret123"}); err != nil {
		t.Fatalf("ox org audit-stream create failed: %v", err)
	}

	// 3. Test stream
	if err := handleOrgCLI(client, []string{"audit-stream", "test", "corp", "astream_101"}); err != nil {
		t.Fatalf("ox org audit-stream test failed: %v", err)
	}

	// 4. Deliveries
	if err := handleOrgCLI(client, []string{"audit-stream", "deliveries", "corp", "astream_101"}); err != nil {
		t.Fatalf("ox org audit-stream deliveries failed: %v", err)
	}

	// 5. Delete stream
	if err := handleOrgCLI(client, []string{"audit-stream", "delete", "corp", "astream_101"}); err != nil {
		t.Fatalf("ox org audit-stream delete failed: %v", err)
	}
}
