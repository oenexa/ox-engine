package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestOXCLIClusterCommands(t *testing.T) {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/v1/cluster/status", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"term":              2,
			"leader_id":         "ox-node-1",
			"leader_address":    "127.0.0.1:8082",
			"total_nodes":       3,
			"healthy_nodes":     3,
			"quorum_size":       2,
			"is_quorum_healthy": true,
			"nodes": []map[string]interface{}{
				{
					"node_id":            "ox-node-1",
					"role":               "leader",
					"address":            "127.0.0.1:8082",
					"ssh_address":        "127.0.0.1:2222",
					"status":             "healthy",
					"active_connections": 10,
					"last_heartbeat":     time.Now().UTC(),
				},
				{
					"node_id":            "ox-node-2",
					"role":               "follower",
					"address":            "127.0.0.1:8084",
					"ssh_address":        "127.0.0.1:2223",
					"status":             "healthy",
					"active_connections": 4,
					"last_heartbeat":     time.Now().UTC(),
				},
			},
		})
	})

	mux.HandleFunc("POST /api/v1/cluster/nodes/heartbeat", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "recorded", "node_id": "ox-node-local"})
	})

	mux.HandleFunc("POST /api/v1/cluster/nodes/{id}/drain", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "draining", "node_id": r.PathValue("id")})
	})

	mux.HandleFunc("POST /api/v1/cluster/election", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"term": 3, "leader_id": "ox-node-2", "status": "elected"})
	})

	mux.HandleFunc("GET /api/v1/cluster/events", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode([]map[string]interface{}{
			{"event_type": "LEADER_ELECTED", "node_id": "ox-node-1"},
		})
	})

	ts := httptest.NewServer(mux)
	defer ts.Close()

	client := &APIClient{
		BaseURL:    ts.URL,
		Token:      "test-token",
		HTTPClient: ts.Client(),
	}

	// 1. ox cluster status
	if err := handleClusterCLI(client, []string{"status"}); err != nil {
		t.Fatalf("handleClusterCLI status failed: %v", err)
	}

	// 2. ox cluster heartbeat
	if err := handleClusterCLI(client, []string{"heartbeat"}); err != nil {
		t.Fatalf("handleClusterCLI heartbeat failed: %v", err)
	}

	// 3. ox cluster drain
	if err := handleClusterCLI(client, []string{"drain", "ox-node-2"}); err != nil {
		t.Fatalf("handleClusterCLI drain failed: %v", err)
	}

	// 4. ox cluster elect
	if err := handleClusterCLI(client, []string{"elect", "ox-node-2"}); err != nil {
		t.Fatalf("handleClusterCLI elect failed: %v", err)
	}

	// 5. ox cluster events
	if err := handleClusterCLI(client, []string{"events"}); err != nil {
		t.Fatalf("handleClusterCLI events failed: %v", err)
	}
}
