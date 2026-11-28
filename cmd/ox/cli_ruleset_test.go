package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestOXCLIRulesetCommands(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		p := r.URL.Path
		m := r.Method

		switch {
		case m == "GET" && p == "/api/v1/repos/test-repo/rulesets":
			_ = json.NewEncoder(w).Encode([]map[string]interface{}{
				{
					"id":          "rs_101",
					"name":        "Commit Format Policy",
					"target_ref":  "refs/heads/main",
					"enforcement": "evaluate",
				},
			})
		case m == "POST" && p == "/api/v1/repos/test-repo/rulesets":
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"id":          "rs_102",
				"name":        "Push Protection Rule",
				"enforcement": "active",
			})
		case m == "GET" && p == "/api/v1/repos/test-repo/rulesets/rs_101/evaluations":
			_ = json.NewEncoder(w).Encode([]map[string]interface{}{
				{
					"commit_sha":  "a1b2c3d4e5f6",
					"ref_name":    "refs/heads/main",
					"actor":       "alice",
					"passed":      true,
					"enforcement": "evaluate",
				},
			})
		case m == "DELETE" && p == "/api/v1/repos/test-repo/rulesets/rs_101":
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"deleted": true})
		default:
			http.NotFound(w, r)
		}
	}))
	defer ts.Close()

	client := &APIClient{BaseURL: ts.URL, Token: "test-token", HTTPClient: ts.Client()}

	// 1. List rulesets
	if err := handleRepoCLI(client, []string{"ruleset", "list", "test-repo"}); err != nil {
		t.Fatalf("ruleset list failed: %v", err)
	}

	// 2. Create ruleset
	if err := handleRepoCLI(client, []string{
		"ruleset", "create", "test-repo", "Push Protection Rule",
		"--ref=refs/heads/main", "--enforcement=active", "--msg-pattern=^feat: .+",
	}); err != nil {
		t.Fatalf("ruleset create failed: %v", err)
	}

	// 3. Query evaluations
	if err := handleRepoCLI(client, []string{"ruleset", "evaluations", "test-repo", "rs_101"}); err != nil {
		t.Fatalf("ruleset evaluations failed: %v", err)
	}

	// 4. Delete ruleset
	if err := handleRepoCLI(client, []string{"ruleset", "delete", "test-repo", "rs_101"}); err != nil {
		t.Fatalf("ruleset delete failed: %v", err)
	}
}
