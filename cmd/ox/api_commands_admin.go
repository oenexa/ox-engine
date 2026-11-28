package main

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

func handleAdminCLI(client *APIClient, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: ox admin <flag|audit|quota|backup> [subcommand] [flags]")
	}
	module := args[0]
	switch module {
	case "flag":
		return handleAdminFlagCLI(client, args[1:])
	case "audit":
		return handleAdminAuditCLI(client, args[1:])
	case "quota":
		return handleAdminQuotaCLI(client, args[1:])
	case "backup":
		return handleAdminBackupCLI(client, args[1:])
	default:
		return fmt.Errorf("unknown admin module: %s (choose flag, audit, quota, backup)", module)
	}
}

func handleAdminFlagCLI(client *APIClient, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: ox admin flag <list|set> [key] [flags]")
	}
	sub := args[0]
	switch sub {
	case "list":
		_, body, err := client.Request("GET", "/api/v1/admin/feature-flags", nil)
		if err != nil {
			return err
		}
		var flags []map[string]interface{}
		_ = json.Unmarshal(body, &flags)
		fmt.Printf("%-28s %-10s %-8s %-30s\n", "FLAG KEY", "ENABLED", "PCT", "DESCRIPTION")
		fmt.Println(strings.Repeat("─", 80))
		for _, f := range flags {
			k, _ := f["key"].(string)
			en, _ := f["enabled"].(bool)
			pct := f["percentage"]
			desc, _ := f["description"].(string)
			fmt.Printf("%-28s %-10v %-8v %-30s\n", k, en, pct, desc)
		}
		return nil

	case "set":
		if len(args) < 2 {
			return fmt.Errorf("usage: ox admin flag set <key> [--enabled=true|false] [--percentage=N] [--desc=\"...\"]")
		}
		key := args[1]
		enabled := true
		percentage := 0
		desc := ""
		for _, a := range args[2:] {
			if a == "--enabled=false" {
				enabled = false
			} else if a == "--enabled=true" {
				enabled = true
			} else if strings.HasPrefix(a, "--percentage=") {
				p, _ := strconv.Atoi(strings.TrimPrefix(a, "--percentage="))
				percentage = p
			} else if strings.HasPrefix(a, "--pct=") {
				p, _ := strconv.Atoi(strings.TrimPrefix(a, "--pct="))
				percentage = p
			} else if strings.HasPrefix(a, "--desc=") {
				desc = strings.TrimPrefix(a, "--desc=")
			}
		}
		payload := map[string]interface{}{
			"enabled":     enabled,
			"percentage":  percentage,
			"description": desc,
		}
		_, _, err := client.Request("PUT", "/api/v1/admin/feature-flags/"+key, payload)
		if err != nil {
			return err
		}
		fmt.Printf("✓ Configured feature flag %s (enabled=%v, pct=%d%%)\n", key, enabled, percentage)
		return nil

	default:
		return fmt.Errorf("unknown flag subcommand: %s", sub)
	}
}

func handleAdminAuditCLI(client *APIClient, args []string) error {
	path := "/api/v1/admin/audit-logs"
	actor := ""
	action := ""
	for _, a := range args {
		if strings.HasPrefix(a, "--actor=") {
			actor = strings.TrimPrefix(a, "--actor=")
		} else if strings.HasPrefix(a, "--action=") {
			action = strings.TrimPrefix(a, "--action=")
		}
	}
	params := []string{}
	if actor != "" {
		params = append(params, "actor="+actor)
	}
	if action != "" {
		params = append(params, "action="+action)
	}
	if len(params) > 0 {
		path += "?" + strings.Join(params, "&")
	}

	_, body, err := client.Request("GET", path, nil)
	if err != nil {
		return err
	}
	var logs []map[string]interface{}
	_ = json.Unmarshal(body, &logs)
	fmt.Printf("%-24s %-20s %-25s %-16s\n", "TIMESTAMP", "ACTOR", "ACTION", "TARGET")
	fmt.Println(strings.Repeat("─", 88))
	for _, l := range logs {
		ts, _ := l["created_at"].(string)
		if len(ts) > 19 {
			ts = ts[:19]
		}
		act, _ := l["actor_id"].(string)
		actionName, _ := l["action"].(string)
		tgt := fmt.Sprintf("%v:%v", l["target_type"], l["target_id"])
		fmt.Printf("%-24s %-20s %-25s %-16s\n", ts, act, actionName, tgt)
	}
	return nil
}

func handleAdminQuotaCLI(client *APIClient, args []string) error {
	if len(args) < 3 {
		return fmt.Errorf("usage: ox admin quota get <scope_type> <scope_id>")
	}
	sub := args[0]
	if sub != "get" {
		return fmt.Errorf("usage: ox admin quota get <scope_type> <scope_id>")
	}
	scopeType := args[1]
	scopeID := args[2]
	_, body, err := client.Request("GET", fmt.Sprintf("/api/v1/admin/quotas/%s/%s", scopeType, scopeID), nil)
	if err != nil {
		return err
	}
	var q map[string]interface{}
	_ = json.Unmarshal(body, &q)
	fmt.Printf("Platform Quota: %s / %s\n", scopeType, scopeID)
	fmt.Printf("Max Repos:      %v\n", q["max_repos"])
	fmt.Printf("Max Storage MB: %v MB\n", q["max_storage_mb"])
	fmt.Printf("Max Runners:    %v\n", q["max_runners"])
	return nil
}

func handleAdminBackupCLI(client *APIClient, args []string) error {
	_, body, err := client.Request("POST", "/api/v1/admin/maintenance/backup-drill", nil)
	if err != nil {
		return err
	}
	var res map[string]interface{}
	_ = json.Unmarshal(body, &res)
	fmt.Println("✓ Disaster Recovery Backup Drill Completed Successfully")
	fmt.Printf("  Backup ID:      %v\n", res["backup_id"])
	fmt.Printf("  Integrity Hash: %v\n", res["integrity_hash"])
	fmt.Printf("  Verified:       %v\n", res["verified"])
	fmt.Printf("  Repositories:   %v\n", res["total_repos"])
	fmt.Printf("  Audit Logs:     %v\n", res["total_logs"])
	return nil
}
