# Project Context

## Purpose

Design, implement, and evaluate a **fault-tolerant distributed service** based on **gRPC** that is resilient to network and node failures. The system demonstrates scalability, data persistence, and self-healing mechanisms through replication, consensus, and automated failover.

**Primary Goals:**
- Implement a distributed Key-Value Store (or similar CRUD service) using gRPC
- Achieve strong consistency through Raft consensus or leader-follower replication
- Demonstrate resilience to node failures (tolerance for n failures out of N nodes)
- Meet defined SLOs: Latency p95 < X ms, Availability > 99.9%, RTO < 30s
- Deploy to Kubernetes with observability and chaos testing

## Tech Stack

### Core Technologies
- **Language:** Go (recommended for gRPC performance and concurrency)
- **RPC Framework:** gRPC with Protocol Buffers (proto3)
- **Consensus/Coordination:** etcd, HashiCorp Raft, or HashiCorp Consul
- **Container Runtime:** Docker
- **Orchestration:** Kubernetes (StatefulSets, Headless Services, PersistentVolumes)

### Observability & Testing
- **Metrics:** Prometheus + Grafana
- **Tracing:** OpenTelemetry + Jaeger
- **Logging:** Structured JSON logs with correlation IDs
- **Load Testing:** `ghz` (gRPC load tester)
- **Chaos Engineering:** Chaos Mesh or LitmusChaos

### Optional/Advanced
- **Service Mesh:** Envoy or Istio (for mTLS, advanced routing)
- **Load Balancing:** gRPC client-side LB or Envoy Proxy
- **CI/CD:** GitHub Actions, ArgoCD, or Flux (GitOps)
- **Database:** Optionally offload to CockroachDB or Cassandra (if not implementing internal storage)

## Project Conventions

### Code Style

**Go Conventions:**
- Follow standard Go formatting: `gofmt`, `goimports`
- Use `golangci-lint` for linting
- Package structure:
  ```
  cmd/server/         # Server entry point
  internal/kv/        # Service implementation
  internal/storage/   # Raft/storage layer
  internal/health/    # Health checks
  pkg/api/            # Generated protobuf code
  proto/              # .proto definitions
  ```
- Naming:
  - Interfaces: `Storage`, `ConsensusEngine`
  - Implementations: `RaftStore`, `EtcdCoordinator`
  - gRPC services: `KVService`, `HealthService`
  - Use camelCase for proto field names (converts to snake_case in JSON)

**Protobuf Conventions:**
- Use `proto3` syntax
- Package naming: `package kv;` (lowercase, single word preferred)
- Service naming: `service KVService { ... }`
- Include version in package when needed: `package kv.v1;`
- Message naming: PascalCase (e.g., `PutRequest`, `GetResponse`)
- Field naming: snake_case (e.g., `key_prefix`, `request_id`)

### Architecture Patterns

**Consistency Model:**
- Default to **Strong Consistency** using Raft consensus
- Leader-based writes with log replication to followers
- Reads can be served from leader (linearizable) or followers (stale reads with bound)

**Replication Strategy:**
- Minimum 3 replicas for quorum (write quorum = 2)
- Leader election via Raft or etcd
- Fast failover on leader crash (< 5-10 seconds)

**Resilience Patterns:**
- **Idempotency:** All write operations must use client-generated `request_id` to prevent duplicates
- **Retry with Exponential Backoff:** Clients retry failed requests with jitter
- **Circuit Breaker:** Prevent cascading failures (optional, if using libraries like `go-resilience`)
- **Graceful Shutdown:** Drain in-flight requests before stopping
- **Hedging:** Send parallel RPCs to multiple replicas to reduce tail latency (advanced)

**State Management:**
- Use Raft log for state machine replication
- Implement snapshotting for fast bootstrap of new replicas
- Log compaction to manage disk usage
- `fsync` to disk for durability

