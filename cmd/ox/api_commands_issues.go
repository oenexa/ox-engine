package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

func handleIssueCLI(client *APIClient, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: ox issue <list|create|template|react> [flags]")
	}
	sub := args[0]
	switch sub {
	case "list":
		if len(args) < 2 {
			return fmt.Errorf("usage: ox issue list <repo>")
		}
		repo := args[1]
		_, body, err := client.Request("GET", fmt.Sprintf("/api/v1/repos/%s/issues", repo), nil)
		if err != nil {
			return err
		}
		var issues []map[string]interface{}
		_ = json.Unmarshal(body, &issues)
		fmt.Printf("%-6s %-10s %-20s %-35s\n", "#", "STATE", "AUTHOR", "TITLE")
		fmt.Println(strings.Repeat("─", 75))
		for _, it := range issues {
			num := it["number"]
			st, _ := it["state"].(string)
			author, _ := it["author"].(string)
			title, _ := it["title"].(string)
			fmt.Printf("#%-5v %-10s %-20s %-35s\n", num, st, author, title)
		}
		return nil

	case "create":
		if len(args) < 3 {
			return fmt.Errorf("usage: ox issue create <repo> <title> [body]")
		}
		repo := args[1]
		title := args[2]
		issueBody := ""
		if len(args) > 3 {
			issueBody = args[3]
		}
		payload := map[string]any{
			"title": title,
			"body":  issueBody,
		}
		status, resp, err := client.Request("POST", fmt.Sprintf("/api/v1/repos/%s/issues", repo), payload)
		if err != nil {
			return err
		}
		if status >= 400 {
			return fmt.Errorf("create issue failed (%d): %s", status, string(resp))
		}
		var it map[string]interface{}
		_ = json.Unmarshal(resp, &it)
		fmt.Printf("✅ Created issue #%v in %s: %s\n", it["number"], repo, it["title"])
		return nil

	case "template":
		if len(args) < 2 {
			return fmt.Errorf("usage: ox issue template <list|create> <repo> [args]")
		}
		action := args[1]
		if action == "list" {
			if len(args) < 3 {
				return fmt.Errorf("usage: ox issue template list <repo>")
			}
			repo := args[2]
			_, body, err := client.Request("GET", fmt.Sprintf("/api/v1/repos/%s/issues/templates", repo), nil)
			if err != nil {
				return err
			}
			var tmpls []map[string]interface{}
			_ = json.Unmarshal(body, &tmpls)
			fmt.Printf("%-20s %-15s %-35s\n", "NAME", "PREFIX", "DESCRIPTION")
			fmt.Println(strings.Repeat("─", 75))
			for _, t := range tmpls {
				name, _ := t["name"].(string)
				pfx, _ := t["title_prefix"].(string)
				desc, _ := t["description"].(string)
				fmt.Printf("%-20s %-15s %-35s\n", name, pfx, desc)
			}
			return nil
		} else if action == "create" {
			if len(args) < 4 {
				return fmt.Errorf("usage: ox issue template create <repo> <name> [description] [body_template]")
			}
			repo := args[2]
			name := args[3]
			desc := ""
			if len(args) > 4 {
				desc = args[4]
			}
			bodyTmpl := ""
			if len(args) > 5 {
				bodyTmpl = args[5]
			}
			payload := map[string]any{
				"name":          name,
				"description":   desc,
				"body_template": bodyTmpl,
			}
			status, resp, err := client.Request("POST", fmt.Sprintf("/api/v1/repos/%s/issues/templates", repo), payload)
			if err != nil {
				return err
			}
			if status >= 400 {
				return fmt.Errorf("create template failed (%d): %s", status, string(resp))
			}
			fmt.Printf("✅ Created issue template %q in %s\n", name, repo)
			return nil
		}
		return fmt.Errorf("unknown template action: %s", action)

	case "react":
		if len(args) < 4 {
			return fmt.Errorf("usage: ox issue react <repo> <issue_num> <reaction>")
		}
		repo := args[1]
		num := args[2]
		reaction := args[3]
		payload := map[string]string{
			"reaction": reaction,
		}
		status, resp, err := client.Request("POST", fmt.Sprintf("/api/v1/repos/%s/issues/%s/reactions", repo, num), payload)
		if err != nil {
			return err
		}
		if status >= 400 {
			return fmt.Errorf("react failed (%d): %s", status, string(resp))
		}
		var res map[string]interface{}
		_ = json.Unmarshal(resp, &res)
		fmt.Printf("✅ Toggled reaction %q on %s#%s: %+v\n", reaction, repo, num, res["reactions"])
		return nil

	default:
		return fmt.Errorf("unknown issue subcommand: %s", sub)
	}
}
