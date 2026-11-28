package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestOXCLIQueueCommands(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		p := r.URL.Path
		m := r.Method

		switch {
		case m == "GET" && p == "/api/v1/repos/demo/merge-queue":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"repo_name": "demo",
				"settings": map[string]interface{}{
					"enabled":         true,
					"max_concurrency": 4,
					"batch_size":      1,
					"merge_method":    "merge",
				},
				"entries": []map[string]interface{}{
					{
						"id":              "mqe_101",
						"pr_number":       42,
						"head_branch":     "feat/login",
						"speculative_sha": "a1b2c3d4e5f67890",
						"status":          "testing",
						"position":        1,
						"enqueued_by":     "alice",
					},
				},
				"total_queued":  0,
				"total_testing": 1,
			})
		case m == "POST" && p == "/api/v1/repos/demo/pulls/42/enqueue":
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"id":              "mqe_101",
				"pr_number":       42,
				"status":          "testing",
				"position":        1,
				"speculative_sha": "a1b2c3d4e5f67890",
			})
		case m == "DELETE" && p == "/api/v1/repos/demo/pulls/42/dequeue":
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"status":    "dequeued",
				"pr_number": "42",
			})
		case m == "POST" && p == "/api/v1/repos/demo/merge-queue/ci":
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"id":     "mqe_101",
				"status": "merged",
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer ts.Close()

	client := &APIClient{BaseURL: ts.URL, Token: "dummy", HTTPClient: ts.Client()}

	// 1. ox pr queue demo
	if err := handlePRCLI(client, []string{"queue", "demo"}); err != nil {
		t.Fatalf("ox pr queue failed: %v", err)
	}

	// 2. ox pr enqueue demo 42
	if err := handlePRCLI(client, []string{"enqueue", "demo", "42"}); err != nil {
		t.Fatalf("ox pr enqueue failed: %v", err)
	}

	// 3. ox pr queue-ci demo mqe_101 --pass
	if err := handlePRCLI(client, []string{"queue-ci", "demo", "mqe_101"}); err != nil {
		t.Fatalf("ox pr queue-ci failed: %v", err)
	}

	// 4. ox pr dequeue demo 42
	if err := handlePRCLI(client, []string{"dequeue", "demo", "42"}); err != nil {
		t.Fatalf("ox pr dequeue failed: %v", err)
	}
}
