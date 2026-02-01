# Project 2 — Implement a Fault-Tolerant Distributed Service with gRPC

## General Objective

Design, implement, and evaluate a distributed service based on **gRPC** that is resilient to network and node failures. The system must demonstrate scalability, data persistence, and self-healing mechanisms.

---

## Phase 1 — Problem Definition & Requirements

**Steps:**

1.  **Define Service Scope:**
    - Determine the functionality: CRUD, Task Queue, Key-Value Store, Transaction processing, or a specific domain service.
2.  **Define Failure Conditions & Tolerance Criteria:**
    - Tolerance for $n$ node failures out of a total of $N$.
    - Define RPO (Recovery Point Objective) and RTO (Recovery Time Objective) limits (e.g., RTO < 30s).
3.  **Define Service Level Objectives (SLOs):**
    - Example: Latency p95 < X ms, Availability > 99.9%.
4.  **Define gRPC APIs:**
    - Determine RPC types (Unary vs. Streaming) and Protocol Buffers contracts.
5.  **Select Implementation Language:**
    - Typically Go, Java, or Python. **Go is recommended** for its performance and concurrency handling in gRPC.
6.  **Determine Execution Environment:**
    - Bare VM, Docker, or Kubernetes.
    - **Recommendation:** Kubernetes (for evaluating fault tolerance and autoscaling).

**Deliverables:** Requirements document, SLO/SLA definitions, initial `.proto` file.

---

## Phase 2 — General Architecture Design

**Key Considerations:**

- **Architectural Model:** Choose a common pattern:
  - Stateless frontends + Stateful backends (replicated).
  - Leader-Follower (Single Leader) with consensus for state (Raft/etcd).
  - Partitioned/Sharded services with replication per shard.
- **State Coordination Mechanism:** Use an external consensus store (etcd/Consul/ZooKeeper) or implement an internal library (Raft/Paxos).
- **Service Discovery & Load Balancing:** gRPC client LB, Envoy Proxy, or Kubernetes Service.
- **Data Model & Persistence:** Offload to a distributed DB (Cassandra, CockroachDB) or use Local Storage + Replication.

**Suggested Tools:**

- **Language:** Go (gRPC-Go) or Java (gRPC-Java).
- **Coordination:** etcd or HashiCorp Consul.
- **Consensus Library:** etcd/raft, Hashicorp Raft.
- **Proxy/LB:** Envoy, gRPC client load balancer, Kubernetes Service.
- **Orchestration:** Docker + Kubernetes.
- **Observability:** Prometheus + Grafana (Metrics), Jaeger (Tracing), Loki/EFK (Logs).

**Deliverables:** Architecture diagram, selection of replication/consensus method, API design.

---

## Phase 3 — API Definition (Proto) & Skeleton

**Example:** A simple Key-Value service with Unary and Streaming RPCs.

```protobuf
syntax = "proto3";

package kv;

service KVService {
  rpc Put(PutRequest) returns (PutResponse);
  rpc Get(GetRequest) returns (GetResponse);
  // Server stream for watch notifications
  rpc Watch(WatchRequest) returns (stream WatchEvent);
}

message PutRequest {
  string key = 1;
  bytes value = 2;
}

message PutResponse {
  bool ok = 1;
  string leader = 2; // optional: indicates which node handled the write
}

message GetRequest {
  string key = 1;
}

message GetResponse {
  bytes value = 1;
  bool found = 2;
}

message WatchRequest {
  string key_prefix = 1;
}

message WatchEvent {
  string key = 1;
  bytes value = 2;
  int64 timestamp = 3;
}
```

**Deliverables:** `kv.proto` file and generated stubs for the selected language.

---

## Phase 4 — Core Implementation

**Key Steps:**

1.  **Project Scaffolding:** Generate gRPC code (`protoc` + plugins).
2.  **Implement Service Logic:**
    - **Stateful Strategy:** Choose storage and replication.
      - _Leader-based:_ Only the leader accepts writes; followers replicate (Log replication via Raft).
      - _Leaderless (Quorum):_ Use a distributed DB or implement Quorum Read/Write logic.
3.  **Implement Coordination Mechanism:**
    - Use **etcd** for leader election and shared config, OR implement a **Raft library** for log replication.
4.  **Health Checks:** Implement Readiness/Liveness endpoints for Kubernetes.
5.  **Resilience Implementation:**
    - **Retry & Backoff:** Client-side retries with exponential backoff.
    - **Idempotency:** Ensure `Put` requests use a client-generated `request-id` to prevent duplicate writes.
    - **Timeouts & Circuit Breakers:** Define logical timeouts and implement circuit breakers (e.g., using `go-resilience` or Hystrix patterns).

**Sample Code Structure (Go):**

- `cmd/server/main.go`
- `internal/kv/service.go`
- `internal/storage/raftstore.go` (if using Raft)
- `internal/health/health.go`

**Deliverables:** Basic gRPC server handling Get/Put requests with health checks.

---

## Phase 5 — Enhancing Fault Tolerance

**Critical Mechanisms:**

1.  **Replication & Consensus:**
    - Use **Raft** (etcd/Hashicorp raft) for Strong Consistency.
    - Use **Quorum Replication** for Eventual Consistency.
    - Define replica count and quorum size (e.g., 3 replicas → write quorum = 2).
