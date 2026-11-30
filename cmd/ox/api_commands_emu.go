package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

func handleEMUCLI(client *APIClient, args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: ox emu <config|set-config|sync|users|view> <org> [args]")
	}
	sub := args[0]

	switch sub {
	case "config":
		if len(args) < 2 {
			return fmt.Errorf("usage: ox emu config <org>")
		}
		org := args[1]
		_, body, err := client.Request("GET", fmt.Sprintf("/api/v1/orgs/%s/emu", org), nil)
		if err != nil {
			return err
		}
		var cfg map[string]interface{}
		_ = json.Unmarshal(body, &cfg)
		enabled, _ := cfg["enabled"].(bool)
		domain, _ := cfg["managed_domain"].(string)
		suffix, _ := cfg["namespace_suffix"].(string)
		allowPersonal, _ := cfg["allow_personal_repos"].(bool)
		issuer, _ := cfg["oidc_issuer_url"].(string)
		mappings, _ := cfg["claim_mappings"].([]interface{})

		status := "DISABLED"
		if enabled {
			status = "ENABLED"
		}
		fmt.Printf("Enterprise Managed Users (EMU) for %s: %s\n", org, status)
		fmt.Printf("  Managed Domain:       %s\n", domain)
		fmt.Printf("  Namespace Suffix:     %s (e.g. user_%s)\n", suffix, suffix)
		fmt.Printf("  Allow Personal Repos: %v\n", allowPersonal)
		fmt.Printf("  OIDC Issuer URL:      %s\n", issuer)
		fmt.Printf("  Claim Mappings:       %d active rules\n", len(mappings))
		return nil

	case "set-config":
		if len(args) < 2 {
			return fmt.Errorf("usage: ox emu set-config <org> [--enable|--disable] [--domain=...] [--suffix=...] [--allow-personal-repos] [--issuer=...] [--client-id=...]")
		}
		org := args[1]
		enabled := true
		domain := ""
		suffix := ""
		allowPersonal := false
		issuer := ""
		clientID := ""

		for _, a := range args[2:] {
			if a == "--enable" {
				enabled = true
			} else if a == "--disable" {
				enabled = false
			} else if a == "--allow-personal-repos" {
				allowPersonal = true
			} else if strings.HasPrefix(a, "--domain=") {
				domain = strings.TrimPrefix(a, "--domain=")
			} else if strings.HasPrefix(a, "--suffix=") {
				suffix = strings.TrimPrefix(a, "--suffix=")
			} else if strings.HasPrefix(a, "--issuer=") {
				issuer = strings.TrimPrefix(a, "--issuer=")
			} else if strings.HasPrefix(a, "--client-id=") {
				clientID = strings.TrimPrefix(a, "--client-id=")
			}
		}

		payload := map[string]interface{}{
			"enabled":              enabled,
			"managed_domain":       domain,
			"namespace_suffix":     suffix,
			"allow_personal_repos": allowPersonal,
			"oidc_issuer_url":      issuer,
			"oidc_client_id":       clientID,
		}
		_, body, err := client.Request("PUT", fmt.Sprintf("/api/v1/orgs/%s/emu", org), payload)
		if err != nil {
			return err
		}
		var res map[string]interface{}
		_ = json.Unmarshal(body, &res)
		fmt.Printf("✓ EMU configuration updated for %s (status: %v, suffix: %v)\n", org, res["enabled"], res["namespace_suffix"])
		return nil

	case "sync":
		if len(args) < 3 {
			return fmt.Errorf("usage: ox emu sync <org> <external-id> [--preferred=...] [--email=...] [--department=...] [--cost-center=...] [--groups=...]")
		}
		org := args[1]
		extID := args[2]
		preferred := ""
		email := ""
		dept := ""
		costCenter := ""
		var groups []string

		for _, a := range args[3:] {
			if strings.HasPrefix(a, "--preferred=") {
				preferred = strings.TrimPrefix(a, "--preferred=")
			} else if strings.HasPrefix(a, "--email=") {
				email = strings.TrimPrefix(a, "--email=")
			} else if strings.HasPrefix(a, "--department=") {
				dept = strings.TrimPrefix(a, "--department=")
			} else if strings.HasPrefix(a, "--cost-center=") {
				costCenter = strings.TrimPrefix(a, "--cost-center=")
			} else if strings.HasPrefix(a, "--groups=") {
				groups = strings.Split(strings.TrimPrefix(a, "--groups="), ",")
			}
		}

		rawClaims := map[string]interface{}{
			"groups":     groups,
			"department": dept,
		}
		payload := map[string]interface{}{
			"external_id":        extID,
			"preferred_username": preferred,
			"email":              email,
			"department":         dept,
			"cost_center":        costCenter,
			"raw_claims":         rawClaims,
		}
		_, body, err := client.Request("POST", fmt.Sprintf("/api/v1/orgs/%s/emu/sync", org), payload)
		if err != nil {
			return err
		}
		var profile map[string]interface{}
		_ = json.Unmarshal(body, &profile)
		fmt.Printf("✓ EMU User Synced: %v (%v)\n", profile["managed_username"], profile["user_id"])
		fmt.Printf("  Department:     %v\n", profile["department"])
		fmt.Printf("  Assigned Roles: %v\n", profile["assigned_roles"])
		return nil

	case "users":
		if len(args) < 2 {
			return fmt.Errorf("usage: ox emu users <org>")
		}
		org := args[1]
		_, body, err := client.Request("GET", fmt.Sprintf("/api/v1/orgs/%s/emu/users", org), nil)
		if err != nil {
			return err
		}
		var list []map[string]interface{}
		_ = json.Unmarshal(body, &list)
		if len(list) == 0 {
			fmt.Println("No managed enterprise users found.")
			return nil
		}
		fmt.Printf("%-24s %-20s %-16s %-16s %s\n", "MANAGED USERNAME", "EXTERNAL ID", "DEPARTMENT", "COST CENTER", "ROLES")
		fmt.Println(strings.Repeat("─", 96))
		for _, u := range list {
			mUser, _ := u["managed_username"].(string)
			extID, _ := u["external_id"].(string)
			dept, _ := u["department"].(string)
			cost, _ := u["cost_center"].(string)
			roles, _ := u["assigned_roles"].([]interface{})
			var rStrs []string
			for _, r := range roles {
				if s, ok := r.(string); ok {
					rStrs = append(rStrs, s)
				}
			}
			fmt.Printf("%-24s %-20s %-16s %-16s %s\n", mUser, extID, dept, cost, strings.Join(rStrs, ", "))
		}
		return nil

	case "view":
		if len(args) < 3 {
			return fmt.Errorf("usage: ox emu view <org> <user-id>")
		}
		org := args[1]
		id := args[2]
		_, body, err := client.Request("GET", fmt.Sprintf("/api/v1/orgs/%s/emu/users/%s", org, id), nil)
		if err != nil {
			return err
		}
		var p map[string]interface{}
		_ = json.Unmarshal(body, &p)
		fmt.Printf("User ID:          %v\n", p["user_id"])
		fmt.Printf("Managed Username: %v\n", p["managed_username"])
		fmt.Printf("External ID:      %v\n", p["external_id"])
		fmt.Printf("Department:       %v\n", p["department"])
		fmt.Printf("Cost Center:      %v\n", p["cost_center"])
		fmt.Printf("Roles:            %v\n", p["assigned_roles"])
		fmt.Printf("Synced At:        %v\n", p["synced_at"])
		return nil

	default:
		return fmt.Errorf("unknown emu command %q (use config, set-config, sync, users, view)", sub)
	}
}
