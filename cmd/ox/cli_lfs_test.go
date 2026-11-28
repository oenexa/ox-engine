package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestOXCLILFSCommands(t *testing.T) {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/v1/repos/{name}/lfs/backends", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode([]map[string]interface{}{
			{
				"backend_name": "local-primary",
				"region":       "local-default",
				"driver_type":  "local",
				"is_primary":   true,
				"status":       "healthy",
			},
			{
				"backend_name": "s3-frankfurt",
				"region":       "eu-central-1",
				"driver_type":  "s3",
				"is_primary":   false,
				"status":       "healthy",
			},
		})
	})

	mux.HandleFunc("POST /api/v1/repos/{name}/lfs/objects/{oid}/replicate", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{
			"status": "replicated",
		})
	})

	mux.HandleFunc("GET /api/v1/repos/{name}/lfs/objects/{oid}/replicas", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode([]map[string]interface{}{
			{
				"backend_name": "local-primary",
				"region":       "local-default",
				"status":       "synced",
				"synced_at":    "2026-11-28T02:00:00Z",
			},
			{
				"backend_name": "s3-frankfurt",
				"region":       "eu-central-1",
				"status":       "synced",
				"synced_at":    "2026-11-28T02:05:00Z",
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

	// 1. ox repo lfs backends
	if err := handleRepoLFSCLI(client, []string{"backends", "ox-core"}); err != nil {
		t.Fatalf("handleRepoLFSCLI backends failed: %v", err)
	}

	// 2. ox repo lfs replicate
	if err := handleRepoLFSCLI(client, []string{"replicate", "ox-core", "c1234567890abcdef", "--region=eu-central-1"}); err != nil {
		t.Fatalf("handleRepoLFSCLI replicate failed: %v", err)
	}

	// 3. ox repo lfs replicas
	if err := handleRepoLFSCLI(client, []string{"replicas", "ox-core", "c1234567890abcdef"}); err != nil {
		t.Fatalf("handleRepoLFSCLI replicas failed: %v", err)
	}
}
