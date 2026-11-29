package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

func handleRepoCLI(client *APIClient, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: ox repo <list|create|view> [flags]")
	}
	sub := args[0]
	switch sub {
	case "list":
		_, body, err := client.Request("GET", "/api/v1/repos", nil)
		if err != nil {
			return err
		}
		var repos []map[string]interface{}
		_ = json.Unmarshal(body, &repos)
		fmt.Printf("%-24s %-12s %-40s\n", "NAME", "VISIBILITY", "DESCRIPTION")
		fmt.Println(strings.Repeat("─", 80))
		for _, r := range repos {
			name, _ := r["name"].(string)
			vis, _ := r["visibility"].(string)
			desc, _ := r["description"].(string)
			fmt.Printf("%-24s %-12s %-40s\n", name, vis, desc)
		}
		return nil

	case "create":
		if len(args) < 2 {
			return fmt.Errorf("usage: ox repo create <name> [--public|--private] [--description=\"...\"]")
		}
		name := args[1]
		visibility := "public"
		desc := ""
		for _, a := range args[2:] {
			if a == "--private" {
				visibility = "private"
			} else if a == "--public" {
				visibility = "public"
			} else if strings.HasPrefix(a, "--description=") {
				desc = strings.TrimPrefix(a, "--description=")
			} else if strings.HasPrefix(a, "--desc=") {
				desc = strings.TrimPrefix(a, "--desc=")
			}
		}
		payload := map[string]interface{}{
			"name":        name,
			"visibility":  visibility,
			"description": desc,
		}
		_, body, err := client.Request("POST", "/api/v1/repos", payload)
		if err != nil {
			return err
		}
		fmt.Printf("✓ Created repository %s (%s)\n", name, visibility)
		var out map[string]interface{}
		if json.Unmarshal(body, &out) == nil && out["clone_url_http"] != nil {
			fmt.Printf("  Clone URL: %v\n", out["clone_url_http"])
		}
		return nil

	case "view":
		if len(args) < 2 {
			return fmt.Errorf("usage: ox repo view <name>")
		}
		name := args[1]
		_, body, err := client.Request("GET", "/api/v1/repos/"+name, nil)
		if err != nil {
			return err
		}
		var r map[string]interface{}
		_ = json.Unmarshal(body, &r)
		fmt.Printf("Repository:  %s\n", name)
		fmt.Printf("Visibility:  %v\n", r["visibility"])
		fmt.Printf("Description: %v\n", r["description"])
		fmt.Printf("Branch:      %v\n", r["default_branch"])
		return nil

	case "import":
		if len(args) < 3 {
			return fmt.Errorf("usage: ox repo import <name> <remote_url> [--mirror] [--desc=\"...\"]")
		}
		name := args[1]
		remoteURL := args[2]
		isMirror := false
		desc := ""
		for _, a := range args[3:] {
			if a == "--mirror" {
				isMirror = true
			} else if strings.HasPrefix(a, "--desc=") {
				desc = strings.TrimPrefix(a, "--desc=")
			}
		}
		payload := map[string]interface{}{
			"name":        name,
			"clone_addr":  remoteURL,
			"is_mirror":   isMirror,
			"description": desc,
		}
		_, _, err := client.Request("POST", "/api/v1/repos/import", payload)
		if err != nil {
			return err
		}
		fmt.Printf("✓ Imported repository %s from %s (mirror: %v)\n", name, remoteURL, isMirror)
		return nil

	case "mirror-sync":
		if len(args) < 2 {
			return fmt.Errorf("usage: ox repo mirror-sync <name>")
		}
		name := args[1]
		_, _, err := client.Request("POST", fmt.Sprintf("/api/v1/repos/%s/mirror/sync", name), nil)
		if err != nil {
			return err
		}
		fmt.Printf("✓ Synchronized mirror repository %s\n", name)
		return nil

	case "collaborator":
		return handleRepoCollaboratorCLI(client, args[1:])

	case "lfs":
		return handleRepoLFSCLI(client, args[1:])

	case "storage":
		return handleRepoStorageCLI(client, args[1:])

	case "commit":
		return handleRepoCommitCLI(client, args[1:])

	case "ruleset":
		return handleRepoRulesetCLI(client, args[1:])

	case "attestation":
		return handleAttestationCLI(client, args[1:])

	case "secret-pattern":
		return handleSecretPatternCLI(client, args[1:])

	default:
		return fmt.Errorf("unknown repo subcommand: %s (choose from list, create, view, import, mirror-sync, collaborator, lfs, storage, commit, ruleset)", sub)
	}
}