2.  **Leader Election & Failover:**
    - Automate leader election via etcd or Raft.
    - Ensure fast failover and reconfiguration.
3.  **State Transfer & Recovery:**
    - Implement **Snapshotting** to quickly bootstrap new followers.
    - Implement Log Compaction and Retention.
4.  **Client-side Resilience:**
    - Exponential Backoff + Retry, Circuit Breaker.
    - **Hedging:** Sending parallel RPCs to multiple replicas to reduce tail latency.
5.  **Graceful Shutdown & Draining:**
    - Server must stop accepting new requests and drain pending requests during shutdown/upgrades.
6.  **Partition Tolerance (CAP Theorem):**
    - Make a decision: If Consistency is critical → sacrifice Availability during partitions (or vice versa).
7.  **Data Durability:**
    - Use `fsync`/flush to disk or rely on a reliable distributed DB.

**Deliverables:** Documentation of system behavior during failures (node crash, network partition, disk full) and mitigation strategies.

---

## Phase 6 — Testing & Fault Injection

**Steps:**

1.  **Unit & Integration Tests:** For service logic and storage.
2.  **Stress & Load Testing:** Use tools like `wrk` or `ghz` (gRPC load tester) to measure latency, throughput, and error rates.
3.  **Fault Tolerance Scenarios:**
    - Kill the Leader node.
    - Network partition between a subset of nodes.
    - Inject Network Latency.
    - Simulate Slow Disk or Disk Full.
4.  **Chaos Engineering:** If using Kubernetes, use **Chaos Mesh** or **LitmusChaos** to automate fault injection.
5.  **Performance Under Failure:** Measure RTO, Data Loss (if eventual consistency), and Replication Lag.

**Deliverables:** Test reports, Latency/Throughput graphs, Failover results (RTO, data loss).

---

## Phase 7 — Observability & Monitoring

**Tools & Implementation:**

- **Metrics:** Prometheus metrics from the gRPC server (Latency histograms, RPC counts, Error counts, Follower lag, Leader changes).
- **Tracing:** OpenTelemetry/Jaeger to track the request path (crucial for cross-service debugging).
- **Logging:** Structured logs (JSON) with Correlation IDs (`trace_id`, `request_id`).
- **Dashboards:** Grafana dashboards for RPC latency, Success rate, Replication lag, Cluster health.
- **Alerting:** Rules for critical events (e.g., Leader flapping, Replication lag > threshold, Error rate spikes).

**Deliverables:** List of metrics, Grafana Dashboard JSON, Alert rules.

---

## Phase 8 — Deployment & Orchestration

**Options:**

- **Kubernetes (Recommended):**
  - Use **StatefulSet** for stateful replicas with PersistentVolumes (PVs).
  - Use **Headless Service** for stable network identities and DNS discovery.
  - Use **Init Containers** for snapshot restoration/bootstrapping.
- **Service Mesh:** (Optional) Envoy/Istio for advanced routing, mTLS, and observability.

**Kubernetes Objects:**

- `StatefulSet`: For managing replicas.
- `Headless Service`: For DNS discovery.
- `Readiness/Liveness Probes`: gRPC health probe or HTTP endpoint.
- `PodDisruptionBudget`: To maintain availability during voluntary disruptions.

**Deliverables:** Manifests or Helm Chart, Cluster deployment guide.

---

## Phase 9 — CI/CD, Versioning & Operations

**Steps:**

1.  **Pipeline:** Build → Test → Image Build → Push → Kubernetes Deploy.
2.  **GitOps:** Use ArgoCD or Flux.
3.  **Deployment Strategy:** Canary or Blue-Green deployment for zero-downtime updates.
4.  **Post-Deploy:** Automated integration tests.
5.  **Versioning:** gRPC proto versioning (backward/forward compatibility) and API change guidelines (Major/Minor).

**Deliverables:** CI Pipeline (e.g., GitHub Actions), GitOps config, Rollout playbook.

---

## Phase 10 — Final Evaluation, Documentation & Presentation

**Presentation Requirements:**

1.  **Architecture & Design Report:** Justification for choices (Consistency model, Replication strategy).
2.  **Performance & Fault Tolerance Results:** Graphs + Analysis.
3.  **Live Demo:**
    - Read/Write operations before failover.
    - Simulate a crash and observe Failover + Recovery.
    - Show Metrics/Traces in Grafana/Jaeger.
4.  **Repository:** Code, Proto, Manifests/Helm, Test scripts, Reports.
5.  **Runbooks:** Instructions for recovering from specific errors.

### Tips & Best Practices

- **Consistency:** If you need Strong Consistency, use Raft (etcd/CockroachDB).
- **Latency:** If latency is critical and Eventual Consistency is acceptable, consider Leaderless/Quorum designs with conflict resolution.
- **Idempotency:** Always implement idempotency for write operations.
- **Security:** Use TLS + mTLS between services.
- **Internal Metrics:** Monitor "Replication Lag" and "Applied Index" (Raft)—these often warn of issues before clients see errors.

### Final Artifacts

- **Git Repository:** Service code, proto files, scripts.
- **Helm Chart / K8s Manifests:** StatefulSet, Service, PVs, RBAC.
- **Setup Guide (README):** + Demo scripts.
- **Test Results:** Load & Chaos testing graphs.
- **Dashboards:** Exported JSON for Grafana and sample Jaeger traces.
- **Documentation:** Runbooks and SLO report.
