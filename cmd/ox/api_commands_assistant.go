package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func handleAssistantCLI(client *APIClient, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: ox assistant <review|explain|suggest|list> [args]")
	}
	sub := args[0]
	switch sub {
	case "review":
		return handleAssistantReviewCLI(client, args[1:])
	case "explain":
		return handleAssistantExplainCLI(client, args[1:])
	case "suggest":
		return handleAssistantSuggestCLI(client, args[1:])
	case "list":
		return handleAssistantListCLI(client, args[1:])
	default:
		return fmt.Errorf("unknown assistant subcommand: %s (choose review, explain, suggest, list)", sub)
	}
}

func handleAssistantReviewCLI(client *APIClient, args []string) error {
	if len(args) < 2 {
		return fmt.Errorf("usage: ox assistant review <repo> <pr_number> [--diff=\"...\"]")
	}
	repo := args[0]
	prNum, err := strconv.Atoi(args[1])
	if err != nil {
		return fmt.Errorf("invalid PR number: %s", args[1])
	}
	diff := ""
	for _, a := range args[2:] {
		if strings.HasPrefix(a, "--diff=") {
			diff = strings.TrimPrefix(a, "--diff=")
		}
	}
	payload := map[string]interface{}{
		"pr_number": prNum,
		"diff":      diff,
	}
	code, body, err := client.Request("POST", fmt.Sprintf("/api/v1/repos/%s/assistant/review", repo), payload)
	if err != nil {
		return err
	}
	if code != 200 {
		return fmt.Errorf("review failed (HTTP %d): %s", code, string(body))
	}
	var res struct {
		Notice      string                   `json:"advisory_notice"`
		Suggestions []map[string]interface{} `json:"suggestions"`
	}
	_ = json.Unmarshal(body, &res)
	fmt.Printf("\n🛡️  %s\n\n", res.Notice)
	fmt.Printf("%-24s %-6s %-14s %s\n", "FILE", "LINE", "TYPE", "SUGGESTION")
	fmt.Println(strings.Repeat("─", 80))
	for _, s := range res.Suggestions {
		f, _ := s["file_path"].(string)
		l := s["line_number"]
		t, _ := s["suggestion_type"].(string)
		c, _ := s["content"].(string)
		fmt.Printf("%-24s %-6v %-14s %s\n", f, l, t, c)
	}
	return nil
}

func handleAssistantExplainCLI(client *APIClient, args []string) error {
	if len(args) < 2 {
		return fmt.Errorf("usage: ox assistant explain <repo> <file_or_code> [--lang=go]")
	}
	repo := args[0]
	target := args[1]
	lang := "go"
	for _, a := range args[2:] {
		if strings.HasPrefix(a, "--lang=") {
			lang = strings.TrimPrefix(a, "--lang=")
		}
	}
	codeContent := target
	if data, err := os.ReadFile(target); err == nil {
		codeContent = string(data)
	}
	payload := map[string]interface{}{
		"code": codeContent,
		"lang": lang,
	}
	code, body, err := client.Request("POST", fmt.Sprintf("/api/v1/repos/%s/assistant/explain", repo), payload)
	if err != nil {
		return err
	}
	if code != 200 {
		return fmt.Errorf("explain failed (HTTP %d): %s", code, string(body))
	}
	var res map[string]interface{}
	_ = json.Unmarshal(body, &res)
	fmt.Printf("\n💡 %s\n", res["explanation"])
	fmt.Printf(" • Law 7 Lines:     %v\n", res["law7_lines"])
	fmt.Printf(" • Law 7 Compliant: %v\n", res["law7_compliant"])
	return nil
}

func handleAssistantSuggestCLI(client *APIClient, args []string) error {
	if len(args) < 2 {
		return fmt.Errorf("usage: ox assistant suggest <repo> <file_path> [--line=N] [--type=...] [--content=\"...\"]")
	}
	repo := args[0]
	path := args[1]
	line := 1
	sType := "CODE_REVIEW"
	content := "Review file structure and ensure zero-mock rules are maintained."
	for _, a := range args[2:] {
		if strings.HasPrefix(a, "--line=") {
			line, _ = strconv.Atoi(strings.TrimPrefix(a, "--line="))
		} else if strings.HasPrefix(a, "--type=") {
			sType = strings.TrimPrefix(a, "--type=")
		} else if strings.HasPrefix(a, "--content=") {
			content = strings.TrimPrefix(a, "--content=")
		}
	}
	payload := map[string]interface{}{
		"file_path": path,
		"line":      line,
		"type":      sType,
		"content":   content,
	}
	code, body, err := client.Request("POST", fmt.Sprintf("/api/v1/repos/%s/assistant/suggest", repo), payload)
	if err != nil {
		return err
	}
	if code != 200 {
		return fmt.Errorf("suggest failed (HTTP %d): %s", code, string(body))
	}
	var sug map[string]interface{}
	_ = json.Unmarshal(body, &sug)
	fmt.Printf("✅ Created AI suggestion %v: %s\n", sug["id"], sug["content"])
	return nil
}

func handleAssistantListCLI(client *APIClient, args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: ox assistant list <repo> [--pr=N]")
	}
	repo := args[0]
	endpoint := fmt.Sprintf("/api/v1/repos/%s/assistant/suggestions", repo)
	for _, a := range args[1:] {
		if strings.HasPrefix(a, "--pr=") {
			endpoint += "?pr=" + strings.TrimPrefix(a, "--pr=")
		}
	}
	code, body, err := client.Request("GET", endpoint, nil)
	if err != nil {
		return err
	}
	if code != 200 {
		return fmt.Errorf("list failed (HTTP %d): %s", code, string(body))
	}
	var list []map[string]interface{}
	_ = json.Unmarshal(body, &list)
	fmt.Printf("%-24s %-6s %-14s %s\n", "FILE", "LINE", "TYPE", "CONTENT")
	fmt.Println(strings.Repeat("─", 80))
	for _, s := range list {
		f, _ := s["file_path"].(string)
		l := s["line_number"]
		t, _ := s["suggestion_type"].(string)
		c, _ := s["content"].(string)
		fmt.Printf("%-24s %-6v %-14s %s\n", f, l, t, c)
	}
	return nil
}
