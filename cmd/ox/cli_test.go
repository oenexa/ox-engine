package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestOXCLICommandsAgainstAPI(t *testing.T) {
	// Mock live OX API server
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/v1/repos", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode([]map[string]interface{}{
			{"name": "ox-core", "visibility": "public", "description": "Core engine"},
			{"name": "ox-vault", "visibility": "private", "description": "Vault service"},
		})
	})

	mux.HandleFunc("POST /api/v1/repos", func(w http.ResponseWriter, r *http.Request) {
		var req map[string]interface{}
		_ = json.NewDecoder(r.Body).Decode(&req)
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"id":              "repo-123",
			"name":            req["name"],
			"visibility":      req["visibility"],
			"clone_url_http":  "http://127.0.0.1:8080/git/test.git",
		})
	})

	mux.HandleFunc("POST /api/v1/repos/import", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"status": "imported"})
	})

	mux.HandleFunc("POST /api/v1/repos/{name}/mirror/sync", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"status": "SYNCED"})
	})

	mux.HandleFunc("GET /api/v1/repos/{name}/collaborators", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode([]map[string]interface{}{{"user_id": "alice", "permission": "write", "created_at": "2026-11-28"}})
	})
	mux.HandleFunc("PUT /api/v1/repos/{name}/collaborators/{user}", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "added"})
	})
	mux.HandleFunc("DELETE /api/v1/repos/{name}/collaborators/{user}", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "removed"})
	})
	mux.HandleFunc("GET /api/v1/repos/{name}/info/lfs/objects", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode([]map[string]interface{}{{"oid": "abc123456789", "size_bytes": 1024}})
	})
	mux.HandleFunc("GET /api/v1/repos/{name}/storage", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"total_bytes": 1048576, "lfs_bytes": 524288, "max_storage_mb": 1024, "percent_used": "0.10%"})
	})

	mux.HandleFunc("GET /api/v1/repos/{name}", func(w http.ResponseWriter, r *http.Request) {
		name := r.PathValue("name")
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"name":           name,
			"visibility":     "public",
			"description":    "Test repo description",
			"default_branch": "main",
		})
	})

	mux.HandleFunc("GET /api/v1/repos/{name}/pulls", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode([]map[string]interface{}{
			{
				"number":        1,
				"title":         "Banking Webhooks Integration",
				"state":         "open",
				"creator":       "ox-lead",
				"source_branch": "feat/webhooks",
				"target_branch": "main",
				"description":   "Parity M13 PR",
			},
		})
	})

	mux.HandleFunc("POST /api/v1/repos/{name}/pulls", func(w http.ResponseWriter, r *http.Request) {
		var req map[string]interface{}
		_ = json.NewDecoder(r.Body).Decode(&req)
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"number": 2,
			"title":  req["title"],
			"state":  "open",
		})
	})

	mux.HandleFunc("GET /api/v1/repos/{name}/actions", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode([]map[string]interface{}{
			{
				"id":         "run-456",
				"status":     "success",
				"branch":     "main",
				"commit_sha": "d7ab410",
			},
		})
	})

	mux.HandleFunc("GET /api/v1/actions", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode([]map[string]interface{}{
			{
				"id":         "run-456",
				"repo_name":  "ox-core",
				"status":     "success",
				"branch":     "main",
				"commit_sha": "d7ab410",
				"stages": []map[string]interface{}{
					{"name": "build", "status": "success", "duration": "1.2s"},
					{"name": "security", "status": "success", "duration": "0.8s"},
				},
			},
		})
	})

	mux.HandleFunc("GET /api/v1/repos/{name}/hooks", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode([]map[string]interface{}{
			{
				"id":     "hook-789",
				"url":    "https://events.oenexa.com/sink",
				"events": []string{"push"},
				"active": true,
			},
		})
	})

	mux.HandleFunc("POST /api/v1/repos/{name}/hooks", func(w http.ResponseWriter, r *http.Request) {
		var req map[string]interface{}
		_ = json.NewDecoder(r.Body).Decode(&req)
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"id":     "hook-999",
			"url":    req["url"],
			"events": req["events"],
			"active": true,
		})
	})

	mux.HandleFunc("GET /api/v1/repos/{name}/wiki/pages", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode([]map[string]interface{}{
			{"slug": "home", "title": "Home", "author": "alice"},
		})
	})

	mux.HandleFunc("GET /api/v1/repos/{name}/wiki/pages/{slug}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"slug":       "home",
			"title":      "Home",
			"author":     "alice",
			"commit_sha": "abc1234",
			"content":    "# Welcome to Home",
		})
	})

	mux.HandleFunc("GET /api/v1/snippets", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode([]map[string]interface{}{
			{"id": "snip-101", "visibility": "public", "description": "Quick sort helper"},
		})
	})

	mux.HandleFunc("GET /api/v1/snippets/{id}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"id":          "snip-101",
			"visibility":  "public",
			"description": "Quick sort helper",
			"files": []map[string]interface{}{
				{"filename": "sort.go", "size_bytes": 128},
			},
		})
	})

	mux.HandleFunc("GET /api/v1/admin/feature-flags", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode([]map[string]interface{}{
			{"key": "fast_merge", "enabled": true, "percentage": 100, "description": "Fast merge queue"},
		})
	})

	mux.HandleFunc("PUT /api/v1/admin/feature-flags/{key}", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{"status": "updated"})
	})

	mux.HandleFunc("GET /api/v1/admin/audit-logs", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode([]map[string]interface{}{
			{"created_at": "2026-11-28T01:00:00Z", "actor_id": "admin-1", "action": "repo.create", "target_type": "repo", "target_id": "ox-core"},
		})
	})

	mux.HandleFunc("GET /api/v1/admin/quotas/{scope_type}/{scope_id}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"scope_type": r.PathValue("scope_type"), "scope_id": r.PathValue("scope_id"),
			"max_repos": 100, "max_storage_mb": 10240, "max_runners": 10,
		})
	})

	mux.HandleFunc("POST /api/v1/admin/maintenance/backup-drill", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"backup_id": "bkp-test-1", "integrity_hash": "a1b2c3d4e5f60718", "verified": true, "total_repos": 5, "total_logs": 20,
		})
	})

	mux.HandleFunc("POST /api/v1/repos/{name}/assistant/review", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"advisory_notice": "AI code review is advisory only. Autonomous approvals and merges are strictly prohibited by governance policy.",
			"suggestions": []map[string]interface{}{
				{"file_path": "main.go", "line_number": 10, "suggestion_type": "SECURITY", "content": "[AI Advisory] Hardcoded credential"},
			},
		})
	})

	mux.HandleFunc("POST /api/v1/repos/{name}/assistant/explain", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"explanation": "[AI Advisory] Code complies with Law 7.", "law7_lines": 15, "law7_compliant": true,
		})
	})

	mux.HandleFunc("POST /api/v1/repos/{name}/assistant/suggest", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"id": "sug-101", "content": "[AI Advisory] Check error return",
		})
	})

	mux.HandleFunc("GET /api/v1/repos/{name}/assistant/suggestions", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode([]map[string]interface{}{
			{"id": "sug-101", "file_path": "main.go", "line_number": 10, "suggestion_type": "CODE_REVIEW", "content": "[AI Advisory] Check error return"},
		})
	})

	ts := httptest.NewServer(mux)
	defer ts.Close()

	client := &APIClient{
		BaseURL:    ts.URL,
		Token:      "test-cli-pat-token",
		HTTPClient: ts.Client(),
	}

	// 1. Repo CLI tests
	if err := handleRepoCLI(client, []string{"list"}); err != nil {
		t.Fatalf("ox repo list failed: %v", err)
	}
	if err := handleRepoCLI(client, []string{"create", "new-service", "--private", "--desc=Banking vault service"}); err != nil {
		t.Fatalf("ox repo create failed: %v", err)
	}
	if err := handleRepoCLI(client, []string{"view", "new-service"}); err != nil {
		t.Fatalf("ox repo view failed: %v", err)
	}
	if err := handleRepoCLI(client, []string{"import", "imported-repo", "https://github.com/oenexa/core.git", "--mirror"}); err != nil {
		t.Fatalf("ox repo import failed: %v", err)
	}
	if err := handleRepoCLI(client, []string{"mirror-sync", "imported-repo"}); err != nil {
		t.Fatalf("ox repo mirror-sync failed: %v", err)
	}
	if err := handleRepoCLI(client, []string{"collaborator", "list", "imported-repo"}); err != nil {
		t.Fatalf("ox repo collaborator list failed: %v", err)
	}
	if err := handleRepoCLI(client, []string{"collaborator", "add", "imported-repo", "bob", "--perm=admin"}); err != nil {
		t.Fatalf("ox repo collaborator add failed: %v", err)
	}
	if err := handleRepoCLI(client, []string{"collaborator", "remove", "imported-repo", "bob"}); err != nil {
		t.Fatalf("ox repo collaborator remove failed: %v", err)
	}
	if err := handleRepoCLI(client, []string{"lfs", "list", "imported-repo"}); err != nil {
		t.Fatalf("ox repo lfs list failed: %v", err)
	}
	if err := handleRepoCLI(client, []string{"storage", "imported-repo"}); err != nil {
		t.Fatalf("ox repo storage failed: %v", err)
	}

	// 2. PR CLI tests
	if err := handlePRCLI(client, []string{"list", "ox-core"}); err != nil {
		t.Fatalf("ox pr list failed: %v", err)
	}
	if err := handlePRCLI(client, []string{"create", "ox-core", "--title=Add M13 CLI", "--head=feat/cli", "--base=main", "--body=Closes issue #1"}); err != nil {
		t.Fatalf("ox pr create failed: %v", err)
	}
	if err := handlePRCLI(client, []string{"view", "ox-core", "1"}); err != nil {
		t.Fatalf("ox pr view failed: %v", err)
	}

	// 3. Run CLI tests
	if err := handleRunCLI(client, []string{"list", "ox-core"}); err != nil {
		t.Fatalf("ox run list failed: %v", err)
	}
	if err := handleRunCLI(client, []string{"view", "run-456"}); err != nil {
		t.Fatalf("ox run view failed: %v", err)
	}

	// 4. Hook CLI tests
	if err := handleHookCLI(client, []string{"list", "ox-core"}); err != nil {
		t.Fatalf("ox hook list failed: %v", err)
	}
	if err := handleHookCLI(client, []string{"create", "ox-core", "--url=https://ci.oenexa.com/hook", "--events=push,pr", "--secret=super-secret"}); err != nil {
		t.Fatalf("ox hook create failed: %v", err)
	}

	// 5. Wiki CLI tests
	if err := handleWikiCLI(client, []string{"list", "ox-core"}); err != nil {
		t.Fatalf("ox wiki list failed: %v", err)
	}
	if err := handleWikiCLI(client, []string{"view", "ox-core", "home"}); err != nil {
		t.Fatalf("ox wiki view failed: %v", err)
	}

	// 6. Snippet CLI tests
	if err := handleSnippetCLI(client, []string{"list"}); err != nil {
		t.Fatalf("ox snippet list failed: %v", err)
	}
	if err := handleSnippetCLI(client, []string{"view", "snip-101"}); err != nil {
		t.Fatalf("ox snippet view failed: %v", err)
	}

	// 7. Admin CLI tests
	if err := handleAdminCLI(client, []string{"flag", "list"}); err != nil {
		t.Fatalf("ox admin flag list failed: %v", err)
	}
	if err := handleAdminCLI(client, []string{"flag", "set", "fast_merge", "--enabled=true", "--pct=100"}); err != nil {
		t.Fatalf("ox admin flag set failed: %v", err)
	}
	if err := handleAdminCLI(client, []string{"audit"}); err != nil {
		t.Fatalf("ox admin audit failed: %v", err)
	}
	if err := handleAdminCLI(client, []string{"quota", "get", "org", "fintech"}); err != nil {
		t.Fatalf("ox admin quota get failed: %v", err)
	}
	if err := handleAdminCLI(client, []string{"backup"}); err != nil {
		t.Fatalf("ox admin backup failed: %v", err)
	}

	// 8. Assistant CLI tests
	if err := handleAssistantCLI(client, []string{"review", "ox-core", "1"}); err != nil {
		t.Fatalf("ox assistant review failed: %v", err)
	}
	if err := handleAssistantCLI(client, []string{"explain", "ox-core", "package main\nfunc main() {}"}); err != nil {
		t.Fatalf("ox assistant explain failed: %v", err)
	}
	if err := handleAssistantCLI(client, []string{"suggest", "ox-core", "main.go", "--line=10", "--type=SECURITY", "--content=Audit check"}); err != nil {
		t.Fatalf("ox assistant suggest failed: %v", err)
	}
	if err := handleAssistantCLI(client, []string{"list", "ox-core"}); err != nil {
		t.Fatalf("ox assistant list failed: %v", err)
	}
}
