package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

func handleForkCLI(client *APIClient, args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: ox fork <network|policy|detach|sync|events> <repo> [args]")
	}
	sub := args[0]

	switch sub {
	case "network":
		if len(args) < 2 {
			return fmt.Errorf("usage: ox fork network <repo>")
		}
		repo := args[1]
		_, body, err := client.Request("GET", fmt.Sprintf("/api/v1/repos/%s/forks/network", repo), nil)
		if err != nil {
			return err
		}
		var root map[string]interface{}
		_ = json.Unmarshal(body, &root)
		fmt.Printf("Fork Network for %s:\n", repo)
		printNetworkTree(root, "  ")
		return nil

	case "policy":
		if len(args) < 2 {
			return fmt.Errorf("usage: ox fork policy <repo> [--allow-forking=true|false] [--policy=all|org_only|enterprise_only]")
		}
		repo := args[1]
		if len(args) == 2 {
			_, body, err := client.Request("GET", fmt.Sprintf("/api/v1/repos/%s/forks/policy", repo), nil)
			if err != nil {
				return err
			}
			var pol map[string]interface{}
			_ = json.Unmarshal(body, &pol)
			allow, _ := pol["allow_forking"].(bool)
			targetPol, _ := pol["fork_target_policy"].(string)
			fmt.Printf("Fork Governance Policy for %s:\n", repo)
			fmt.Printf("  Allow Forking:      %v\n", allow)
			fmt.Printf("  Fork Target Policy: %s\n", targetPol)
			return nil
		}

		allow := true
		targetPol := "all"
		for _, a := range args[2:] {
			if a == "--allow-forking=false" || a == "--no-fork" {
				allow = false
			} else if a == "--allow-forking=true" {
				allow = true
			} else if strings.HasPrefix(a, "--policy=") {
				targetPol = strings.TrimPrefix(a, "--policy=")
			}
		}

		payload := map[string]interface{}{
			"allow_forking":      allow,
			"fork_target_policy": targetPol,
		}
		_, body, err := client.Request("PUT", fmt.Sprintf("/api/v1/repos/%s/forks/policy", repo), payload)
		if err != nil {
			return err
		}
		var resp map[string]interface{}
		_ = json.Unmarshal(body, &resp)
		fmt.Printf("✓ Fork policy updated for %s: allow_forking=%v, policy=%s\n", repo, allow, targetPol)
		return nil

	case "detach":
		if len(args) < 2 {
			return fmt.Errorf("usage: ox fork detach <repo>")
		}
		repo := args[1]
		_, body, err := client.Request("POST", fmt.Sprintf("/api/v1/repos/%s/forks/detach", repo), nil)
		if err != nil {
			return err
		}
		var resp map[string]interface{}
		_ = json.Unmarshal(body, &resp)
		msg, _ := resp["message"].(string)
		fmt.Printf("✓ Repository detached: %s\n", msg)
		return nil

	case "sync":
		if len(args) < 2 {
			return fmt.Errorf("usage: ox fork sync <repo> [--branch=main]")
		}
		repo := args[1]
		branch := "main"
		for _, a := range args[2:] {
			if strings.HasPrefix(a, "--branch=") {
				branch = strings.TrimPrefix(a, "--branch=")
			}
		}
		payload := map[string]string{"branch": branch}
		_, body, err := client.Request("POST", fmt.Sprintf("/api/v1/repos/%s/forks/sync", repo), payload)
		if err != nil {
			return err
		}
		var res map[string]interface{}
		_ = json.Unmarshal(body, &res)
		status, _ := res["status"].(string)
		msg, _ := res["message"].(string)
		fmt.Printf("✓ Fork sync (%s): %s — %s\n", branch, status, msg)
		return nil

	case "events":
		if len(args) < 2 {
			return fmt.Errorf("usage: ox fork events <repo>")
		}
		repo := args[1]
		_, body, err := client.Request("GET", fmt.Sprintf("/api/v1/repos/%s/forks/sync/events", repo), nil)
		if err != nil {
			return err
		}
		var evts []map[string]interface{}
		_ = json.Unmarshal(body, &evts)
		fmt.Printf("Recent Upstream Sync Events for %s (%d events):\n", repo, len(evts))
		for _, e := range evts {
			branch, _ := e["branch"].(string)
			status, _ := e["sync_status"].(string)
			actor, _ := e["actor_id"].(string)
			created, _ := e["created_at"].(string)
			fmt.Printf("  • [%s] branch=%s status=%s by=%s\n", created, branch, status, actor)
		}
		return nil

	default:
		return fmt.Errorf("unknown fork subcommand: %s", sub)
	}
}

func printNetworkTree(node map[string]interface{}, indent string) {
	if node == nil {
		return
	}
	name, _ := node["name"].(string)
	owner, _ := node["owner_id"].(string)
	isFork, _ := node["is_fork"].(bool)
	tag := "[upstream root]"
	if isFork {
		tag = "[fork]"
	}
	fmt.Printf("%s└─ %s (%s) %s\n", indent, name, owner, tag)
	if children, ok := node["children"].([]interface{}); ok {
		for _, c := range children {
			if childMap, ok := c.(map[string]interface{}); ok {
				printNetworkTree(childMap, indent+"    ")
			}
		}
	}
}
