package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

type auditStreamRecord struct {
	ID          string `json:"id"`
	OrgID       string `json:"org_id"`
	Name        string `json:"name"`
	StreamType  string `json:"stream_type"`
	EndpointURL string `json:"endpoint_url"`
	Enabled     bool   `json:"enabled"`
	CreatedAt   string `json:"created_at"`
}

type auditDeliveryRecord struct {
	ID          string `json:"id"`
	EventID     string `json:"event_id"`
	Action      string `json:"action"`
	StatusCode  int    `json:"status_code"`
	Success     bool   `json:"success"`
	ErrorMsg    string `json:"error_msg,omitempty"`
	DeliveredAt string `json:"delivered_at"`
}

func handleAuditStreamCLI(client *APIClient, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: ox org audit-stream <list|create|test|deliveries|delete> <org-slug> [args]")
	}
	action := args[0]
	switch action {
	case "list":
		if len(args) < 2 {
			return fmt.Errorf("usage: ox org audit-stream list <org-slug>")
		}
		slug := args[1]
		_, body, err := client.Request("GET", "/api/v1/orgs/"+slug+"/audit-streams", nil)
		if err != nil {
			return err
		}
		var list []auditStreamRecord
		_ = json.Unmarshal(body, &list)
		fmt.Printf("Audit Streams for organization: %s\n", slug)
		fmt.Printf("%-36s %-20s %-12s %-8s %s\n", "STREAM_ID", "NAME", "TYPE", "ENABLED", "ENDPOINT")
		fmt.Println(strings.Repeat("─", 96))
		for _, s := range list {
			fmt.Printf("%-36s %-20s %-12s %-8v %s\n", s.ID, s.Name, s.StreamType, s.Enabled, s.EndpointURL)
		}
		return nil

	case "create":
		if len(args) < 4 {
			return fmt.Errorf("usage: ox org audit-stream create <org-slug> <name> <endpoint-url> [stream-type] [hmac-secret]")
		}
		slug := args[1]
		name := args[2]
		endpoint := args[3]
		sType := "webhook"
		if len(args) >= 5 {
			sType = args[4]
		}
		secret := ""
		if len(args) >= 6 {
			secret = args[5]
		}
		payload := map[string]interface{}{
			"name":         name,
			"endpoint_url": endpoint,
			"stream_type":  sType,
			"hmac_secret":  secret,
		}
		_, body, err := client.Request("POST", "/api/v1/orgs/"+slug+"/audit-streams", payload)
		if err != nil {
			return err
		}
		var as auditStreamRecord
		_ = json.Unmarshal(body, &as)
		fmt.Printf("✓ Created Audit Stream '%s' (id: %s, type: %s)\n", as.Name, as.ID, as.StreamType)
		return nil

	case "test":
		if len(args) < 3 {
			return fmt.Errorf("usage: ox org audit-stream test <org-slug> <stream-id>")
		}
		slug := args[1]
		id := args[2]
		_, body, err := client.Request("POST", "/api/v1/orgs/"+slug+"/audit-streams/"+id+"/test", nil)
		if err != nil {
			return err
		}
		var res struct {
			Success    bool   `json:"success"`
			StatusCode int    `json:"status_code"`
			EventID    string `json:"event_id"`
			Error      string `json:"error,omitempty"`
		}
		_ = json.Unmarshal(body, &res)
		if res.Success {
			fmt.Printf("✓ Audit Stream Test Delivered Successfully (HTTP %d, EventID: %s)\n", res.StatusCode, res.EventID)
		} else {
			fmt.Printf("❌ Audit Stream Test Failed (HTTP %d: %s)\n", res.StatusCode, res.Error)
		}
		return nil

	case "deliveries":
		if len(args) < 3 {
			return fmt.Errorf("usage: ox org audit-stream deliveries <org-slug> <stream-id>")
		}
		slug := args[1]
		id := args[2]
		_, body, err := client.Request("GET", "/api/v1/orgs/"+slug+"/audit-streams/"+id+"/deliveries?limit=20", nil)
		if err != nil {
			return err
		}
		var list []auditDeliveryRecord
		_ = json.Unmarshal(body, &list)
		fmt.Printf("Recent Deliveries for Stream %s:\n", id)
		fmt.Printf("%-24s %-20s %-8s %-8s %s\n", "EVENT_ID", "ACTION", "STATUS", "SUCCESS", "DELIVERED_AT")
		fmt.Println(strings.Repeat("─", 80))
		for _, d := range list {
			fmt.Printf("%-24s %-20s %-8d %-8v %s\n", d.EventID, d.Action, d.StatusCode, d.Success, d.DeliveredAt)
		}
		return nil

	case "delete":
		if len(args) < 3 {
			return fmt.Errorf("usage: ox org audit-stream delete <org-slug> <stream-id>")
		}
		slug := args[1]
		id := args[2]
		_, _, err := client.Request("DELETE", "/api/v1/orgs/"+slug+"/audit-streams/"+id, nil)
		if err != nil {
			return err
		}
		fmt.Printf("✓ Deleted Audit Stream '%s' for organization %s\n", id, slug)
		return nil

	default:
		return fmt.Errorf("unknown audit-stream action: %s", action)
	}
}
