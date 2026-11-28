# S20 / M20 Milestone Benchmark: Air-Gapped High-Availability (HA) Clustering & Active-Active Go SSH Daemon Load Balancing

**Milestone:** M20 / S20  
**Target Feature:** `OX-EXT-004` / `OX-066`  
**GitHub Reference:** GitHub Enterprise Server (GHES) High Availability & Active-Active Clustering (`ghe-cluster-status`, `ghe-cluster-config`, Nomad/Consul topology, Active-Active SSH routing)  
**Security Standard:** Sovereign Air-Gapped Banking Resilience, FIPS 140-3 Zero-Internet Protocol, Split-Brain Prevention (Raft Quorum \((N/2)+1\))

---

## 1. GitHub Enterprise Architecture vs Oenexa Hub Implementation

| Dimension | GitHub Enterprise Server (GHES) | Oenexa Hub (`ox-platform`) Native Implementation |
|---|---|---|
| **Consul / Raft Consensus** | Proprietary orchestration (`ghe-cluster-status`), external HashiCorp Consul / Nomad agents | **Pure Native Go Raft-style Consensus Engine** (`ox-repository/internal/cluster`) with term evaluation, heartbeat lease tracking, and quorum election |
| **Air-Gapped Isolation** | Requires offline air-gapped ISOs and bundle licenses | **Strict Zero-External-Network Requirement**: Operates without external DNS or internet reachability |
| **Cluster Topology & Roles** | Leader (Primary), Replica (Warm Standby), Routing Node | **Three-Tier Dynamic Roles**: `leader`, `follower`, `standby` with automated failover lease timeout (< 3s) |
| **Active-Active SSH Routing** | HAProxy + Git backend daemon | **Native Go SSH Daemon Load Balancing Awareness**: Nodes broadcast connection saturation and route ingress Git SSH traffic |
| **Maintenance Draining** | `ghe-cluster-maintenance -d` | **Audited Connection Draining API & CLI**: `ox cluster drain <node-id>` with zero dropped in-flight pushes |
| **Data Persistence** | DRBD or shared disk volumes | **PostgreSQL 18 Transactional Node Registry & Event Ledger** (`cluster_nodes`, `cluster_events`) |

---

## 2. Parity Test Cases & Verification Gate
1. **`TC-M20-01` (Unit & Consensus):** Quorum leader election with split-brain prevention, heartbeat lease validation, and graceful node state transition (`healthy` -> `draining` -> `offline`).
2. **`TC-M20-02` (HTTP Endpoints):** `GET /api/v1/cluster/status`, `POST /api/v1/cluster/nodes/heartbeat`, `POST /api/v1/cluster/nodes/{id}/drain`, and `POST /api/v1/cluster/election`.
3. **`TC-M20-03` (CLI Integration):** `ox cluster status`, `ox cluster heartbeat`, `ox cluster drain`, `ox cluster elect`.
4. **`TC-M20-04` (Live 4-Service E2E):** Verification through live gateway proxy with real PostgreSQL 18 and Redis 7 under loopback isolation (`127.0.0.1`).
