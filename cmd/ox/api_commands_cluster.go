package main

import (
	"encoding/json"
	"fmt"
	"os"
	"text/tabwriter"
	"time"
)

type ClusterNodeRecord struct {
	NodeID            string    `json:"node_id"`
	Role              string    `json:"role"`
	Address           string    `json:"address"`
	SSHAddress        string    `json:"ssh_address"`
	Status            string    `json:"status"`
	ActiveConnections int       `json:"active_connections"`
	LastHeartbeat     time.Time `json:"last_heartbeat"`
}

type ClusterStateResponse struct {
	Term            int64               `json:"term"`
	LeaderID        string              `json:"leader_id"`
	LeaderAddress   string              `json:"leader_address"`
	TotalNodes      int                 `json:"total_nodes"`
	HealthyNodes    int                 `json:"healthy_nodes"`
	QuorumSize      int                 `json:"quorum_size"`
	IsQuorumHealthy bool                `json:"is_quorum_healthy"`
	Nodes           []ClusterNodeRecord `json:"nodes"`
}

func handleClusterCLI(client *APIClient, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: ox cluster <status|heartbeat|drain|elect|events>")
	}
	switch args[0] {
	case "status":
		stCode, resp, err := client.Request("GET", "/api/v1/cluster/status", nil)
		if err != nil {
			return err
		}
		if stCode != 200 {
			return fmt.Errorf("status query failed %d: %s", stCode, string(resp))
		}
		var st ClusterStateResponse
		if err := json.Unmarshal(resp, &st); err != nil {
			return err
		}
		fmt.Printf("Cluster Term:        %d\n", st.Term)
		fmt.Printf("Active Leader:       %s (%s)\n", st.LeaderID, st.LeaderAddress)
		fmt.Printf("Quorum Health:       %v (Quorum Size: %d, Healthy Nodes: %d/%d)\n", st.IsQuorumHealthy, st.QuorumSize, st.HealthyNodes, st.TotalNodes)
		fmt.Println()
		w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
		fmt.Fprintln(w, "NODE ID\tROLE\tADDRESS\tSSH ADDRESS\tSTATUS\tCONNS\t")
		fmt.Fprintln(w, "─────────────────────────────────────────────────────────────────────────────\t")
		for _, n := range st.Nodes {
			fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%d\t\n", n.NodeID, n.Role, n.Address, n.SSHAddress, n.Status, n.ActiveConnections)
		}
		return w.Flush()

	case "heartbeat":
		nodeID := "ox-node-local"
		if len(args) > 1 {
			nodeID = args[1]
		}
		payload := map[string]interface{}{
			"node_id":            nodeID,
			"address":            "127.0.0.1:8082",
			"ssh_address":        "127.0.0.1:2222",
			"role":               "follower",
			"status":             "healthy",
			"active_connections": 1,
		}
		stCode, resp, err := client.Request("POST", "/api/v1/cluster/nodes/heartbeat", payload)
		if err != nil {
			return err
		}
		if stCode != 200 {
			return fmt.Errorf("heartbeat failed %d: %s", stCode, string(resp))
		}
		fmt.Printf("✅ %s\n", string(resp))
		return nil

	case "drain":
		if len(args) < 2 {
			return fmt.Errorf("usage: ox cluster drain <node-id>")
		}
		nodeID := args[1]
		stCode, resp, err := client.Request("POST", "/api/v1/cluster/nodes/"+nodeID+"/drain", nil)
		if err != nil {
			return err
		}
		if stCode != 200 {
			return fmt.Errorf("drain failed %d: %s", stCode, string(resp))
		}
		fmt.Printf("✅ %s\n", string(resp))
		return nil

	case "elect":
		candidate := ""
		if len(args) > 1 {
			candidate = args[1]
		}
		payload := map[string]string{"candidate_id": candidate}
		stCode, resp, err := client.Request("POST", "/api/v1/cluster/election", payload)
		if err != nil {
			return err
		}
		if stCode != 200 {
			return fmt.Errorf("elect failed %d: %s", stCode, string(resp))
		}
		fmt.Printf("✅ Leader election completed: %s\n", string(resp))
		return nil

	case "events":
		stCode, resp, err := client.Request("GET", "/api/v1/cluster/events", nil)
		if err != nil {
			return err
		}
		if stCode != 200 {
			return fmt.Errorf("events failed %d: %s", stCode, string(resp))
		}
		fmt.Println(string(resp))
		return nil

	default:
		return fmt.Errorf("unknown cluster command: %s", args[0])
	}
}
