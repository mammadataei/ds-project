## Context

Phase 2 of the distributed Key-Value Store project focuses on establishing the general architecture design. This follows Phase 1 where requirements, SLOs, and API contracts were defined. The architecture must support:
- 3-node cluster with tolerance for 1 node failure
- Strong consistency with RPO = 0 (no data loss)
- RTO < 30 seconds for leader failover
- gRPC-based communication with unary and streaming RPCs
- Kubernetes deployment with StatefulSets

## Goals / Non-Goals

**Goals:**
- Define Leader-Follower architecture with Raft consensus
- Select appropriate consensus mechanism (internal Raft library)
- Design service discovery using Kubernetes-native mechanisms
- Establish data persistence strategy with local storage + replication
- Document component interactions and interfaces
- Create architecture diagrams for implementation guidance

**Non-Goals:**
- Implementation of the storage layer (Phase 4)
- Kubernetes manifest creation (Phase 8)
- Detailed proto message definitions (Phase 3)
- Observability instrumentation (Phase 7)
- CI/CD pipeline design (Phase 9)

## Decisions

### Decision 1: Use Leader-Follower (Single Leader) Architecture
**What:** Implement a single-leader replication pattern where only the leader accepts writes and followers replicate via Raft log.

**Why:**
- Simpler consistency model (linearizable writes)
- Well-understood pattern with Raft consensus
- Aligns with strong consistency requirement (RPO = 0)
- Easier to implement and reason about than leaderless designs

**Alternatives considered:**
- **Leaderless/Quorum (Dynamo-style):** Better availability during partitions, but eventual consistency conflicts with RPO=0 requirement
- **Multi-Leader:** Better for multi-region, but adds complexity for conflict resolution

### Decision 2: Use HashiCorp Raft Library for Internal Consensus
**What:** Embed the HashiCorp Raft library directly in the service rather than using external etcd.

**Why:**
- Tighter integration with application logic
- Fewer external dependencies to manage
- Direct control over Raft configuration (heartbeat timeouts, snapshotting)
- Single binary deployment simplifies operations

**Alternatives considered:**
- **External etcd:** Adds operational complexity, network dependency, but provides additional features like service discovery and distributed locking
- **etcd/raft library:** Lower-level, requires more boilerplate

### Decision 3: Use Kubernetes Headless Service + gRPC Client Load Balancing
**What:** Leverage Kubernetes Headless Services for DNS-based discovery and implement client-side load balancing in gRPC.

**Why:**
- Native Kubernetes integration (no additional infrastructure)
- Stable pod identities via StatefulSet DNS (e.g., `kv-0.kv-service.default.svc.cluster.local`)
- gRPC client LB provides intelligent routing (can prefer leader for writes)
- Simpler than Envoy/Istio for initial implementation

**Alternatives considered:**
- **Envoy Proxy:** More features (mTLS, circuit breaking), but adds sidecar complexity
- **Istio Service Mesh:** Advanced traffic management, but significant learning curve and resource overhead
- **External Load Balancer:** Doesn't handle gRPC well (L4 only), can't route to specific pods

### Decision 4: Use Local Storage with Raft Log Replication (No External DB)
**What:** Store data locally on each node using BoltDB or BadgerDB, replicate via Raft log.

**Why:**
- Simpler deployment (no external database to manage)
- Better performance (local disk vs network calls)
- Demonstrates Raft consensus implementation clearly
- Aligns with educational goal of building distributed systems

**Alternatives considered:**
- **CockroachDB:** Production-ready distributed SQL, but delegates too much to external system
- **Cassandra:** Tunable consistency, but eventual consistency by default
- **External PostgreSQL:** Single point of failure, requires separate HA setup

## Risks / Trade-offs

**Risk: Operational complexity of embedded Raft**
→ Mitigation: Thorough documentation of bootstrap, recovery, and troubleshooting procedures; invest in observability

**Risk: Single-leader bottleneck for write throughput**
→ Mitigation: Leader can handle 1000+ writes/sec; scale reads via followers; document this limitation

**Risk: Split-brain scenarios during network partitions**
→ Mitigation: Raft's quorum mechanism prevents this; minority partition steps down; document CAP CP trade-off

**Risk: Disk space management with Raft logs**
→ Mitigation: Implement log compaction and snapshotting; monitor disk usage; set retention policies

**Risk: Kubernetes StatefulSet complexity**
→ Mitigation: Use PodDisruptionBudget for availability; test rolling updates thoroughly; document recovery procedures

## Migration Plan

This is initial architecture design, so no migration is needed. The rollout plan:
1. Document architecture decisions (this design.md)
2. Create spec deltas for architecture, service-discovery, data-persistence
3. Get proposal reviewed and approved
4. Proceed to Phase 3 (Proto Definition) with architecture as reference

## Open Questions

- Should we implement read-only followers that serve stale reads with a bound, or route all reads to leader?
- What is the optimal snapshot frequency (time-based vs log-entry-based)?
- Should we implement a circuit breaker pattern in the client, or rely on gRPC retries?
- Do we need TLS for internal Raft communication between nodes, or just for client-server?
