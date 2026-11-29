package main

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

func handleSecretPatternCLI(client *APIClient, args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: ox secret-pattern <list|create|test|view|update|delete> [args]")
	}
	sub := args[0]

	switch sub {
	case "test":
		if len(args) < 2 {
			return fmt.Errorf("usage: ox secret-pattern test <pattern> --sample=\"...\" [--keyword=...] [--min-entropy=...]")
		}
		pattern := args[1]
		sample := ""
		keyword := ""
		minEntropy := 0.0
		for _, a := range args[2:] {
			if strings.HasPrefix(a, "--sample=") {
				sample = strings.TrimPrefix(a, "--sample=")
			} else if strings.HasPrefix(a, "--keyword=") {
				keyword = strings.TrimPrefix(a, "--keyword=")
			} else if strings.HasPrefix(a, "--min-entropy=") {
				minEntropy, _ = strconv.ParseFloat(strings.TrimPrefix(a, "--min-entropy="), 64)
			}
		}
		payload := map[string]interface{}{
			"pattern":     pattern,
			"keyword":     keyword,
			"min_entropy": minEntropy,
			"sample_text": sample,
		}
		_, body, err := client.Request("POST", "/api/v1/repos/_any/security/custom-patterns/test", payload)
		if err != nil {
			return err
		}
		var res map[string]interface{}
		_ = json.Unmarshal(body, &res)
		matched, _ := res["matched"].(bool)
		count, _ := res["match_count"].(float64)
		if matched {
			fmt.Printf("✓ Pattern matched %d times in sample text (matches: %v)\n", int(count), res["matches"])
		} else {
			fmt.Println("❌ No matches detected for given pattern and constraints.")
		}
		return nil

	case "list":
		if len(args) < 2 {
			return fmt.Errorf("usage: ox secret-pattern list <repo>")
		}
		repo := args[1]
		_, body, err := client.Request("GET", fmt.Sprintf("/api/v1/repos/%s/security/custom-patterns", repo), nil)
		if err != nil {
			return err
		}
		var list []map[string]interface{}
		_ = json.Unmarshal(body, &list)
		fmt.Printf("%-36s %-24s %-16s %-10s %-8s\n", "ID", "NAME", "ENFORCEMENT", "MATCHES", "BLOCKED")
		fmt.Println(strings.Repeat("─", 98))
		for _, p := range list {
			id, _ := p["id"].(string)
			name, _ := p["name"].(string)
			enf, _ := p["enforcement"].(string)
			mCount, _ := p["match_count"].(float64)
			bCount, _ := p["blocked_count"].(float64)
			fmt.Printf("%-36s %-24s %-16s %-10d %-8d\n", id, name, enf, int(mCount), int(bCount))
		}
		return nil

	case "create":
		if len(args) < 4 {
			return fmt.Errorf("usage: ox secret-pattern create <repo> <name> <regex> [--keyword=...] [--min-entropy=...] [--enforcement=dry-run|push-protection]")
		}
		repo := args[1]
		name := args[2]
		regexPattern := args[3]
		keyword := ""
		minEntropy := 0.0
		enforcement := "dry-run"

		for _, a := range args[4:] {
			if strings.HasPrefix(a, "--keyword=") {
				keyword = strings.TrimPrefix(a, "--keyword=")
			} else if strings.HasPrefix(a, "--min-entropy=") {
				minEntropy, _ = strconv.ParseFloat(strings.TrimPrefix(a, "--min-entropy="), 64)
			} else if strings.HasPrefix(a, "--enforcement=") {
				enforcement = strings.TrimPrefix(a, "--enforcement=")
			}
		}

		payload := map[string]interface{}{
			"name":        name,
			"pattern":     regexPattern,
			"keyword":     keyword,
			"min_entropy": minEntropy,
			"enforcement": enforcement,
		}

		_, body, err := client.Request("POST", fmt.Sprintf("/api/v1/repos/%s/security/custom-patterns", repo), payload)
		if err != nil {
			return err
		}
		var created map[string]interface{}
		_ = json.Unmarshal(body, &created)
		fmt.Printf("✓ Created custom secret pattern %v (%s) with mode [%s]\n", created["id"], name, enforcement)
		return nil

	case "view":
		if len(args) < 3 {
			return fmt.Errorf("usage: ox secret-pattern view <repo> <id>")
		}
		repo := args[1]
		id := args[2]
		_, body, err := client.Request("GET", fmt.Sprintf("/api/v1/repos/%s/security/custom-patterns/%s", repo, id), nil)
		if err != nil {
			return err
		}
		fmt.Println(string(body))
		return nil

	case "update":
		if len(args) < 3 {
			return fmt.Errorf("usage: ox secret-pattern update <repo> <id> [--enforcement=dry-run|push-protection|disabled]")
		}
		repo := args[1]
		id := args[2]
		enforcement := ""
		for _, a := range args[3:] {
			if strings.HasPrefix(a, "--enforcement=") {
				enforcement = strings.TrimPrefix(a, "--enforcement=")
			}
		}
		payload := map[string]interface{}{
			"enforcement": enforcement,
		}
		_, body, err := client.Request("PUT", fmt.Sprintf("/api/v1/repos/%s/security/custom-patterns/%s", repo, id), payload)
		if err != nil {
			return err
		}
		var updated map[string]interface{}
		_ = json.Unmarshal(body, &updated)
		fmt.Printf("✓ Updated pattern %s enforcement to [%v]\n", id, updated["enforcement"])
		return nil

	case "delete":
		if len(args) < 3 {
			return fmt.Errorf("usage: ox secret-pattern delete <repo> <id>")
		}
		repo := args[1]
		id := args[2]
		_, _, err := client.Request("DELETE", fmt.Sprintf("/api/v1/repos/%s/security/custom-patterns/%s", repo, id), nil)
		if err != nil {
			return err
		}
		fmt.Printf("✓ Deleted custom pattern %s from %s\n", id, repo)
		return nil

	default:
		return fmt.Errorf("unknown secret-pattern subcommand: %s (choose from list, create, view, update, delete, test)", sub)
	}
}
