package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

type ipAllowListEntry struct {
	ID        string `json:"id"`
	OrgID     string `json:"org_id"`
	CIDRBlock string `json:"cidr_block"`
	Name      string `json:"name"`
	IsActive  bool   `json:"is_active"`
	CreatedAt string `json:"created_at"`
}

type ipAllowListSettings struct {
	OrgID              string `json:"org_id"`
	Enabled            bool   `json:"enabled"`
	AllowInstalledApps bool   `json:"allow_installed_apps"`
}

type ipEvaluationResult struct {
	Allowed     bool   `json:"allowed"`
	ClientIP    string `json:"client_ip"`
	MatchedCIDR string `json:"matched_cidr,omitempty"`
	Reason      string `json:"reason"`
}

func handleOrgCLI(client *APIClient, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: ox org <ip-allow-list|list|members> [args]")
	}
	sub := args[0]
	switch sub {
	case "ip-allow-list", "ip":
		return handleIPAllowListCLI(client, args[1:])
	case "scim":
		return handleSCIMCLI(client, args[1:])
	case "audit-stream", "stream":
		return handleAuditStreamCLI(client, args[1:])
	case "saml", "sso":
		return handleSAMLCLI(client, args[1:])
	default:
		return fmt.Errorf("unknown org sub-command: %s", sub)
	}
}

func handleIPAllowListCLI(client *APIClient, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: ox org ip-allow-list <list|add|remove|enable|disable|check> <org-slug> [args]")
	}
	action := args[0]
	switch action {
	case "list":
		if len(args) < 2 {
			return fmt.Errorf("usage: ox org ip-allow-list list <org-slug>")
		}
		slug := args[1]
		_, stBody, err := client.Request("GET", fmt.Sprintf("/api/v1/orgs/%s/ip-allow-list/settings", slug), nil)
		if err != nil {
			return err
		}
		var st ipAllowListSettings
		_ = json.Unmarshal(stBody, &st)

		_, entriesBody, err := client.Request("GET", fmt.Sprintf("/api/v1/orgs/%s/ip-allow-list", slug), nil)
		if err != nil {
			return err
		}
		var entries []ipAllowListEntry
		_ = json.Unmarshal(entriesBody, &entries)

		enforcement := "DISABLED (Permissive Mode)"
		if st.Enabled {
			enforcement = "ENABLED (Strict Zero-Trust)"
		}
		fmt.Printf("Organization: %s • IP Allow List: %s\n", slug, enforcement)
		fmt.Printf("%-24s %-20s %-8s %-25s\n", "ID", "CIDR_BLOCK", "ACTIVE", "NAME")
		fmt.Println(strings.Repeat("─", 80))
		for _, e := range entries {
			fmt.Printf("%-24s %-20s %-8v %-25s\n", e.ID, e.CIDRBlock, e.IsActive, e.Name)
		}
		return nil

	case "add":
		if len(args) < 3 {
			return fmt.Errorf("usage: ox org ip-allow-list add <org-slug> <cidr-block> [--name=\"...\"]")
		}
		slug := args[1]
		cidr := args[2]
		name := cidr
		for _, a := range args[3:] {
			if strings.HasPrefix(a, "--name=") {
				name = strings.TrimPrefix(a, "--name=")
			}
		}
		payload := map[string]string{
			"cidr_block": cidr,
			"name":       name,
		}
		_, body, err := client.Request("POST", fmt.Sprintf("/api/v1/orgs/%s/ip-allow-list", slug), payload)
		if err != nil {
			return err
		}
		var res ipAllowListEntry
		_ = json.Unmarshal(body, &res)
		fmt.Printf("✓ Added CIDR block '%s' (%s) to %s allow list\n", res.CIDRBlock, res.Name, slug)
		return nil

	case "remove":
		if len(args) < 3 {
			return fmt.Errorf("usage: ox org ip-allow-list remove <org-slug> <entry-id>")
		}
		slug := args[1]
		id := args[2]
		_, _, err := client.Request("DELETE", fmt.Sprintf("/api/v1/orgs/%s/ip-allow-list/%s", slug, id), nil)
		if err != nil {
			return err
		}
		fmt.Printf("✓ Removed entry '%s' from %s allow list\n", id, slug)
		return nil

	case "enable":
		if len(args) < 2 {
			return fmt.Errorf("usage: ox org ip-allow-list enable <org-slug>")
		}
		slug := args[1]
		payload := map[string]interface{}{"enabled": true, "allow_installed_apps": true}
		_, _, err := client.Request("PUT", fmt.Sprintf("/api/v1/orgs/%s/ip-allow-list/settings", slug), payload)
		if err != nil {
			return err
		}
		fmt.Printf("✓ Enabled strict IP allow list enforcement for %s\n", slug)
		return nil

	case "disable":
		if len(args) < 2 {
			return fmt.Errorf("usage: ox org ip-allow-list disable <org-slug>")
		}
		slug := args[1]
		payload := map[string]interface{}{"enabled": false, "allow_installed_apps": true}
		_, _, err := client.Request("PUT", fmt.Sprintf("/api/v1/orgs/%s/ip-allow-list/settings", slug), payload)
		if err != nil {
			return err
		}
		fmt.Printf("✓ Disabled IP allow list enforcement for %s\n", slug)
		return nil

	case "check":
		if len(args) < 3 {
			return fmt.Errorf("usage: ox org ip-allow-list check <org-slug> <client-ip>")
		}
		slug := args[1]
		ip := args[2]
		payload := map[string]string{"client_ip": ip}
		_, body, err := client.Request("POST", fmt.Sprintf("/api/v1/orgs/%s/ip-allow-list/evaluate", slug), payload)
		if err != nil {
			return err
		}
		var eval ipEvaluationResult
		_ = json.Unmarshal(body, &eval)
		verdict := "❌ DENIED"
		if eval.Allowed {
			verdict = "✓ ALLOWED"
		}
		fmt.Printf("%s for IP %s on org %s (%s)\n", verdict, eval.ClientIP, slug, eval.Reason)
		return nil

	default:
		return fmt.Errorf("unknown ip-allow-list action: %s", action)
	}
}
