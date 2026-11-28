package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

func handleRepoRulesetCLI(client *APIClient, args []string) error {
	if len(args) < 2 {
		return fmt.Errorf("usage: ox repo ruleset <list|create|evaluations|delete> <repo> [args]")
	}
	action := args[0]
	repo := args[1]

	switch action {
	case "list":
		_, body, err := client.Request("GET", fmt.Sprintf("/api/v1/repos/%s/rulesets", repo), nil)
		if err != nil {
			return err
		}
		var list []map[string]interface{}
		_ = json.Unmarshal(body, &list)
		fmt.Printf("%-36s %-24s %-16s %-12s\n", "ID", "NAME", "TARGET REF", "ENFORCEMENT")
		fmt.Println(strings.Repeat("─", 92))
		for _, r := range list {
			id, _ := r["id"].(string)
			name, _ := r["name"].(string)
			tRef, _ := r["target_ref"].(string)
			enf, _ := r["enforcement"].(string)
			fmt.Printf("%-36s %-24s %-16s %-12s\n", id, name, tRef, enf)
		}
		return nil

	case "create":
		if len(args) < 3 {
			return fmt.Errorf("usage: ox repo ruleset create <repo> <name> [--ref=...] [--enforcement=evaluate|active] [--msg-pattern=...] [--email-pattern=...]")
		}
		name := args[2]
		targetRef := "refs/heads/*"
		enforcement := "evaluate"
		msgPattern := ""
		emailPattern := ""
		blockForcePush := true
		requireSigned := false
		var restrictedPaths []string

		for _, a := range args[3:] {
			if strings.HasPrefix(a, "--ref=") {
				targetRef = strings.TrimPrefix(a, "--ref=")
			} else if strings.HasPrefix(a, "--enforcement=") {
				enforcement = strings.TrimPrefix(a, "--enforcement=")
			} else if strings.HasPrefix(a, "--msg-pattern=") {
				msgPattern = strings.TrimPrefix(a, "--msg-pattern=")
			} else if strings.HasPrefix(a, "--email-pattern=") {
				emailPattern = strings.TrimPrefix(a, "--email-pattern=")
			} else if strings.HasPrefix(a, "--restricted-paths=") {
				pathsStr := strings.TrimPrefix(a, "--restricted-paths=")
				restrictedPaths = strings.Split(pathsStr, ",")
			} else if a == "--require-signed" {
				requireSigned = true
			} else if a == "--allow-force-push" {
				blockForcePush = false
			}
		}

		payload := map[string]interface{}{
			"name":                   name,
			"target_ref":             targetRef,
			"enforcement":            enforcement,
			"commit_message_pattern": msgPattern,
			"author_email_pattern":   emailPattern,
			"restricted_paths":       restrictedPaths,
			"block_force_push":       blockForcePush,
			"require_signed_commits": requireSigned,
		}

		_, body, err := client.Request("POST", fmt.Sprintf("/api/v1/repos/%s/rulesets", repo), payload)
		if err != nil {
			return err
		}
		var out map[string]interface{}
		_ = json.Unmarshal(body, &out)
		fmt.Printf("✓ Created ruleset '%s' (id: %v, enforcement: %v)\n", name, out["id"], enforcement)
		return nil

	case "evaluations":
		if len(args) < 3 {
			return fmt.Errorf("usage: ox repo ruleset evaluations <repo> <ruleset_id>")
		}
		rulesetID := args[2]
		_, body, err := client.Request("GET", fmt.Sprintf("/api/v1/repos/%s/rulesets/%s/evaluations", repo, rulesetID), nil)
		if err != nil {
			return err
		}
		var evals []map[string]interface{}
		_ = json.Unmarshal(body, &evals)
		fmt.Printf("%-12s %-16s %-16s %-8s %-12s\n", "COMMIT", "REF", "ACTOR", "PASSED", "ENFORCEMENT")
		fmt.Println(strings.Repeat("─", 70))
		for _, ev := range evals {
			sha, _ := ev["commit_sha"].(string)
			if len(sha) > 10 {
				sha = sha[:10]
			}
			ref, _ := ev["ref_name"].(string)
			actor, _ := ev["actor"].(string)
			passed, _ := ev["passed"].(bool)
			enf, _ := ev["enforcement"].(string)
			fmt.Printf("%-12s %-16s %-16s %-8v %-12s\n", sha, ref, actor, passed, enf)
		}
		return nil

	case "delete":
		if len(args) < 3 {
			return fmt.Errorf("usage: ox repo ruleset delete <repo> <ruleset_id>")
		}
		rulesetID := args[2]
		_, _, err := client.Request("DELETE", fmt.Sprintf("/api/v1/repos/%s/rulesets/%s", repo, rulesetID), nil)
		if err != nil {
			return err
		}
		fmt.Printf("✓ Deleted ruleset %s from %s\n", rulesetID, repo)
		return nil

	default:
		return fmt.Errorf("unknown ruleset action: %s (choose from list, create, evaluations, delete)", action)
	}
}
