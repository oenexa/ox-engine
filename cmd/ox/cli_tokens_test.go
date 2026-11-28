package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestOXCLITokenCommands(t *testing.T) {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /api/v1/auth/fine-grained-tokens", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"token": "ox_pat_test1234567890abcdef",
			"metadata": map[string]interface{}{
				"id":         "fpat_abc123",
				"name":       "ci-runner-token",
				"expires_at": "2026-12-30T00:00:00Z",
			},
		})
	})

	mux.HandleFunc("GET /api/v1/auth/fine-grained-tokens", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode([]map[string]interface{}{
			{
				"id":               "fpat_abc123",
				"name":             "ci-runner-token",
				"status":           "active",
				"target_all_repos": false,
				"expires_at":       "2026-12-30T00:00:00Z",
			},
		})
	})

	mux.HandleFunc("DELETE /api/v1/auth/fine-grained-tokens/{id}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]bool{"revoked": true})
	})

	mux.HandleFunc("POST /api/v1/auth/fine-grained-tokens/verify", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"allowed":  true,
			"token_id": "fpat_abc123",
		})
	})

	ts := httptest.NewServer(mux)
	defer ts.Close()

	client := &APIClient{BaseURL: ts.URL, Token: "dummy-test-token", HTTPClient: ts.Client()}

	// 1. Create Fine-Grained Token
	if err := handleTokenCLI(client, []string{"create-fg", "ci-runner-token", "--repos=core-repo,infra-repo", "--perms=code:write,issues:read", "--days=30"}); err != nil {
		t.Fatalf("create-fg failed: %v", err)
	}

	// 2. List Fine-Grained Tokens
	if err := handleTokenCLI(client, []string{"list-fg"}); err != nil {
		t.Fatalf("list-fg failed: %v", err)
	}

	// 3. Verify Token
	if err := handleTokenCLI(client, []string{"verify-fg", "ox_pat_test1234567890abcdef", "--repo=core-repo", "--resource=code", "--action=write"}); err != nil {
		t.Fatalf("verify-fg failed: %v", err)
	}

	// 4. Revoke Token
	if err := handleTokenCLI(client, []string{"revoke-fg", "fpat_abc123"}); err != nil {
		t.Fatalf("revoke-fg failed: %v", err)
	}
}
