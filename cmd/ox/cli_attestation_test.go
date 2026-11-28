package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestOXCLIAttestationCommands(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == "GET" && r.URL.Path == "/api/v1/repos/demo/attestations":
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode([]map[string]interface{}{
				{
					"id":                    "attest-1",
					"subject_name":          "release.tar.gz",
					"subject_digest_sha256": "abcdef1234567890abcdef1234567890abcdef1234567890abcdef1234567890",
					"signer_identity":       "signer@oenexa.com",
				},
			})

		case r.Method == "POST" && r.URL.Path == "/api/v1/repos/demo/attestations":
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"id":           "attest-123",
				"subject_name": "test-artifact.bin",
			})

		case r.Method == "POST" && r.URL.Path == "/api/v1/repos/demo/attestations/verify":
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"verified": true,
				"reason":   "signature and digest matched",
			})

		case r.Method == "DELETE" && r.URL.Path == "/api/v1/repos/demo/attestations/attest-1":
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]string{"status": "deleted"})

		default:
			http.NotFound(w, r)
		}
	}))
	defer ts.Close()

	client := &APIClient{
		BaseURL:    ts.URL,
		Token:      "test-token",
		HTTPClient: ts.Client(),
	}

	// 1. List
	if err := handleAttestationCLI(client, []string{"list", "demo"}); err != nil {
		t.Fatalf("attestation list failed: %v", err)
	}

	// 2. Create with dummy file
	tmpDir := t.TempDir()
	dummyFile := filepath.Join(tmpDir, "test-artifact.bin")
	_ = os.WriteFile(dummyFile, []byte("dummy-binary-bytes"), 0644)

	if err := handleAttestationCLI(client, []string{"create", "demo", "--file=" + dummyFile}); err != nil {
		t.Fatalf("attestation create failed: %v", err)
	}

	// 3. Verify
	if err := handleAttestationCLI(client, []string{"verify", "demo", "--file=" + dummyFile}); err != nil {
		t.Fatalf("attestation verify failed: %v", err)
	}

	// 4. Delete
	if err := handleAttestationCLI(client, []string{"delete", "demo", "attest-1"}); err != nil {
		t.Fatalf("attestation delete failed: %v", err)
	}
}

func TestArtifactHashing(t *testing.T) {
	data := []byte("sha256 test data")
	sum := sha256.Sum256(data)
	if hex.EncodeToString(sum[:]) == "" {
		t.Fatalf("empty hex digest")
	}
}
