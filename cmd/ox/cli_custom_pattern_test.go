package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestOXCLICustomPatternCommands(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		p := r.URL.Path
		m := r.Method

		switch {
		case m == "GET" && p == "/api/v1/repos/demo/security/custom-patterns":
			_ = json.NewEncoder(w).Encode([]map[string]interface{}{
				{
					"id":            "pat-1",
					"name":          "Vault API Token",
					"enforcement":   "push-protection",
					"match_count":   5,
					"blocked_count": 2,
				},
			})

		case m == "POST" && p == "/api/v1/repos/demo/security/custom-patterns":
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"id":          "pat-999",
				"name":        "Test Pattern",
				"enforcement": "dry-run",
			})

		case m == "POST" && p == "/api/v1/repos/_any/security/custom-patterns/test":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"matched":     true,
				"match_count": 1,
				"matches":     []string{"OX_KEY_123456789012"},
			})

		case m == "PUT" && p == "/api/v1/repos/demo/security/custom-patterns/pat-1":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"id":          "pat-1",
				"enforcement": "push-protection",
			})

		case m == "DELETE" && p == "/api/v1/repos/demo/security/custom-patterns/pat-1":
			_ = json.NewEncoder(w).Encode(map[string]string{"status": "deleted"})

		default:
			http.NotFound(w, r)
		}
	}))
	defer ts.Close()

	client := &APIClient{BaseURL: ts.URL, Token: "test-token", HTTPClient: ts.Client()}

	// 1. List
	if err := handleSecretPatternCLI(client, []string{"list", "demo"}); err != nil {
		t.Fatalf("pattern list failed: %v", err)
	}

	// 2. Create
	if err := handleSecretPatternCLI(client, []string{"create", "demo", "Vault API Token", `VAULT_[0-9A-Z]{10}`, "--enforcement=push-protection"}); err != nil {
		t.Fatalf("pattern create failed: %v", err)
	}

	// 3. Test
	if err := handleSecretPatternCLI(client, []string{"test", `OX_KEY_[0-9]{12}`, `--sample="my key is OX_KEY_123456789012"`}); err != nil {
		t.Fatalf("pattern test failed: %v", err)
	}

	// 4. Update
	if err := handleSecretPatternCLI(client, []string{"update", "demo", "pat-1", "--enforcement=push-protection"}); err != nil {
		t.Fatalf("pattern update failed: %v", err)
	}

	// 5. Delete
	if err := handleSecretPatternCLI(client, []string{"delete", "demo", "pat-1"}); err != nil {
		t.Fatalf("pattern delete failed: %v", err)
	}
}
