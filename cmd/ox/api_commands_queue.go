package main

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

type queueStatusResponse struct {
	RepoName string `json:"repo_name"`
	Settings struct {
		Enabled        bool   `json:"enabled"`
		MaxConcurrency int    `json:"max_concurrency"`
		BatchSize      int    `json:"batch_size"`
		MergeMethod    string `json:"merge_method"`
	} `json:"settings"`
	Entries []struct {
		ID             string `json:"id"`
		PRNumber       int    `json:"pr_number"`
		HeadBranch     string `json:"head_branch"`
		SpeculativeSHA string `json:"speculative_sha"`
		Status         string `json:"status"`
		Position       int    `json:"position"`
		EnqueuedBy     string `json:"enqueued_by"`
	} `json:"entries"`
	TotalQueued  int `json:"total_queued"`
	TotalTesting int `json:"total_testing"`
}

func handlePRQueueCLI(client *APIClient, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: ox pr <queue|enqueue|dequeue|queue-ci> [args]")
	}
	sub := args[0]
	switch sub {
	case "queue":
		if len(args) < 2 {
			return fmt.Errorf("usage: ox pr queue <repo>")
		}
		repo := args[1]
		_, body, err := client.Request("GET", fmt.Sprintf("/api/v1/repos/%s/merge-queue", repo), nil)
		if err != nil {
			return err
		}
		var st queueStatusResponse
		_ = json.Unmarshal(body, &st)
		fmt.Printf("Merge Queue: %s (Concurrency: %d, Batch: %d, Method: %s)\n",
			repo, st.Settings.MaxConcurrency, st.Settings.BatchSize, st.Settings.MergeMethod)
		fmt.Printf("Active: %d testing, %d queued\n", st.TotalTesting, st.TotalQueued)
		fmt.Printf("%-4s %-8s %-16s %-12s %-14s %-16s\n", "POS", "PR", "BRANCH", "STATUS", "SPEC_SHA", "ENQUEUED_BY")
		fmt.Println(strings.Repeat("─", 75))
		for _, e := range st.Entries {
			specDisplay := e.SpeculativeSHA
			if len(specDisplay) > 10 {
				specDisplay = specDisplay[:10]
			}
			fmt.Printf("#%-3d #%-7d %-16s %-12s %-14s %-16s\n",
				e.Position, e.PRNumber, e.HeadBranch, e.Status, specDisplay, e.EnqueuedBy)
		}
		return nil

	case "enqueue":
		if len(args) < 3 {
			return fmt.Errorf("usage: ox pr enqueue <repo> <pr-number>")
		}
		repo := args[1]
		num, err := strconv.Atoi(args[2])
		if err != nil {
			return fmt.Errorf("invalid PR number: %s", args[2])
		}
		_, body, err := client.Request("POST", fmt.Sprintf("/api/v1/repos/%s/pulls/%d/enqueue", repo, num), nil)
		if err != nil {
			return err
		}
		var entry map[string]interface{}
		_ = json.Unmarshal(body, &entry)
		fmt.Printf("✓ Enqueued PR #%d into %s merge queue (Status: %v, Pos: %v, SpecSHA: %v)\n",
			num, repo, entry["status"], entry["position"], entry["speculative_sha"])
		return nil

	case "dequeue":
		if len(args) < 3 {
			return fmt.Errorf("usage: ox pr dequeue <repo> <pr-number>")
		}
		repo := args[1]
		num, err := strconv.Atoi(args[2])
		if err != nil {
			return fmt.Errorf("invalid PR number: %s", args[2])
		}
		_, _, err = client.Request("DELETE", fmt.Sprintf("/api/v1/repos/%s/pulls/%d/dequeue", repo, num), nil)
		if err != nil {
			return err
		}
		fmt.Printf("✓ Dequeued PR #%d from %s merge queue\n", num, repo)
		return nil

	case "queue-ci":
		if len(args) < 3 {
			return fmt.Errorf("usage: ox pr queue-ci <repo> <entry-id> [--pass|--fail] [--reason=\"...\"]")
		}
		repo := args[1]
		entryID := args[2]
		passed := true
		reason := ""
		for _, a := range args[3:] {
			if a == "--fail" {
				passed = false
			} else if strings.HasPrefix(a, "--reason=") {
				reason = strings.TrimPrefix(a, "--reason=")
			}
		}
		payload := map[string]interface{}{
			"entry_id":       entryID,
			"passed":         passed,
			"failure_reason": reason,
		}
		_, body, err := client.Request("POST", fmt.Sprintf("/api/v1/repos/%s/merge-queue/ci", repo), payload)
		if err != nil {
			return err
		}
		var res map[string]interface{}
		_ = json.Unmarshal(body, &res)
		fmt.Printf("✓ Delivered CI signal to merge queue entry %s: Status=%v\n", entryID, res["status"])
		return nil

	default:
		return fmt.Errorf("unknown queue sub-command: %s", sub)
	}
}
