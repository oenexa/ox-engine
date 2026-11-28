package main

import (
	"encoding/json"
	"fmt"
)

type HSMStatusResponse struct {
	Engine      string `json:"engine"`
	Status      string `json:"status"`
	FIPSLevel   string `json:"fips_level"`
	ActiveSlot  int    `json:"active_slot"`
	KeyID       string `json:"key_id"`
	Fingerprint string `json:"fingerprint"`
	Algorithm   string `json:"algorithm"`
	PublicCert  string `json:"public_cert"`
}

type CommitSigResponse struct {
	RepoName        string `json:"repo_name"`
	CommitSHA       string `json:"commit_sha"`
	SignatureStatus string `json:"signature_status"`
	SignerIdentity  string `json:"signer_identity"`
	KeyID           string `json:"key_id"`
	Fingerprint     string `json:"fingerprint"`
	Algorithm       string `json:"algorithm"`
	FIPSCompliant   bool   `json:"fips_compliant"`
	RawSignature    string `json:"raw_signature"`
}

func handleSecurityHSMCLI(client *APIClient, args []string) error {
	if len(args) == 0 || args[0] == "status" {
		code, body, err := client.Request("GET", "/api/v1/security/hsm/status", nil)
		if err != nil {
			return err
		}
		if code != 200 {
			return fmt.Errorf("hsm status error %d: %s", code, string(body))
		}
		var st HSMStatusResponse
		_ = json.Unmarshal(body, &st)
		fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
		fmt.Printf("HSM ENGINE:          %s\n", st.Engine)
		fmt.Printf("STATUS:              %s\n", st.Status)
		fmt.Printf("FIPS COMPLIANCE:     %s\n", st.FIPSLevel)
		fmt.Printf("ACTIVE SLOT:         Slot #%d\n", st.ActiveSlot)
		fmt.Printf("ACTIVE KEY ID:       %s\n", st.KeyID)
		fmt.Printf("KEY FINGERPRINT:     %s\n", st.Fingerprint)
		fmt.Printf("ALGORITHM:           %s\n", st.Algorithm)
		fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
		return nil
	}
	return fmt.Errorf("unknown security hsm subcommand: %s (supported: status)", args[0])
}

func handleRepoCommitCLI(client *APIClient, args []string) error {
	if len(args) < 2 {
		return fmt.Errorf("usage: ox repo commit <verify|sign> <repo> <sha>")
	}
	action := args[0]
	repo := args[1]
	if len(args) < 3 {
		return fmt.Errorf("usage: ox repo commit %s <repo> <sha>", action)
	}
	sha := args[2]

	switch action {
	case "verify":
		code, body, err := client.Request("GET", fmt.Sprintf("/api/v1/repos/%s/commits/%s/signature", repo, sha), nil)
		if err != nil {
			return err
		}
		if code != 200 {
			return fmt.Errorf("verify error %d: %s", code, string(body))
		}
		var sig CommitSigResponse
		_ = json.Unmarshal(body, &sig)
		statusBadge := "🛡️ [UNVERIFIED]"
		if sig.SignatureStatus == "verified" {
			statusBadge = "✅ [VERIFIED]"
		} else if sig.SignatureStatus == "bad_signature" {
			statusBadge = "❌ [BAD SIGNATURE / TAMPERED]"
		}

		fmt.Printf("%s Commit %s in %s\n", statusBadge, sha, repo)
		fmt.Printf(" • Status:         %s\n", sig.SignatureStatus)
		fmt.Printf(" • Signer:         %s\n", sig.SignerIdentity)
		fmt.Printf(" • Key ID:         %s\n", sig.KeyID)
		fmt.Printf(" • Fingerprint:    %s\n", sig.Fingerprint)
		fmt.Printf(" • Algorithm:      %s\n", sig.Algorithm)
		fmt.Printf(" • FIPS 140-3:     %v\n", sig.FIPSCompliant)
		return nil

	case "sign":
		code, body, err := client.Request("POST", fmt.Sprintf("/api/v1/repos/%s/commits/%s/sign", repo, sha), map[string]string{
			"payload": fmt.Sprintf("commit %s in %s", sha, repo),
		})
		if err != nil {
			return err
		}
		if code != 201 {
			return fmt.Errorf("sign commit error %d: %s", code, string(body))
		}
		var sig CommitSigResponse
		_ = json.Unmarshal(body, &sig)
		fmt.Printf("✅ Signed commit %s in %s via Platform HSM\n", sha, repo)
		fmt.Printf(" • Key ID:      %s\n", sig.KeyID)
		fmt.Printf(" • Fingerprint: %s\n", sig.Fingerprint)
		fmt.Printf(" • FIPS Mode:   %s (%v)\n", "FIPS-140-3-Level-3", sig.FIPSCompliant)
		return nil

	default:
		return fmt.Errorf("unknown commit subcommand: %s (supported: verify, sign)", action)
	}
}
