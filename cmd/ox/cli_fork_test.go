package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCLIForkSubcommands(t *testing.T) {
	mux := http.NewServeMux()

	// 1. Fork network
	mux.HandleFunc("GET /api/v1/repos/{name}/forks/network", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"id":       "repo-1",
			"name":     "upstream-core",
			"owner_id": "alice",
			"is_fork":  false,
			"children": []map[string]interface{}{
				{
					"id":       "repo-2",
					"name":     "fork-core",
					"owner_id": "bob",
					"is_fork":  true,
				},
			},
		})
	})

	// 2. Fork policy GET & PUT
	mux.HandleFunc("GET /api/v1/repos/{name}/forks/policy", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"allow_forking":      true,
			"fork_target_policy": "all",
		})
	})
	mux.HandleFunc("PUT /api/v1/repos/{name}/forks/policy", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		var body map[string]interface{}
		_ = json.NewDecoder(r.Body).Decode(&body)
		_ = json.NewEncoder(w).Encode(body)
	})

	// 3. Detach fork
	mux.HandleFunc("POST /api/v1/repos/{name}/forks/detach", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"message":  "repository detached",
			"detached": true,
		})
	})

	// 4. Sync fork
	mux.HandleFunc("POST /api/v1/repos/{name}/forks/sync", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"status":  "fast_forward",
			"message": "Fast-forwarded to upstream HEAD",
		})
	})

	// 5. Fork events
	mux.HandleFunc("GET /api/v1/repos/{name}/forks/sync/events", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode([]map[string]interface{}{
			{
				"branch":      "main",
				"sync_status": "fast_forward",
				"actor_id":    "alice",
				"created_at":  "2026-11-30T02:00:00Z",
			},
		})
	})

	ts := httptest.NewServer(mux)
	defer ts.Close()

	client := &APIClient{BaseURL: ts.URL, Token: "test-token", HTTPClient: ts.Client()}

	if err := handleForkCLI(client, []string{"network", "my-repo"}); err != nil {
		t.Fatalf("fork network failed: %v", err)
	}

	if err := handleForkCLI(client, []string{"policy", "my-repo"}); err != nil {
		t.Fatalf("fork policy get failed: %v", err)
	}

	if err := handleForkCLI(client, []string{"policy", "my-repo", "--policy=org_only"}); err != nil {
		t.Fatalf("fork policy set failed: %v", err)
	}

	if err := handleForkCLI(client, []string{"sync", "my-repo", "--branch=main"}); err != nil {
		t.Fatalf("fork sync failed: %v", err)
	}

	if err := handleForkCLI(client, []string{"events", "my-repo"}); err != nil {
		t.Fatalf("fork events failed: %v", err)
	}

	if err := handleForkCLI(client, []string{"detach", "my-repo"}); err != nil {
		t.Fatalf("fork detach failed: %v", err)
	}

	if err := handleForkCLI(client, []string{"unknown", "my-repo"}); err == nil || !strings.Contains(err.Error(), "unknown") {
		t.Fatalf("expected unknown subcommand error, got %v", err)
	}
}
