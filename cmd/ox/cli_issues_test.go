package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestOXCLIIssuesCommands(t *testing.T) {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/v1/repos/{name}/issues", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode([]map[string]interface{}{
			{"number": 1, "title": "Crash on startup", "state": "open", "author": "alice"},
		})
	})

	mux.HandleFunc("POST /api/v1/repos/{name}/issues", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"number": 2, "title": "New Issue", "state": "open", "author": "tester",
		})
	})

	mux.HandleFunc("GET /api/v1/repos/{name}/issues/templates", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode([]map[string]interface{}{
			{"name": "bug_report", "title_prefix": "[BUG] ", "description": "Bug report template"},
		})
	})

	mux.HandleFunc("POST /api/v1/repos/{name}/issues/templates", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"id": "tmpl-1", "name": "bug_report",
		})
	})

	mux.HandleFunc("POST /api/v1/repos/{name}/issues/{num}/reactions", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"reactions": map[string][]string{
				"+1": {"alice"},
			},
		})
	})

	ts := httptest.NewServer(mux)
	defer ts.Close()

	client := &APIClient{
		BaseURL:    ts.URL,
		Token:      "test-token",
		HTTPClient: ts.Client(),
	}

	if err := handleIssueCLI(client, []string{"list", "ox-core"}); err != nil {
		t.Fatalf("handleIssueCLI list failed: %v", err)
	}
	if err := handleIssueCLI(client, []string{"create", "ox-core", "New Issue", "Issue details"}); err != nil {
		t.Fatalf("handleIssueCLI create failed: %v", err)
	}
	if err := handleIssueCLI(client, []string{"template", "list", "ox-core"}); err != nil {
		t.Fatalf("handleIssueCLI template list failed: %v", err)
	}
	if err := handleIssueCLI(client, []string{"template", "create", "ox-core", "bug_report", "Bug report template"}); err != nil {
		t.Fatalf("handleIssueCLI template create failed: %v", err)
	}
	if err := handleIssueCLI(client, []string{"react", "ox-core", "1", "+1"}); err != nil {
		t.Fatalf("handleIssueCLI react failed: %v", err)
	}
}
