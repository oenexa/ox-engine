package main

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

func handleTokenCLI(client *APIClient, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: ox token <create-fg|list-fg|revoke-fg|verify-fg> [flags]")
	}
	sub := args[0]
	switch sub {
	case "create-fg":
		if len(args) < 2 {
			return fmt.Errorf("usage: ox token create-fg <name> [--repos=\"r1,r2\"] [--all-repos] [--perms=\"code:write,issues:read\"] [--days=30] [--desc=\"...\"]")
		}
		name := args[1]
		allRepos := false
		var repos []string
		perms := map[string]string{"code": "read"}
		days := 30
		desc := ""

		for _, a := range args[2:] {
			if a == "--all-repos" {
				allRepos = true
			} else if strings.HasPrefix(a, "--repos=") {
				rStr := strings.TrimPrefix(a, "--repos=")
				repos = strings.Split(rStr, ",")
			} else if strings.HasPrefix(a, "--perms=") {
				pStr := strings.TrimPrefix(a, "--perms=")
				perms = make(map[string]string)
				for _, pair := range strings.Split(pStr, ",") {
					parts := strings.SplitN(pair, ":", 2)
					if len(parts) == 2 {
						perms[strings.TrimSpace(parts[0])] = strings.TrimSpace(parts[1])
					}
				}
			} else if strings.HasPrefix(a, "--days=") {
				if d, err := strconv.Atoi(strings.TrimPrefix(a, "--days=")); err == nil && d > 0 {
					days = d
				}
			} else if strings.HasPrefix(a, "--desc=") {
				desc = strings.TrimPrefix(a, "--desc=")
			}
		}

		payload := map[string]interface{}{
			"name":             name,
			"description":      desc,
			"target_all_repos": allRepos,
			"selected_repos":   repos,
			"permissions":      perms,
			"days":             days,
		}
		st, body, err := client.Request("POST", "/api/v1/auth/fine-grained-tokens", payload)
		if err != nil {
			return err
		}
		if st != 201 {
			return fmt.Errorf("create token failed (%d): %s", st, string(body))
		}
		var resp struct {
			Token    string                 `json:"token"`
			Metadata map[string]interface{} `json:"metadata"`
		}
		_ = json.Unmarshal(body, &resp)
		fmt.Printf("✅ Fine-Grained Token Generated: %s\n", resp.Token)
		fmt.Printf("ID: %v | Name: %v | Expires: %v\n", resp.Metadata["id"], resp.Metadata["name"], resp.Metadata["expires_at"])
		return nil

	case "list-fg":
		st, body, err := client.Request("GET", "/api/v1/auth/fine-grained-tokens", nil)
		if err != nil {
			return err
		}
		if st != 200 {
			return fmt.Errorf("list tokens failed (%d): %s", st, string(body))
		}
		var list []map[string]interface{}
		_ = json.Unmarshal(body, &list)
		fmt.Printf("%-20s %-22s %-10s %-12s %-20s\n", "ID", "NAME", "STATUS", "TARGET", "EXPIRES")
		fmt.Println(strings.Repeat("─", 88))
		for _, item := range list {
			target := "selected"
			if all, ok := item["target_all_repos"].(bool); ok && all {
				target = "all"
			}
			exp, _ := item["expires_at"].(string)
			if len(exp) > 10 {
				exp = exp[:10]
			}
			fmt.Printf("%-20s %-22s %-10s %-12s %-20s\n", item["id"], item["name"], item["status"], target, exp)
		}
		return nil

	case "revoke-fg":
		if len(args) < 2 {
			return fmt.Errorf("usage: ox token revoke-fg <token-id>")
		}
		tokenID := args[1]
		st, body, err := client.Request("DELETE", "/api/v1/auth/fine-grained-tokens/"+tokenID, nil)
		if err != nil {
			return err
		}
		if st != 200 {
			return fmt.Errorf("revoke token failed (%d): %s", st, string(body))
		}
		fmt.Printf("✅ Fine-Grained Token %s successfully revoked.\n", tokenID)
		return nil

	case "verify-fg":
		if len(args) < 2 {
			return fmt.Errorf("usage: ox token verify-fg <raw-token> [--repo=\"...\"] [--resource=\"...\"] [--action=\"...\"]")
		}
		rawToken := args[1]
		repo := ""
		res := "code"
		act := "read"
		for _, a := range args[2:] {
			if strings.HasPrefix(a, "--repo=") {
				repo = strings.TrimPrefix(a, "--repo=")
			} else if strings.HasPrefix(a, "--resource=") {
				res = strings.TrimPrefix(a, "--resource=")
			} else if strings.HasPrefix(a, "--action=") {
				act = strings.TrimPrefix(a, "--action=")
			}
		}
		payload := map[string]string{
			"token":     rawToken,
			"repo_name": repo,
			"resource":  res,
			"action":    act,
		}
		st, body, err := client.Request("POST", "/api/v1/auth/fine-grained-tokens/verify", payload)
		if err != nil {
			return err
		}
		if st != 200 {
			return fmt.Errorf("verify token failed (%d): %s", st, string(body))
		}
		var result map[string]interface{}
		_ = json.Unmarshal(body, &result)
		allowed, _ := result["allowed"].(bool)
		if allowed {
			fmt.Printf("✅ Access ALLOWED: token %v is authorized for %s:%s on repo '%s'\n", result["token_id"], res, act, repo)
		} else {
			fmt.Printf("❌ Access DENIED: %v\n", result["reason"])
		}
		return nil

	default:
		return fmt.Errorf("unknown token subcommand: %s", sub)
	}
}
