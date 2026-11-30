package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestOXCLIEMUCommands(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		p := r.URL.Path
		m := r.Method

		switch {
		case m == "GET" && p == "/api/v1/orgs/demo/emu":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"org_slug":             "demo",
				"enabled":              true,
				"managed_domain":       "bank.corp",
				"namespace_suffix":     "corp",
				"allow_personal_repos": false,
				"oidc_issuer_url":      "https://idp.bank.corp",
				"claim_mappings":       []interface{}{},
			})

		case m == "PUT" && p == "/api/v1/orgs/demo/emu":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"org_slug":         "demo",
				"enabled":          true,
				"namespace_suffix": "corp",
			})

		case m == "POST" && p == "/api/v1/orgs/demo/emu/sync":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"user_id":          "emu_ext_1",
				"managed_username": "sarah_corp",
				"department":       "cybersecurity",
				"assigned_roles":   []string{"security_manager"},
			})

		case m == "GET" && p == "/api/v1/orgs/demo/emu/users":
			_ = json.NewEncoder(w).Encode([]map[string]interface{}{
				{
					"user_id":          "emu_ext_1",
					"managed_username": "sarah_corp",
					"external_id":      "ext_1",
					"department":       "cybersecurity",
					"cost_center":      "CC-101",
					"assigned_roles":   []string{"security_manager"},
				},
			})

		case m == "GET" && p == "/api/v1/orgs/demo/emu/users/emu_ext_1":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"user_id":          "emu_ext_1",
				"managed_username": "sarah_corp",
				"external_id":      "ext_1",
				"department":       "cybersecurity",
				"cost_center":      "CC-101",
				"assigned_roles":   []string{"security_manager"},
				"synced_at":        "2026-11-30T00:00:00Z",
			})

		default:
			http.NotFound(w, r)
		}
	}))
	defer ts.Close()

	client := &APIClient{BaseURL: ts.URL, Token: "test-token", HTTPClient: ts.Client()}

	// 1. Config GET
	if err := handleEMUCLI(client, []string{"config", "demo"}); err != nil {
		t.Fatalf("emu config failed: %v", err)
	}

	// 2. Set Config PUT
	if err := handleEMUCLI(client, []string{"set-config", "demo", "--enable", "--suffix=corp", "--domain=bank.corp"}); err != nil {
		t.Fatalf("emu set-config failed: %v", err)
	}

	// 3. Sync User POST
	if err := handleEMUCLI(client, []string{"sync", "demo", "ext_1", "--preferred=sarah", "--department=cybersecurity"}); err != nil {
		t.Fatalf("emu sync failed: %v", err)
	}

	// 4. List Users GET
	if err := handleEMUCLI(client, []string{"users", "demo"}); err != nil {
		t.Fatalf("emu users list failed: %v", err)
	}

	// 5. View User GET
	if err := handleEMUCLI(client, []string{"view", "demo", "emu_ext_1"}); err != nil {
		t.Fatalf("emu view user failed: %v", err)
	}
}