func handlePRCLI(client *APIClient, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: ox pr <list|create|view|queue|enqueue|dequeue> [flags]")
	}
	sub := args[0]
	switch sub {
	case "queue", "enqueue", "dequeue", "queue-ci":
		return handlePRQueueCLI(client, args)

	case "list":
		if len(args) < 2 {
			return fmt.Errorf("usage: ox pr list <repo>")
		}
		repo := args[1]
		_, body, err := client.Request("GET", fmt.Sprintf("/api/v1/repos/%s/pulls", repo), nil)
		if err != nil {
			return err
		}
		var prs []map[string]interface{}
		_ = json.Unmarshal(body, &prs)
		fmt.Printf("%-6s %-10s %-20s %-35s\n", "#", "STATE", "AUTHOR", "TITLE")
		fmt.Println(strings.Repeat("─", 75))
		for _, p := range prs {
			num := p["number"]
			st, _ := p["state"].(string)
			creator, _ := p["creator"].(string)
			title, _ := p["title"].(string)
			fmt.Printf("#%-5v %-10s %-20s %-35s\n", num, st, creator, title)
		}
		return nil

	case "create":
		if len(args) < 2 {
			return fmt.Errorf("usage: ox pr create <repo> --title=\"...\" --head=\"...\" [--base=\"main\"] [--body=\"...\"]")
		}
		repo := args[1]
		title := ""
		head := ""
		base := "main"
		bodyText := ""
		for _, a := range args[2:] {
			if strings.HasPrefix(a, "--title=") {
				title = strings.TrimPrefix(a, "--title=")
			} else if strings.HasPrefix(a, "--head=") {
				head = strings.TrimPrefix(a, "--head=")
			} else if strings.HasPrefix(a, "--base=") {
				base = strings.TrimPrefix(a, "--base=")
			} else if strings.HasPrefix(a, "--body=") {
				bodyText = strings.TrimPrefix(a, "--body=")
			}
		}
		if title == "" || head == "" {
			return fmt.Errorf("--title and --head flags are required")
		}
		payload := map[string]interface{}{
			"title":         title,
			"source_branch": head,
			"target_branch": base,
			"description":   bodyText,
		}
		_, body, err := client.Request("POST", fmt.Sprintf("/api/v1/repos/%s/pulls", repo), payload)
		if err != nil {
			return err
		}
		var pr map[string]interface{}
		_ = json.Unmarshal(body, &pr)
		fmt.Printf("✓ Created pull request #%v in %s: %s\n", pr["number"], repo, title)
		return nil

	case "view":
		if len(args) < 3 {
			return fmt.Errorf("usage: ox pr view <repo> <number>")
		}
		repo := args[1]
		num := args[2]
		_, body, err := client.Request("GET", fmt.Sprintf("/api/v1/repos/%s/pulls", repo), nil)
		if err != nil {
			return err
		}
		var prs []map[string]interface{}
		_ = json.Unmarshal(body, &prs)
		for _, p := range prs {
			if fmt.Sprintf("%v", p["number"]) == num {
				fmt.Printf("Pull Request #%s: %v\n", num, p["title"])
				fmt.Printf("State:       %v\n", p["state"])
				fmt.Printf("Creator:     %v\n", p["creator"])
				fmt.Printf("Branches:    %v -> %v\n", p["source_branch"], p["target_branch"])
				fmt.Printf("Description: %v\n", p["description"])
				return nil
			}
		}
		return fmt.Errorf("pull request #%s not found in %s", num, repo)

	default:
		return fmt.Errorf("unknown pr subcommand: %s", sub)
	}
}

