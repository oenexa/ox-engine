package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestOXCLIAdvisoryCommands(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		p := r.URL.Path
		m := r.Method

		switch {
		case m == "GET" && p == "/api/v1/repos/demo/security/advisories":
			_ = json.NewEncoder(w).Encode([]map[string]interface{}{
				{
					"oxsa_id":        "OXSA-2026-1042",
					"title":          "Memory safety violation in handshake",
					"state":          "draft",
					"severity":       "critical",
					"is_private":     true,
					"reporter":       "sec-researcher",
					"private_branch": "advisory/OXSA-2026-1042-patch",
				},
			})

		case m == "POST" && p == "/api/v1/repos/demo/security/advisories":
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"oxsa_id":        "OXSA-2026-9999",
				"title":          "New Report",
				"state":          "draft",
				"private_branch": "advisory/OXSA-2026-9999-patch",
			})

		case m == "GET" && p == "/api/v1/repos/demo/security/advisories/OXSA-2026-1042":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"oxsa_id":        "OXSA-2026-1042",
				"title":          "Memory safety violation in handshake",
				"description":    "Full disclosure POC details",
				"state":          "draft",
				"severity":       "critical",
				"cve_id":         "CVE-2026-1042",
				"reporter":       "sec-researcher",
				"private_branch": "advisory/OXSA-2026-1042-patch",
				"created_at":     "2026-11-29T00:00:00Z",
			})

		case m == "GET" && p == "/api/v1/repos/demo/security/advisories/OXSA-2026-1042/comments":
			_ = json.NewEncoder(w).Encode([]map[string]interface{}{
				{
					"author":     "maintainer",
					"body":       "Reproduced vulnerability.",
					"created_at": "2026-11-29T00:05:00Z",
				},
			})

		case m == "POST" && p == "/api/v1/repos/demo/security/advisories/OXSA-2026-1042/comments":
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"status": "created"})

		case m == "PATCH" && p == "/api/v1/repos/demo/security/advisories/OXSA-2026-1042":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"oxsa_id":  "OXSA-2026-1042",
				"state":    "under_review",
				"severity": "critical",
			})

		case m == "POST" && p == "/api/v1/repos/demo/security/advisories/OXSA-2026-1042/publish":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"oxsa_id":      "OXSA-2026-1042",
				"state":        "published",
				"is_private":   false,
				"published_at": "2026-11-29T00:10:00Z",
			})

		case m == "GET" && p == "/api/v1/repos/demo/security/pvr":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"repo_name": "demo",
				"enabled":   true,
			})

		case m == "PUT" && p == "/api/v1/repos/demo/security/pvr":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"repo_name": "demo",
				"enabled":   false,
			})

		default:
			http.NotFound(w, r)
		}
	}))
	defer ts.Close()

	client := &APIClient{BaseURL: ts.URL, Token: "test-token", HTTPClient: ts.Client()}

	// 1. List
	if err := handleAdvisoryCLI(client, []string{"list", "demo"}); err != nil {
		t.Fatalf("advisory list failed: %v", err)
	}

	// 2. Report
	if err := handleAdvisoryCLI(client, []string{"report", "demo", "--title=New Report", "--description=POC payload", "--severity=high"}); err != nil {
		t.Fatalf("advisory report failed: %v", err)
	}

	// 3. View
	if err := handleAdvisoryCLI(client, []string{"view", "demo", "OXSA-2026-1042"}); err != nil {
		t.Fatalf("advisory view failed: %v", err)
	}

	// 4. Comment
	if err := handleAdvisoryCLI(client, []string{"comment", "demo", "OXSA-2026-1042", "Patch branch ready."}); err != nil {
		t.Fatalf("advisory comment failed: %v", err)
	}

	// 5. Update
	if err := handleAdvisoryCLI(client, []string{"update", "demo", "OXSA-2026-1042", "--state=under_review"}); err != nil {
		t.Fatalf("advisory update failed: %v", err)
	}

	// 6. Publish
	if err := handleAdvisoryCLI(client, []string{"publish", "demo", "OXSA-2026-1042"}); err != nil {
		t.Fatalf("advisory publish failed: %v", err)
	}

	// 7. PVR status and update
	if err := handleAdvisoryCLI(client, []string{"pvr", "demo"}); err != nil {
		t.Fatalf("advisory pvr get failed: %v", err)
	}
	if err := handleAdvisoryCLI(client, []string{"pvr", "demo", "--disable"}); err != nil {
		t.Fatalf("advisory pvr disable failed: %v", err)
	}
}
