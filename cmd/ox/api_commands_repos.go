package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

func handleRepoCollaboratorCLI(client *APIClient, args []string) error {
	if len(args) < 2 {
		return fmt.Errorf("usage: ox repo collaborator <list|add|remove> <repo> [user] [--perm=read|write|admin]")
	}
	action := args[0]
	repo := args[1]
	switch action {
	case "list":
		_, body, err := client.Request("GET", fmt.Sprintf("/api/v1/repos/%s/collaborators", repo), nil)
		if err != nil {
			return err
		}
		var list []map[string]interface{}
		_ = json.Unmarshal(body, &list)
		fmt.Printf("%-24s %-12s %-24s\n", "USER", "PERMISSION", "ADDED AT")
		fmt.Println(strings.Repeat("─", 65))
		for _, c := range list {
			u, _ := c["user_id"].(string)
			p, _ := c["permission"].(string)
			ca, _ := c["created_at"].(string)
			fmt.Printf("%-24s %-12s %-24s\n", u, p, ca)
		}
		return nil

	case "add":
		if len(args) < 3 {
			return fmt.Errorf("usage: ox repo collaborator add <repo> <user> [--perm=write]")
		}
		user := args[2]
		perm := "write"
		for _, a := range args[3:] {
			if strings.HasPrefix(a, "--perm=") {
				perm = strings.TrimPrefix(a, "--perm=")
			}
		}
		payload := map[string]string{"permission": perm}
		_, _, err := client.Request("PUT", fmt.Sprintf("/api/v1/repos/%s/collaborators/%s", repo, user), payload)
		if err != nil {
			return err
		}
		fmt.Printf("✓ Added collaborator %s to %s (permission: %s)\n", user, repo, perm)
		return nil

	case "remove":
		if len(args) < 3 {
			return fmt.Errorf("usage: ox repo collaborator remove <repo> <user>")
		}
		user := args[2]
		_, _, err := client.Request("DELETE", fmt.Sprintf("/api/v1/repos/%s/collaborators/%s", repo, user), nil)
		if err != nil {
			return err
		}
		fmt.Printf("✓ Removed collaborator %s from %s\n", user, repo)
		return nil

	default:
		return fmt.Errorf("unknown collaborator action: %s (choose list, add, remove)", action)
	}
}

func handleRepoLFSCLI(client *APIClient, args []string) error {
	if len(args) < 2 || args[0] != "list" {
		return fmt.Errorf("usage: ox repo lfs list <repo>")
	}
	repo := args[1]
	_, body, err := client.Request("GET", fmt.Sprintf("/api/v1/repos/%s/info/lfs/objects", repo), nil)
	if err != nil {
		return err
	}
	var list []map[string]interface{}
	_ = json.Unmarshal(body, &list)
	fmt.Printf("%-64s %-12s\n", "OID (SHA-256)", "SIZE (BYTES)")
	fmt.Println(strings.Repeat("─", 80))
	for _, obj := range list {
		oid, _ := obj["oid"].(string)
		sz := obj["size_bytes"]
		fmt.Printf("%-64s %-12v\n", oid, sz)
	}
	return nil
}

func handleRepoStorageCLI(client *APIClient, args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: ox repo storage <repo>")
	}
	repo := args[0]
	_, body, err := client.Request("GET", fmt.Sprintf("/api/v1/repos/%s/storage", repo), nil)
	if err != nil {
		return err
	}
	var res map[string]interface{}
	_ = json.Unmarshal(body, &res)
	fmt.Printf("Storage Usage for %s:\n", repo)
	fmt.Printf(" • Total Storage:   %v bytes\n", res["total_bytes"])
	fmt.Printf(" • LFS Storage:     %v bytes\n", res["lfs_bytes"])
	fmt.Printf(" • Account Quota:   %v MB\n", res["max_storage_mb"])
	fmt.Printf(" • Percent Used:    %v\n", res["percent_used"])
	return nil
}
