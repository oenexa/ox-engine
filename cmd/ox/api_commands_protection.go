package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

type PushProtectionRuleResponse struct {
	RepoName             string   `json:"repo_name"`
	Enabled              bool     `json:"enabled"`
	BlockOnDetection     bool     `json:"block_on_detection"`
	AllowedBypassRoles   []string `json:"allowed_bypass_roles"`
	RevocationWebhookURL string   `json:"revocation_webhook_url"`
}

type SecretIncidentResponse struct {
	ID                   string `json:"id"`
	RepoName             string `json:"repo_name"`
	CommitSHA            string `json:"commit_sha"`
	FilePath             string `json:"file_path"`
	SecretType           string `json:"secret_type"`
	Fingerprint          string `json:"fingerprint"`
	Bypassed             bool   `json:"bypassed"`
	BypassReason         string `json:"bypass_reason"`
	RevocationDispatched bool   `json:"revocation_dispatched"`
	CreatedAt            string `json:"created_at"`
}

func handlePushProtectionCLI(client *APIClient, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: ox security push-protection <rules|bypass> <repo> [flags]")
	}
	action := args[0]
	if len(args) < 2 {
		return fmt.Errorf("usage: ox security push-protection %s <repo> [flags]", action)
	}
	repo := args[1]

	switch action {
	case "rules":
		code, body, err := client.Request("GET", fmt.Sprintf("/api/v1/repos/%s/security/push-protection", repo), nil)
		if err != nil {
			return err
		}
		if code != 200 {
			return fmt.Errorf("fetch rules error %d: %s", code, string(body))
		}
		var r PushProtectionRuleResponse
		_ = json.Unmarshal(body, &r)
		fmt.Printf("Push Protection for %s:\n", repo)
		fmt.Printf(" • Enabled:              %v\n", r.Enabled)
		fmt.Printf(" • Block on Detection:   %v\n", r.BlockOnDetection)
		fmt.Printf(" • Allowed Bypass Roles: %v\n", r.AllowedBypassRoles)
		fmt.Printf(" • Revocation Webhook:   %s\n", r.RevocationWebhookURL)
		return nil

	case "bypass":
		reason := "developer_authorized_bypass"
		for _, a := range args[2:] {
			if strings.HasPrefix(a, "--reason=") {
				reason = strings.TrimPrefix(a, "--reason=")
			}
		}
		payload := map[string]string{"reason": reason}
		code, body, err := client.Request("POST", fmt.Sprintf("/api/v1/repos/%s/security/push-protection/bypass", repo), payload)
		if err != nil {
			return err
		}
		if code != 201 {
			return fmt.Errorf("bypass token error %d: %s", code, string(body))
		}
		var out struct {
			Token     string `json:"token"`
			ExpiresIn string `json:"expires_in"`
		}
		_ = json.Unmarshal(body, &out)
		fmt.Printf("✅ Generated Single-Use Push Bypass Token for %s\n", repo)
		fmt.Printf(" • Token:      %s\n", out.Token)
		fmt.Printf(" • Reason:     %s\n", reason)
		fmt.Printf(" • Expires In: %s\n", out.ExpiresIn)
		return nil

	default:
		return fmt.Errorf("unknown push-protection action: %s (choose rules, bypass)", action)
	}
}

func handleSecretIncidentsCLI(client *APIClient, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: ox security incidents <repo>")
	}
	repo := args[0]
	code, body, err := client.Request("GET", fmt.Sprintf("/api/v1/repos/%s/security/secret-incidents", repo), nil)
	if err != nil {
		return err
	}
	if code != 200 {
		return fmt.Errorf("list incidents error %d: %s", code, string(body))
	}
	var list []SecretIncidentResponse
	_ = json.Unmarshal(body, &list)

	fmt.Printf("%-20s %-16s %-16s %-10s %-12s\n", "FILE", "TYPE", "FINGERPRINT", "BYPASSED", "REVOKED")
	fmt.Println(strings.Repeat("─", 80))
	for _, inc := range list {
		fmt.Printf("%-20s %-16s %-16s %-10v %-12v\n",
			inc.FilePath, inc.SecretType, inc.Fingerprint, inc.Bypassed, inc.RevocationDispatched)
	}
	return nil
}
