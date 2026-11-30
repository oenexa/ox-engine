package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

func handleAdvisoryCLI(client *APIClient, args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: ox advisory <list|report|view|comment|update|publish|pvr> [args]")
	}
	sub := args[0]

	switch sub {
	case "list":
		if len(args) < 2 {
			return fmt.Errorf("usage: ox advisory list <repo>")
		}
		repo := args[1]
		_, body, err := client.Request("GET", fmt.Sprintf("/api/v1/repos/%s/security/advisories", repo), nil)
		if err != nil {
			return err
		}
		var list []map[string]interface{}
		_ = json.Unmarshal(body, &list)
		if len(list) == 0 {
			fmt.Println("No security advisories found.")
			return nil
		}
		fmt.Printf("%-18s %-14s %-12s %-10s %-16s %s\n", "ADVISORY ID", "STATE", "SEVERITY", "PRIVATE", "REPORTER", "TITLE")
		fmt.Println(strings.Repeat("─", 96))
		for _, adv := range list {
			oxsa, _ := adv["oxsa_id"].(string)
			state, _ := adv["state"].(string)
			sev, _ := adv["severity"].(string)
			isPriv, _ := adv["is_private"].(bool)
			rep, _ := adv["reporter"].(string)
			title, _ := adv["title"].(string)
			privStr := "no"
			if isPriv {
				privStr = "yes"
			}
			fmt.Printf("%-18s %-14s %-12s %-10s %-16s %s\n", oxsa, state, sev, privStr, rep, title)
		}
		return nil

	case "report":
		if len(args) < 2 {
			return fmt.Errorf("usage: ox advisory report <repo> --title=\"...\" --description=\"...\" [--severity=...] [--cve=...]")
		}
		repo := args[1]
		title := ""
		desc := ""
		sev := "medium"
		cve := ""
		for _, a := range args[2:] {
			if strings.HasPrefix(a, "--title=") {
				title = strings.TrimPrefix(a, "--title=")
			} else if strings.HasPrefix(a, "--description=") {
				desc = strings.TrimPrefix(a, "--description=")
			} else if strings.HasPrefix(a, "--severity=") {
				sev = strings.TrimPrefix(a, "--severity=")
			} else if strings.HasPrefix(a, "--cve=") {
				cve = strings.TrimPrefix(a, "--cve=")
			}
		}
		if title == "" || desc == "" {
			return fmt.Errorf("--title and --description flags are required")
		}
		payload := map[string]interface{}{
			"title":       title,
			"description": desc,
			"severity":    sev,
			"cve_id":      cve,
		}
		_, body, err := client.Request("POST", fmt.Sprintf("/api/v1/repos/%s/security/advisories", repo), payload)
		if err != nil {
			return err
		}
		var adv map[string]interface{}
		_ = json.Unmarshal(body, &adv)
		oxsa, _ := adv["oxsa_id"].(string)
		branch, _ := adv["private_branch"].(string)
		fmt.Printf("✓ Private Vulnerability Advisory %s created successfully!\n", oxsa)
		fmt.Printf("  Isolated Patch Branch: %s\n", branch)
		fmt.Printf("  Status: %v (Private)\n", adv["state"])
		return nil

	case "view":
		if len(args) < 3 {
			return fmt.Errorf("usage: ox advisory view <repo> <id-or-oxsa>")
		}
		repo := args[1]
		id := args[2]
		_, body, err := client.Request("GET", fmt.Sprintf("/api/v1/repos/%s/security/advisories/%s", repo, id), nil)
		if err != nil {
			return err
		}
		var adv map[string]interface{}
		_ = json.Unmarshal(body, &adv)
		fmt.Printf("Advisory ID:      %v\n", adv["oxsa_id"])
		fmt.Printf("Title:            %v\n", adv["title"])
		fmt.Printf("State:            %v\n", adv["state"])
		fmt.Printf("Severity:         %v\n", adv["severity"])
		fmt.Printf("CVE:              %v\n", adv["cve_id"])
		fmt.Printf("Reporter:         %v\n", adv["reporter"])
		fmt.Printf("Private Branch:   %v\n", adv["private_branch"])
		fmt.Printf("Created At:       %v\n", adv["created_at"])
		fmt.Printf("\nDescription:\n%v\n", adv["description"])

		// Fetch and print comments
		_, cBody, cErr := client.Request("GET", fmt.Sprintf("/api/v1/repos/%s/security/advisories/%s/comments", repo, id), nil)
		if cErr == nil {
			var comments []map[string]interface{}
			_ = json.Unmarshal(cBody, &comments)
			if len(comments) > 0 {
				fmt.Printf("\nDiscussion Thread (%d comments):\n", len(comments))
				fmt.Println(strings.Repeat("─", 60))
				for _, c := range comments {
					author, _ := c["author"].(string)
					cAt, _ := c["created_at"].(string)
					b, _ := c["body"].(string)
					fmt.Printf("[%s] %s:\n%s\n\n", cAt, author, b)
				}
			}
		}
		return nil

	case "comment":
		if len(args) < 4 {
			return fmt.Errorf("usage: ox advisory comment <repo> <id-or-oxsa> <body-text>")
		}
		repo := args[1]
		id := args[2]
		commentText := strings.Join(args[3:], " ")
		payload := map[string]interface{}{"body": commentText}
		_, _, err := client.Request("POST", fmt.Sprintf("/api/v1/repos/%s/security/advisories/%s/comments", repo, id), payload)
		if err != nil {
			return err
		}
		fmt.Printf("✓ Comment posted to advisory %s\n", id)
		return nil

	case "update":
		if len(args) < 3 {
			return fmt.Errorf("usage: ox advisory update <repo> <id-or-oxsa> [--state=...] [--severity=...] [--title=...]")
		}
		repo := args[1]
		id := args[2]
		payload := make(map[string]interface{})
		for _, a := range args[3:] {
			if strings.HasPrefix(a, "--state=") {
				payload["state"] = strings.TrimPrefix(a, "--state=")
			} else if strings.HasPrefix(a, "--severity=") {
				payload["severity"] = strings.TrimPrefix(a, "--severity=")
			} else if strings.HasPrefix(a, "--title=") {
				payload["title"] = strings.TrimPrefix(a, "--title=")
			}
		}
		_, body, err := client.Request("PATCH", fmt.Sprintf("/api/v1/repos/%s/security/advisories/%s", repo, id), payload)
		if err != nil {
			return err
		}
		var adv map[string]interface{}
		_ = json.Unmarshal(body, &adv)
		fmt.Printf("✓ Advisory %s updated: state=%v severity=%v\n", id, adv["state"], adv["severity"])
		return nil

	case "publish":
		if len(args) < 3 {
			return fmt.Errorf("usage: ox advisory publish <repo> <id-or-oxsa>")
		}
		repo := args[1]
		id := args[2]
		_, body, err := client.Request("POST", fmt.Sprintf("/api/v1/repos/%s/security/advisories/%s/publish", repo, id), nil)
		if err != nil {
			return err
		}
		var adv map[string]interface{}
		_ = json.Unmarshal(body, &adv)
		fmt.Printf("✓ Security Advisory %s PUBLISHED!\n", adv["oxsa_id"])
		fmt.Printf("  Published At: %v\n", adv["published_at"])
		fmt.Println("  Visibility: Public (remediated patch available)")
		return nil

	case "pvr":
		if len(args) < 2 {
			return fmt.Errorf("usage: ox advisory pvr <repo> [--enable|--disable]")
		}
		repo := args[1]
		if len(args) == 2 {
			_, body, err := client.Request("GET", fmt.Sprintf("/api/v1/repos/%s/security/pvr", repo), nil)
			if err != nil {
				return err
			}
			var st map[string]interface{}
			_ = json.Unmarshal(body, &st)
			enabled, _ := st["enabled"].(bool)
			status := "DISABLED"
			if enabled {
				status = "ENABLED"
			}
			fmt.Printf("Private Vulnerability Reporting for %s: %s\n", repo, status)
			return nil
		}
		flag := args[2]
		enable := (flag == "--enable" || flag == "enable")
		payload := map[string]interface{}{"enabled": enable}
		_, _, err := client.Request("PUT", fmt.Sprintf("/api/v1/repos/%s/security/pvr", repo), payload)
		if err != nil {
			return err
		}
		status := "DISABLED"
		if enable {
			status = "ENABLED"
		}
		fmt.Printf("✓ Private Vulnerability Reporting for %s is now %s\n", repo, status)
		return nil

	default:
		return fmt.Errorf("unknown advisory command %q (use list, report, view, comment, update, publish, pvr)", sub)
	}
}