**Service Discovery:**
- Kubernetes Headless Service for DNS-based discovery
- Stable pod identities via StatefulSet (e.g., `kv-0.kv-service.default.svc.cluster.local`)

### Testing Strategy

**Unit Tests:**
- Test service logic independently of gRPC transport
- Mock storage and consensus layers
- Target: >80% code coverage

**Integration Tests:**
- Test full gRPC client-server interaction
- Use in-memory storage or ephemeral etcd for CI
- Verify idempotency and retry behavior

**Fault Tolerance Tests:**
- Kill leader node and verify failover time (RTO)
- Simulate network partitions (split-brain scenarios)
- Inject network latency and packet loss
- Simulate disk full or slow disk I/O
- Measure replication lag during failures

**Load & Stress Tests:**
- Use `ghz` to generate sustained load (e.g., 1000 RPS)
- Measure p50, p95, p99 latency under load
- Test throughput limits (requests/sec)

**Chaos Engineering:**
- Use Chaos Mesh to automate pod kills, network faults
- Run chaos experiments in non-prod Kubernetes cluster
- Validate system recovers without data loss

### Git Workflow

**Branching Strategy:**
- `main` branch: stable, deployable code
- Feature branches: `feature/add-watch-api`, `fix/leader-election-bug`
- Merge via Pull Requests with required reviews

**Commit Conventions:**
- Follow Conventional Commits style:
  - `feat: add Watch RPC for key change notifications`
  - `fix: prevent duplicate writes on retry`
  - `refactor: extract Raft logic into storage package`
  - `test: add chaos test for network partition`
  - `docs: update architecture diagram`
- Reference issues/tasks: `feat: implement Put RPC (#12)`

**PR Requirements:**
- All tests must pass (unit, integration)
- Code review by at least one peer
- Update relevant OpenSpec specs if behavior changes

## Domain Context

**Distributed Systems Concepts:**
- **CAP Theorem:** This system prioritizes Consistency + Partition Tolerance (CP), sacrificing Availability during network partitions
- **Raft Consensus:** Understand leader election, log replication, and term numbers
- **RPO/RTO:**
  - Recovery Point Objective (RPO): Maximum acceptable data loss (target: 0 for strong consistency)
  - Recovery Time Objective (RTO): Time to recover from failure (target: < 30s)
- **Quorum:** Majority of replicas must acknowledge writes (e.g., 2 out of 3)
- **State Machine Replication:** Raft log entries represent deterministic operations applied to all replicas

**gRPC Specifics:**
- **Unary RPC:** Single request, single response (e.g., `Put`, `Get`)
- **Server Streaming RPC:** Single request, stream of responses (e.g., `Watch`)
- **Client/Bidirectional Streaming:** Advanced use cases (optional for this project)
- **Health Checks:** Use gRPC Health Checking Protocol for liveness/readiness probes

**Kubernetes Concepts:**
- **StatefulSet:** Manages stateful pods with stable network identities and persistent storage
- **Headless Service:** Provides DNS records for individual pods (no load balancing)
- **PersistentVolume (PV) / PersistentVolumeClaim (PVC):** Durable storage for Raft logs and snapshots
- **PodDisruptionBudget:** Ensures minimum replicas available during voluntary disruptions (e.g., node drains)

## Important Constraints

**Consistency Requirements:**
- Must guarantee strong consistency for writes (linearizability)
- No data loss on single node failure (quorum replication)
- Tolerate n failures where n < N/2 (e.g., 1 failure in 3-node cluster)

**Performance Targets:**
- Latency p95 < 50ms (adjust based on testing)
- Throughput > 1000 writes/sec (adjust based on testing)
- Availability > 99.9% (excluding maintenance windows)
- RTO < 30 seconds after leader failure

**Operational Constraints:**
- Must run in Kubernetes (not bare metal)
- Must support graceful shutdown (no abrupt termination of in-flight requests)
- Must expose Prometheus metrics for monitoring
- Must support zero-downtime deployments (e.g., rolling updates)

