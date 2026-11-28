package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestOXCLIHSMAndCommitCommands(t *testing.T) {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/v1/security/hsm/status", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(HSMStatusResponse{
			Engine:      "OX-FIPS140-3-PKCS11-Engine",
			Status:      "ACTIVE",
			FIPSLevel:   "FIPS-140-3-Level-3",
			ActiveSlot:  1,
			KeyID:       "ox-hsm-test-key-01",
			Fingerprint: "a1b2c3d4e5f67890",
			Algorithm:   "ECDSA-P256-SHA256",
		})
	})

	mux.HandleFunc("GET /api/v1/repos/{name}/commits/{sha}/signature", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(CommitSigResponse{
			RepoName:        r.PathValue("name"),
			CommitSHA:       r.PathValue("sha"),
			SignatureStatus: "verified",
			SignerIdentity:  "ox-platform <security@oenexa.com>",
			KeyID:           "ox-hsm-test-key-01",
			Fingerprint:     "a1b2c3d4e5f67890",
			Algorithm:       "ECDSA-P256-SHA256",
			FIPSCompliant:   true,
		})
	})

	mux.HandleFunc("POST /api/v1/repos/{name}/commits/{sha}/sign", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(CommitSigResponse{
			RepoName:        r.PathValue("name"),
			CommitSHA:       r.PathValue("sha"),
			SignatureStatus: "verified",
			SignerIdentity:  "ox-platform <security@oenexa.com>",
			KeyID:           "ox-hsm-test-key-01",
			Fingerprint:     "a1b2c3d4e5f67890",
			Algorithm:       "ECDSA-P256-SHA256",
			FIPSCompliant:   true,
		})
	})

	ts := httptest.NewServer(mux)
	defer ts.Close()

	client := &APIClient{
		BaseURL:    ts.URL,
		Token:      "test-token",
		HTTPClient: ts.Client(),
	}

	// 1. ox security hsm status
	if err := handleSecurityHSMCLI(client, []string{"status"}); err != nil {
		t.Fatalf("handleSecurityHSMCLI failed: %v", err)
	}

	// 2. ox repo commit verify
	if err := handleRepoCommitCLI(client, []string{"verify", "ox-core", "c100100200"}); err != nil {
		t.Fatalf("handleRepoCommitCLI verify failed: %v", err)
	}

	// 3. ox repo commit sign
	if err := handleRepoCommitCLI(client, []string{"sign", "ox-core", "c100100200"}); err != nil {
		t.Fatalf("handleRepoCommitCLI sign failed: %v", err)
	}
}
