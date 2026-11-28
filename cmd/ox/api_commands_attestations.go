package main

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func handleAttestationCLI(client *APIClient, args []string) error {
	if len(args) < 2 {
		return fmt.Errorf("usage: ox attestation <list|create|verify|view|delete> <repo> [flags]")
	}
	sub := args[0]
	repo := args[1]

	switch sub {
	case "list":
		digest := ""
		runID := ""
		for _, a := range args[2:] {
			if strings.HasPrefix(a, "--digest=") {
				digest = strings.TrimPrefix(a, "--digest=")
			} else if strings.HasPrefix(a, "--run-id=") {
				runID = strings.TrimPrefix(a, "--run-id=")
			}
		}
		path := fmt.Sprintf("/api/v1/repos/%s/attestations", repo)
		var q []string
		if digest != "" {
			q = append(q, "digest="+digest)
		}
		if runID != "" {
			q = append(q, "run_id="+runID)
		}
		if len(q) > 0 {
			path += "?" + strings.Join(q, "&")
		}

		_, body, err := client.Request("GET", path, nil)
		if err != nil {
			return err
		}
		var list []map[string]interface{}
		_ = json.Unmarshal(body, &list)
		fmt.Printf("%-36s %-24s %-16s %-20s\n", "ID", "SUBJECT", "DIGEST (PREFIX)", "SIGNER")
		fmt.Println(strings.Repeat("─", 100))
		for _, a := range list {
			id, _ := a["id"].(string)
			subj, _ := a["subject_name"].(string)
			d, _ := a["subject_digest_sha256"].(string)
			if len(d) > 16 {
				d = d[:16] + "..."
			}
			signer, _ := a["signer_identity"].(string)
			fmt.Printf("%-36s %-24s %-16s %-20s\n", id, subj, d, signer)
		}
		return nil

	case "view":
		if len(args) < 3 {
			return fmt.Errorf("usage: ox attestation view <repo> <id>")
		}
		id := args[2]
		_, body, err := client.Request("GET", fmt.Sprintf("/api/v1/repos/%s/attestations/%s", repo, id), nil)
		if err != nil {
			return err
		}
		fmt.Println(string(body))
		return nil

	case "create":
		filePath := ""
		runID := ""
		workflow := ".ox/workflows/release.yml"
		for _, a := range args[2:] {
			if strings.HasPrefix(a, "--file=") {
				filePath = strings.TrimPrefix(a, "--file=")
			} else if strings.HasPrefix(a, "--run-id=") {
				runID = strings.TrimPrefix(a, "--run-id=")
			} else if strings.HasPrefix(a, "--workflow=") {
				workflow = strings.TrimPrefix(a, "--workflow=")
			}
		}
		if filePath == "" {
			return fmt.Errorf("--file flag is required")
		}
		data, err := os.ReadFile(filePath)
		if err != nil {
			return fmt.Errorf("read artifact file: %w", err)
		}
		sum := sha256.Sum256(data)
		digestHex := hex.EncodeToString(sum[:])
		baseName := filepath.Base(filePath)

		// Pure Go generate ephemeral RSA key for signing
		priv, err := rsa.GenerateKey(rand.Reader, 2048)
		if err != nil {
			return err
		}
		pubASN1, _ := x509.MarshalPKIXPublicKey(&priv.PublicKey)
		pubPEM := string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: pubASN1}))

		stmtJSON, _ := json.Marshal(map[string]interface{}{
			"_type": "https://in-toto.io/Statement/v1",
			"subject": []map[string]interface{}{
				{"name": baseName, "digest": map[string]string{"sha256": digestHex}},
			},
			"predicateType": "https://slsa.dev/provenance/v1",
			"predicate": map[string]interface{}{
				"buildDefinition": map[string]interface{}{
					"buildType": "https://hub.oenexa.com/buildtypes/cli@v1",
					"externalParameters": map[string]interface{}{
						"repository": repo,
						"workflow":   workflow,
					},
				},
			},
		})

		pae := fmt.Sprintf("DSSEv1 28 application/vnd.in-toto+json %d %s", len(stmtJSON), string(stmtJSON))
		paeHash := sha256.Sum256([]byte(pae))
		opts := &rsa.PSSOptions{SaltLength: rsa.PSSSaltLengthEqualsHash, Hash: crypto.SHA256}
		sigBytes, _ := rsa.SignPSS(rand.Reader, priv, crypto.SHA256, paeHash[:], opts)

		pubReq := map[string]interface{}{
			"workflow_run_id":       runID,
			"subject_name":         baseName,
			"subject_digest_sha256": digestHex,
			"predicate_type":       "https://slsa.dev/provenance/v1",
			"attestation_bundle": map[string]interface{}{
				"payloadType": "application/vnd.in-toto+json",
				"payload":     base64.StdEncoding.EncodeToString(stmtJSON),
				"signatures": []map[string]string{
					{"keyid": "ox-cli-key-1", "sig": base64.StdEncoding.EncodeToString(sigBytes)},
				},
			},
			"signer_identity":    "ox-cli@oenexa.com",
			"signer_public_key":  pubPEM,
			"signature_algorithm": "rsa-pss-sha256",
		}

		_, body, err := client.Request("POST", fmt.Sprintf("/api/v1/repos/%s/attestations", repo), pubReq)
		if err != nil {
			return err
		}
		var created map[string]interface{}
		_ = json.Unmarshal(body, &created)
		fmt.Printf("✓ Published in-toto SLSA attestation %v for %s (sha256:%s)\n", created["id"], baseName, digestHex)
		return nil

	case "verify":
		filePath := ""
		expectedSigner := ""
		expectedWorkflow := ""
		for _, a := range args[2:] {
			if strings.HasPrefix(a, "--file=") {
				filePath = strings.TrimPrefix(a, "--file=")
			} else if strings.HasPrefix(a, "--signer=") {
				expectedSigner = strings.TrimPrefix(a, "--signer=")
			} else if strings.HasPrefix(a, "--workflow=") {
				expectedWorkflow = strings.TrimPrefix(a, "--workflow=")
			}
		}
		if filePath == "" {
			return fmt.Errorf("--file flag is required")
		}
		f, err := os.Open(filePath)
		if err != nil {
			return fmt.Errorf("open file: %w", err)
		}
		defer f.Close()

		h := sha256.New()
		if _, err := io.Copy(h, f); err != nil {
			return err
		}
		digestHex := hex.EncodeToString(h.Sum(nil))

		vReq := map[string]interface{}{
			"artifact_name":          filepath.Base(filePath),
			"artifact_digest_sha256": digestHex,
			"expected_signer":        expectedSigner,
			"expected_workflow":      expectedWorkflow,
		}

		_, body, err := client.Request("POST", fmt.Sprintf("/api/v1/repos/%s/attestations/verify", repo), vReq)
		if err != nil {
			return err
		}
		var vRes map[string]interface{}
		_ = json.Unmarshal(body, &vRes)

		verified, _ := vRes["verified"].(bool)
		reason, _ := vRes["reason"].(string)
		if verified {
			fmt.Printf("✓ Cryptographic attestation verified for %s (sha256:%s)\n", filepath.Base(filePath), digestHex)
			fmt.Printf("  Reason: %s\n", reason)
		} else {
			fmt.Printf("❌ Attestation verification FAILED for %s (sha256:%s)\n", filepath.Base(filePath), digestHex)
			fmt.Printf("  Reason: %s\n", reason)
		}
		return nil

	case "delete":
		if len(args) < 3 {
			return fmt.Errorf("usage: ox attestation delete <repo> <id>")
		}
		id := args[2]
		_, _, err := client.Request("DELETE", fmt.Sprintf("/api/v1/repos/%s/attestations/%s", repo, id), nil)
		if err != nil {
			return err
		}
		fmt.Printf("✓ Deleted attestation %s from %s\n", id, repo)
		return nil

	default:
		return fmt.Errorf("unknown attestation subcommand: %s (choose list, create, verify, view, delete)", sub)
	}
}
