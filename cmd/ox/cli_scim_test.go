package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestOXCLISCIMCommands(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		p := r.URL.Path
		m := r.Method

		switch {
		case m == "GET" && p == "/api/v1/orgs/corp/scim/tokens":
			_ = json.NewEncoder(w).Encode([]map[string]interface{}{
				{
					"id":            "tok_scim_1",
					"org_id":        "org_123",
					"name":          "Okta-Production",
					"token_preview": "ox_scim_abc...",
					"created_at":    "2026-11-28T09:00:00Z",
					"expires_at":    "2027-11-28T09:00:00Z",
				},
			})
		case m == "POST" && p == "/api/v1/orgs/corp/scim/tokens":
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"token": "ox_scim_1234567890abcdef1234567890abcdef",
				"metadata": map[string]interface{}{
					"id":            "tok_scim_2",
					"org_id":        "org_123",
					"name":          "EntraID-Sync",
					"token_preview": "ox_scim_123...",
				},
			})
		case m == "DELETE" && p == "/api/v1/orgs/corp/scim/tokens/tok_scim_1":
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"deleted": true})
		case m == "GET" && p == "/api/v1/scim/v2/organizations/corp/Users":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"totalResults": 1,
				"Resources": []map[string]interface{}{
					{
						"id":         "scim_usr_1",
						"userName":   "alice@corp.com",
						"externalId": "ext_alice",
						"active":     true,
					},
				},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer ts.Close()

	client := &APIClient{BaseURL: ts.URL, Token: "mock-session-token", HTTPClient: ts.Client()}

	// 1. List tokens
	if err := handleOrgCLI(client, []string{"scim", "tokens", "corp"}); err != nil {
		t.Fatalf("ox org scim tokens failed: %v", err)
	}

	// 2. Create token
	if err := handleOrgCLI(client, []string{"scim", "token-create", "corp", "EntraID-Sync", "365"}); err != nil {
		t.Fatalf("ox org scim token-create failed: %v", err)
	}

	// 3. List provisioned users
	if err := handleOrgCLI(client, []string{"scim", "users", "corp"}); err != nil {
		t.Fatalf("ox org scim users failed: %v", err)
	}

	// 4. Revoke token
	if err := handleOrgCLI(client, []string{"scim", "token-revoke", "corp", "tok_scim_1"}); err != nil {
		t.Fatalf("ox org scim token-revoke failed: %v", err)
	}
}
