package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestOXCLIOrgIPAllowListCommands(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		p := r.URL.Path
		m := r.Method

		switch {
		case m == "GET" && p == "/api/v1/orgs/corp/ip-allow-list/settings":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"org_id":               "org_123",
				"enabled":              true,
				"allow_installed_apps": true,
			})
		case m == "GET" && p == "/api/v1/orgs/corp/ip-allow-list":
			_ = json.NewEncoder(w).Encode([]map[string]interface{}{
				{
					"id":         "ipal_101",
					"org_id":     "org_123",
					"cidr_block": "192.168.1.0/24",
					"name":       "Corporate VPN",
					"is_active":  true,
					"created_at": "2026-11-28T09:00:00Z",
				},
			})
		case m == "POST" && p == "/api/v1/orgs/corp/ip-allow-list":
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"id":         "ipal_102",
				"org_id":     "org_123",
				"cidr_block": "10.0.0.0/8",
				"name":       "Cloud VPC",
				"is_active":  true,
			})
		case m == "PUT" && p == "/api/v1/orgs/corp/ip-allow-list/settings":
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"org_id":  "org_123",
				"enabled": true,
			})
		case m == "POST" && p == "/api/v1/orgs/corp/ip-allow-list/evaluate":
			var req map[string]string
			_ = json.NewDecoder(r.Body).Decode(&req)
			allowed := req["client_ip"] == "192.168.1.50"
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"allowed":      allowed,
				"client_ip":    req["client_ip"],
				"matched_cidr": "192.168.1.0/24",
				"reason":       "evaluation test",
			})
		case m == "DELETE" && p == "/api/v1/orgs/corp/ip-allow-list/ipal_101":
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"deleted": true})
		default:
			http.NotFound(w, r)
		}
	}))
	defer ts.Close()

	client := &APIClient{BaseURL: ts.URL, Token: "dummy", HTTPClient: ts.Client()}

	// 1. ox org ip-allow-list list corp
	if err := handleOrgCLI(client, []string{"ip-allow-list", "list", "corp"}); err != nil {
		t.Fatalf("ox org ip list failed: %v", err)
	}

	// 2. ox org ip-allow-list add corp 10.0.0.0/8 --name="Cloud VPC"
	if err := handleOrgCLI(client, []string{"ip-allow-list", "add", "corp", "10.0.0.0/8", "--name=Cloud VPC"}); err != nil {
		t.Fatalf("ox org ip add failed: %v", err)
	}

	// 3. ox org ip-allow-list enable corp
	if err := handleOrgCLI(client, []string{"ip-allow-list", "enable", "corp"}); err != nil {
		t.Fatalf("ox org ip enable failed: %v", err)
	}

	// 4. ox org ip-allow-list check corp 192.168.1.50 (Allowed)
	if err := handleOrgCLI(client, []string{"ip-allow-list", "check", "corp", "192.168.1.50"}); err != nil {
		t.Fatalf("ox org ip check allowed failed: %v", err)
	}

	// 5. ox org ip-allow-list check corp 172.16.1.1 (Denied)
	if err := handleOrgCLI(client, []string{"ip-allow-list", "check", "corp", "172.16.1.1"}); err != nil {
		t.Fatalf("ox org ip check denied failed: %v", err)
	}

	// 6. ox org ip-allow-list remove corp ipal_101
	if err := handleOrgCLI(client, []string{"ip-allow-list", "remove", "corp", "ipal_101"}); err != nil {
		t.Fatalf("ox org ip remove failed: %v", err)
	}
}
