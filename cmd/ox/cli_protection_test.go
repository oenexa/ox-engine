package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestOXCLIPushProtectionCommands(t *testing.T) {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/v1/repos/{name}/security/push-protection", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(PushProtectionRuleResponse{
			RepoName:             r.PathValue("name"),
			Enabled:              true,
			BlockOnDetection:     true,
			AllowedBypassRoles:   []string{"admin", "security_officer"},
			RevocationWebhookURL: "https://vault.oenexa.com/v1/sys/revoke",
		})
	})

	mux.HandleFunc("POST /api/v1/repos/{name}/security/push-protection/bypass", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]string{
			"token":      "ox-bypass-1234567890abcdef",
			"reason":     "used_in_tests",
			"expires_in": "15m",
		})
	})

	mux.HandleFunc("GET /api/v1/repos/{name}/security/secret-incidents", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode([]SecretIncidentResponse{
			{
				ID:                   "inc-1",
				RepoName:             r.PathValue("name"),
				CommitSHA:            "c1001",
				FilePath:             "main.go",
				SecretType:           "aws_access_key",
				Fingerprint:          "abc1234",
				Bypassed:             true,
				RevocationDispatched: true,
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

	// 1. ox security push-protection rules
	if err := handlePushProtectionCLI(client, []string{"rules", "ox-core"}); err != nil {
		t.Fatalf("handlePushProtectionCLI rules failed: %v", err)
	}

	// 2. ox security push-protection bypass
	if err := handlePushProtectionCLI(client, []string{"bypass", "ox-core", "--reason=used_in_tests"}); err != nil {
		t.Fatalf("handlePushProtectionCLI bypass failed: %v", err)
	}

	// 3. ox security incidents
	if err := handleSecretIncidentsCLI(client, []string{"ox-core"}); err != nil {
		t.Fatalf("handleSecretIncidentsCLI failed: %v", err)
	}
}
