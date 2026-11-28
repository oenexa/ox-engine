package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

type scimTokenRecord struct {
	ID           string `json:"id"`
	OrgID        string `json:"org_id"`
	Name         string `json:"name"`
	TokenPreview string `json:"token_preview"`
	CreatedAt    string `json:"created_at"`
	ExpiresAt    string `json:"expires_at"`
}

type scimUserRecord struct {
	ID         string `json:"id"`
	ExternalID string `json:"externalId"`
	UserName   string `json:"userName"`
	Active     bool   `json:"active"`
}

type scimListUsersResponse struct {
	TotalResults int              `json:"totalResults"`
	Resources    []scimUserRecord `json:"Resources"`
}

func handleSCIMCLI(client *APIClient, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: ox org scim <tokens|token-create|token-revoke|users> <org-slug> [args]")
	}
	action := args[0]
	switch action {
	case "tokens":
		if len(args) < 2 {
			return fmt.Errorf("usage: ox org scim tokens <org-slug>")
		}
		slug := args[1]
		_, body, err := client.Request("GET", "/api/v1/orgs/"+slug+"/scim/tokens", nil)
		if err != nil {
			return err
		}
		var list []scimTokenRecord
		_ = json.Unmarshal(body, &list)
		fmt.Printf("SCIM Tokens for organization: %s\n", slug)
		fmt.Printf("%-24s %-20s %-16s %-12s\n", "ID", "NAME", "PREVIEW", "EXPIRES")
		fmt.Println(strings.Repeat("─", 80))
		for _, t := range list {
			exp := t.ExpiresAt
			if len(exp) > 10 {
				exp = exp[:10]
			}
			fmt.Printf("%-24s %-20s %-16s %-12s\n", t.ID, t.Name, t.TokenPreview, exp)
		}
		return nil

	case "token-create":
		if len(args) < 2 {
			return fmt.Errorf("usage: ox org scim token-create <org-slug> [name] [days]")
		}
		slug := args[1]
		name := "scim-token"
		if len(args) >= 3 {
			name = args[2]
		}
		days := 365
		payload := map[string]interface{}{"name": name, "days": days}
		_, body, err := client.Request("POST", "/api/v1/orgs/"+slug+"/scim/tokens", payload)
		if err != nil {
			return err
		}
		var res struct {
			Token    string          `json:"token"`
			Metadata scimTokenRecord `json:"metadata"`
		}
		_ = json.Unmarshal(body, &res)
		fmt.Printf("✓ Created SCIM Token: %s (id: %s)\n", res.Metadata.Name, res.Metadata.ID)
		fmt.Printf("Token Secret: %s\n", res.Token)
		fmt.Printf("SCIM Base URL: %s/api/v1/scim/v2/organizations/%s\n", client.BaseURL, slug)
		return nil

	case "token-revoke":
		if len(args) < 3 {
			return fmt.Errorf("usage: ox org scim token-revoke <org-slug> <token-id>")
		}
		slug := args[1]
		id := args[2]
		_, _, err := client.Request("DELETE", "/api/v1/orgs/"+slug+"/scim/tokens/"+id, nil)
		if err != nil {
			return err
		}
		fmt.Printf("✓ Revoked SCIM Token '%s' for organization %s\n", id, slug)
		return nil

	case "users":
		if len(args) < 2 {
			return fmt.Errorf("usage: ox org scim users <org-slug>")
		}
		slug := args[1]
		_, body, err := client.Request("GET", "/api/v1/scim/v2/organizations/"+slug+"/Users?count=50", nil)
		if err != nil {
			return err
		}
		var res scimListUsersResponse
		_ = json.Unmarshal(body, &res)
		fmt.Printf("SCIM Provisioned Users for %s (Total: %d)\n", slug, res.TotalResults)
		fmt.Printf("%-36s %-28s %-16s %-8s\n", "SCIM_ID", "USERNAME", "EXTERNAL_ID", "ACTIVE")
		fmt.Println(strings.Repeat("─", 94))
		for _, u := range res.Resources {
			fmt.Printf("%-36s %-28s %-16s %-8v\n", u.ID, u.UserName, u.ExternalID, u.Active)
		}
		return nil

	default:
		return fmt.Errorf("unknown scim action: %s", action)
	}
}
