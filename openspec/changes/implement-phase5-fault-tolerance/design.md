## Context

Phase 4 established a basic gRPC Key-Value service with health checks. Now we need to enhance fault tolerance to meet SLOs: RTO < 30s, zero data loss (RPO = 0), and 99.9% availability. The system must handle leader failures, network partitions, and disk issues while maintaining strong consistency.

**Current State:**
- Basic KV service with Put/Get RPCs
- Health check endpoints
- No replication or consensus

**Target State:**
- 3-node Raft cluster with strong consistency
- Automatic leader election and failover
- Client resilience with retry and circuit breaker
- Graceful shutdown handling

## Goals / Non-Goals

**Goals:**
- Implement Raft consensus for distributed state machine replication
- Achieve RTO < 30 seconds on leader failure
- Ensure zero data loss for committed writes
- Provide client SDK with exponential backoff and circuit breaker
- Support graceful shutdown with request draining
- Document failure scenarios and mitigation strategies

**Non-Goals:**
- Multi-region replication (single cluster only)
- Dynamic cluster membership changes (static 3-node configuration)
- Read replicas for eventual consistency (all reads from leader)
- Byzantine fault tolerance (assumes non-malicious nodes)
- Hot standby / backup clusters

## Decisions

**Decision 1: Use HashiCorp Raft Library**
- **What:** Integrate `github.com/hashicorp/raft` for consensus
- **Why:** Mature, well-tested Go implementation; used in Consul and Nomad; clear API for FSM
- **Alternatives:** etcd/raft (lower-level, more complex); Custom implementation (too risky)
- **Trade-off:** Adds ~5MB binary size, requires understanding Raft terminology

**Decision 2: Leader-Based Writes with Follower Redirects**
- **What:** All writes go to leader; followers reject and redirect
- **Why:** Simpler client logic; natural linearizability; no conflict resolution needed
- **Alternatives:** Quorum writes (complex conflict resolution); Eventually consistent (violates RPO=0)
- **Trade-off:** Write latency bound by RTT to leader

**Decision 3: Snapshot Every 10,000 Log Entries or 5 Minutes**
- **What:** Automatic snapshotting triggered by log size or time
- **Why:** Balances recovery speed vs. snapshot overhead
- **Alternatives:** Continuous streaming (complex); Manual snapshots (operator burden)
- **Trade-off:** Brief pause during snapshot creation

**Decision 4: Client-Side Circuit Breaker with 50% Threshold**
- **What:** Open circuit after 5 failures in 10 attempts; half-open after 30s
- **Why:** Prevents cascading failures; allows recovery time; industry standard
- **Alternatives:** No circuit breaker (risky); Server-side rate limiting (doesn't help network partitions)
- **Trade-off:** False positives during brief outages

**Decision 5: CP System (Consistency over Availability)**
- **What:** Block writes during network partitions if quorum lost
- **Why:** Guarantees strong consistency; required for RPO=0
- **Alternatives:** AP system (available but inconsistent - violates requirements)
- **Trade-off:** Unavailable during minority partition; clients see errors

## Risks / Trade-offs

**Risk: Leader Election Split-Vote**
- → Mitigation: Use pre-vote mechanism; ensure odd node count (3 nodes)

**Risk: Snapshot Corruption During Crash**
- → Mitigation: Atomic snapshot writes (write to temp file, rename); CRC32 checksum validation

**Risk: Client Circuit Breaker False Positives**
- → Mitigation: Configurable thresholds; expose health metrics; manual reset API

**Risk: Disk I/O Bottleneck with fsync**
- → Mitigation: Batch fsync; use SSDs in production; monitor disk latency

**Risk: Network Partition Handling Complexity**
- → Mitigation: Extensive integration tests; chaos engineering in Phase 6

## Migration Plan

**From Phase 4 to Phase 5:**
1. Backup existing data (if any test data exists)
2. Deploy 3-node cluster with Raft bootstrapping
3. Run integration tests with controlled leader kills
4. Update client SDK to use new resilient client
5. Validate failover metrics (RTO measurement)
6. Archive Phase 4 changes

**Rollback:**
- Stop all nodes; restart as standalone (single-node) if cluster issues
- No data migration needed (Raft log is source of truth)

## Open Questions

- Should we expose Raft metrics (term, index, commit index) via Prometheus?
- Do we need automatic cluster healing after partition recovery?
- What's the acceptable snapshot size limit (affecting memory)?