**Security:**
- TLS for client-server communication (strongly recommended)
- mTLS for server-to-server replication (optional but recommended)
- No secrets in logs or metrics

**Development Constraints:**
- Keep implementations simple and understandable (< 100 lines per function when possible)
- Avoid premature optimization; measure first
- Prefer boring, proven patterns over novel approaches

## External Dependencies

**Consensus & Coordination:**
- **etcd:** Used for leader election and shared configuration (if not implementing Raft internally)
  - Endpoint: `etcd-client.default.svc.cluster.local:2379`
  - API: etcd v3 client API
- **HashiCorp Raft:** Go library for implementing Raft consensus internally
  - Import: `github.com/hashicorp/raft`

**Observability:**
- **Prometheus:** Metrics collection (deployed in Kubernetes cluster)
  - Scrape endpoint: `/metrics` on service port
  - Export: gRPC request counts, latency histograms, replication lag, leader changes
- **Jaeger:** Distributed tracing
  - Agent: `jaeger-agent.observability.svc.cluster.local:6831`
  - Use OpenTelemetry SDK for trace propagation
- **Grafana:** Dashboards
  - Datasource: Prometheus
  - Pre-built dashboards for RPC latency, error rates, cluster health

**Kubernetes APIs:**
- Kubernetes API server for health checks, pod lifecycle management
- StatefulSet controller for replica management
- DNS for service discovery

**Testing Tools:**
- `ghz`: gRPC benchmarking and load testing
  - Install: `go install github.com/bojand/ghz/cmd/ghz@latest`
- Chaos Mesh: Chaos engineering platform for Kubernetes
  - API: CRDs for PodChaos, NetworkChaos, IOChaos
  - Dashboard: `http://chaos-mesh-dashboard.chaos-mesh.svc.cluster.local`

**CI/CD (Optional):**
- GitHub Actions for automated testing and Docker image builds
- ArgoCD for GitOps-based deployments to Kubernetes
- Container Registry: Docker Hub, GitHub Container Registry, or GCR

## Service Level Objectives (SLOs)

**Availability:**
- Target: 99.9% uptime (measured over 30-day window)
- Excludes planned maintenance windows

**Latency:**
- p50 < 10ms
- p95 < 50ms
- p99 < 100ms
- (Measured for unary Get/Put RPCs under normal load)

**Throughput:**
- Minimum 1000 writes/sec (adjust based on cluster size and hardware)
- Minimum 5000 reads/sec (from followers)

**Fault Tolerance:**
- RTO < 30 seconds after leader failure
- RPO = 0 (no data loss for committed writes with quorum acknowledgment)
- Tolerate (N-1)/2 node failures (e.g., 1 failure in 3-node cluster)

**Replication:**
- Replication lag < 100ms under normal conditions
- Snapshots created every X minutes or Y log entries (configurable)

## Project Phases

The project follows a 10-phase development lifecycle (see `description.md` for full details):

1. **Phase 1:** Requirements & API Definition
2. **Phase 2:** Architecture Design
3. **Phase 3:** Proto Definition & Code Generation
4. **Phase 4:** Core Implementation (gRPC service + storage)
5. **Phase 5:** Fault Tolerance Enhancements (Raft, replication)
6. **Phase 6:** Testing & Fault Injection
7. **Phase 7:** Observability & Monitoring
8. **Phase 8:** Kubernetes Deployment
9. **Phase 9:** CI/CD & Operations
10. **Phase 10:** Evaluation, Documentation & Demo

**Current Phase:** [Update as project progresses]

## References

- **Project Requirements:** `description.md`
- **gRPC Documentation:** https://grpc.io/docs/languages/go/
- **Raft Consensus:** https://raft.github.io/
- **Kubernetes StatefulSets:** https://kubernetes.io/docs/concepts/workloads/controllers/statefulset/
- **HashiCorp Raft Library:** https://github.com/hashicorp/raft