func handleRunCLI(client *APIClient, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: ox run <list|view> [flags]")
	}
	sub := args[0]
	switch sub {
	case "list":
		if len(args) < 2 {
			return fmt.Errorf("usage: ox run list <repo>")
		}
		repo := args[1]
		_, body, err := client.Request("GET", fmt.Sprintf("/api/v1/repos/%s/actions", repo), nil)
		if err != nil {
			return err
		}
		var runs []map[string]interface{}
		_ = json.Unmarshal(body, &runs)
		fmt.Printf("%-36s %-12s %-16s %-20s\n", "RUN ID", "STATUS", "BRANCH", "COMMIT")
		fmt.Println(strings.Repeat("─", 88))
		for _, r := range runs {
			id, _ := r["id"].(string)
			st, _ := r["status"].(string)
			br, _ := r["branch"].(string)
			cm, _ := r["commit_sha"].(string)
			fmt.Printf("%-36s %-12s %-16s %-20s\n", id, st, br, cm)
		}
		return nil

	case "view":
		if len(args) < 2 {
			return fmt.Errorf("usage: ox run view <run_id>")
		}
		runID := args[1]
		_, body, err := client.Request("GET", "/api/v1/actions", nil)
		if err != nil {
			return err
		}
		var runs []map[string]interface{}
		_ = json.Unmarshal(body, &runs)
		for _, r := range runs {
			if r["id"] == runID {
				fmt.Printf("Workflow Run: %s\n", runID)
				fmt.Printf("Status:       %v\n", r["status"])
				fmt.Printf("Repository:   %v\n", r["repo_name"])
				fmt.Printf("Branch:       %v\n", r["branch"])
				fmt.Printf("Commit:       %v\n", r["commit_sha"])
				if stages, ok := r["stages"].([]interface{}); ok {
					fmt.Println("Stages:")
					for _, s := range stages {
						if sm, ok := s.(map[string]interface{}); ok {
							fmt.Printf("  • %-16s [%s] (%v)\n", sm["name"], sm["status"], sm["duration"])
						}
					}
				}
				return nil
			}
		}
		return fmt.Errorf("run %s not found", runID)

	default:
		return fmt.Errorf("unknown run subcommand: %s", sub)
	}
}

func handleHookCLI(client *APIClient, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: ox hook <list|create> [flags]")
	}
	sub := args[0]
	switch sub {
	case "list":
		if len(args) < 2 {
			return fmt.Errorf("usage: ox hook list <repo>")
		}
		repo := args[1]
		_, body, err := client.Request("GET", fmt.Sprintf("/api/v1/repos/%s/hooks", repo), nil)
		if err != nil {
			return err
		}
		var hooks []map[string]interface{}
		_ = json.Unmarshal(body, &hooks)
		fmt.Printf("%-36s %-30s %-15s %-8s\n", "ID", "TARGET URL", "EVENTS", "ACTIVE")
		fmt.Println(strings.Repeat("─", 90))
		for _, h := range hooks {
			id, _ := h["id"].(string)
			url, _ := h["url"].(string)
			active, _ := h["active"].(bool)
			fmt.Printf("%-36s %-30s %-15v %-8v\n", id, url, h["events"], active)
		}
		return nil

	case "create":
		if len(args) < 2 {
			return fmt.Errorf("usage: ox hook create <repo> --url=\"...\" [--events=\"push,pr\"] [--secret=\"...\"]")
		}
		repo := args[1]
		targetURL := ""
		secret := ""
		events := []string{"push"}
		for _, a := range args[2:] {
			if strings.HasPrefix(a, "--url=") {
				targetURL = strings.TrimPrefix(a, "--url=")
			} else if strings.HasPrefix(a, "--secret=") {
				secret = strings.TrimPrefix(a, "--secret=")
			} else if strings.HasPrefix(a, "--events=") {
				evs := strings.TrimPrefix(a, "--events=")
				events = strings.Split(evs, ",")
			}
		}
		if targetURL == "" {
			return fmt.Errorf("--url flag is required")
		}
		payload := map[string]interface{}{
			"url":    targetURL,
			"secret": secret,
			"events": events,
		}
		_, body, err := client.Request("POST", fmt.Sprintf("/api/v1/repos/%s/hooks", repo), payload)
		if err != nil {
			return err
		}
		var h map[string]interface{}
		_ = json.Unmarshal(body, &h)
		fmt.Printf("✓ Created webhook %v for %s -> %s\n", h["id"], repo, targetURL)
		return nil

	default:
		return fmt.Errorf("unknown hook subcommand: %s", sub)
	}
}
