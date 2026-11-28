package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

func handleWikiCLI(client *APIClient, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: ox wiki <list|view> <repo> [slug]")
	}
	sub := args[0]
	switch sub {
	case "list":
		if len(args) < 2 {
			return fmt.Errorf("usage: ox wiki list <repo>")
		}
		repo := args[1]
		_, body, err := client.Request("GET", fmt.Sprintf("/api/v1/repos/%s/wiki/pages", repo), nil)
		if err != nil {
			return err
		}
		var pages []map[string]interface{}
		_ = json.Unmarshal(body, &pages)
		fmt.Printf("%-24s %-20s %-20s\n", "SLUG", "TITLE", "AUTHOR")
		fmt.Println(strings.Repeat("─", 70))
		for _, p := range pages {
			slug, _ := p["slug"].(string)
			title, _ := p["title"].(string)
			author, _ := p["author"].(string)
			fmt.Printf("%-24s %-20s %-20s\n", slug, title, author)
		}
		return nil

	case "view":
		if len(args) < 3 {
			return fmt.Errorf("usage: ox wiki view <repo> <slug>")
		}
		repo := args[1]
		slug := args[2]
		_, body, err := client.Request("GET", fmt.Sprintf("/api/v1/repos/%s/wiki/pages/%s", repo, slug), nil)
		if err != nil {
			return err
		}
		var p map[string]interface{}
		_ = json.Unmarshal(body, &p)
		fmt.Printf("Wiki:   %s / %v\n", repo, p["title"])
		fmt.Printf("Author: %v\n", p["author"])
		fmt.Printf("SHA:    %v\n", p["commit_sha"])
		fmt.Println(strings.Repeat("─", 50))
		fmt.Printf("%v\n", p["content"])
		return nil

	default:
		return fmt.Errorf("unknown wiki subcommand: %s", sub)
	}
}

func handleSnippetCLI(client *APIClient, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: ox snippet <list|view> [id]")
	}
	sub := args[0]
	switch sub {
	case "list":
		_, body, err := client.Request("GET", "/api/v1/snippets", nil)
		if err != nil {
			return err
		}
		var snippets []map[string]interface{}
		_ = json.Unmarshal(body, &snippets)
		fmt.Printf("%-36s %-12s %-30s\n", "ID", "VISIBILITY", "DESCRIPTION")
		fmt.Println(strings.Repeat("─", 80))
		for _, s := range snippets {
			id, _ := s["id"].(string)
			vis, _ := s["visibility"].(string)
			desc, _ := s["description"].(string)
			fmt.Printf("%-36s %-12s %-30s\n", id, vis, desc)
		}
		return nil

	case "view":
		if len(args) < 2 {
			return fmt.Errorf("usage: ox snippet view <id>")
		}
		id := args[1]
		_, body, err := client.Request("GET", "/api/v1/snippets/"+id, nil)
		if err != nil {
			return err
		}
		var s map[string]interface{}
		_ = json.Unmarshal(body, &s)
		fmt.Printf("Snippet:     %s\n", id)
		fmt.Printf("Visibility:  %v\n", s["visibility"])
		fmt.Printf("Description: %v\n", s["description"])
		if files, ok := s["files"].([]interface{}); ok {
			fmt.Println("Files:")
			for _, f := range files {
				if fm, ok := f.(map[string]interface{}); ok {
					fmt.Printf("  • %s (%v bytes)\n", fm["filename"], fm["size_bytes"])
				}
			}
		}
		return nil

	default:
		return fmt.Errorf("unknown snippet subcommand: %s", sub)
	}
}
