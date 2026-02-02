## Context

Phase 4 transitions the project from API skeleton to functional distributed service. The key architectural decisions revolve around consensus mechanism, storage strategy, and resilience patterns. We must choose between external coordination (etcd) vs internal consensus (Raft library), determine storage backend (in-memory vs persistent), and implement defensive patterns for network failures.

## Goals / Non-Goals

**Goals:**
- Implement functional KVService with Put, Get, Watch operations
- Establish Raft-based leader election and log replication
- Provide Kubernetes-compatible health checks (liveness/readiness)
- Implement client-side resilience (retry, backoff, idempotency)
- Support graceful shutdown with request draining
- Enable single-node and multi-node cluster modes

**Non-Goals:**
- Full Byzantine fault tolerance (assume non-malicious nodes)
- Dynamic cluster membership changes (fixed cluster size for Phase 4)
- Advanced performance optimizations (focus on correctness first)
- Comprehensive chaos testing (Phase 6 responsibility)
- TLS/mTLS implementation (can be added in Phase 5)

## Decisions

### Decision 1: Use HashiCorp Raft Library (Internal Consensus)
**Selected:** Implement Raft consensus using `github.com/hashicorp/raft` library directly in the service.

**Rationale:**
- Tighter integration with KV store state machine
- Single binary deployment (no external etcd dependency)
- Learning value for understanding Raft internals
- Simpler operational model for the project scope

**Alternatives considered:**
- **etcd for coordination:** Would simplify implementation but adds external dependency and operational complexity
- **Custom consensus:** Too risky and time-consuming for project timeline

**Trade-offs:**
- (+) Simpler deployment and fewer moving parts
- (+) Deeper understanding of consensus mechanics
- (-) More code to write and debug
- (-) Must handle Raft edge cases (split brain, log compaction)

### Decision 2: BoltDB for Raft Log Persistence
**Selected:** Use `raft-boltdb` for stable log and snapshot storage.

**Rationale:**
- Proven, embedded key-value database
- ACID guarantees for log entries
- HashiCorp Raft has first-class support
- Simpler than managing separate storage service

**Trade-offs:**
- (+) Embedded, no external process needed
- (+) battle-tested with Raft
- (-) Single-process bottleneck (acceptable for project scope)

### Decision 3: In-Memory State Machine with Snapshotting
**Selected:** Store KV data in memory with periodic snapshots to disk.

**Rationale:**
- Fast read/write performance
- Snapshots enable fast recovery
- Fits Raft state machine pattern
- Can rebuild from log + snapshot on restart

**Trade-offs:**
- (+) Fast operations
- (+) Demonstrates snapshotting concept
- (-) Data loss if all nodes crash simultaneously (acceptable for learning project)
- (-) Memory limits on dataset size

### Decision 4: Client-Generated Request IDs for Idempotency
**Selected:** Clients generate UUIDs as `request_id`; server deduplicates.

**Rationale:**
- Industry standard approach (AWS, Stripe, etc.)
- Works across client retries
- Simple to implement with in-memory dedup cache

**Implementation:**
- Server maintains LRU cache of recent request IDs (e.g., last 10000)
- On Put, check cache: if seen, return cached response; if not, execute and cache
- Cache TTL of 5 minutes to prevent unbounded growth

**Trade-offs:**
- (+) Simple and effective
- (-) Requires client cooperation (must send request_id)
- (-) Memory usage for cache (bounded and manageable)

### Decision 5: Exponential Backoff with Jitter
**Selected:** Clients use exponential backoff with full jitter for retries.

**Rationale:**
- Prevents thundering herd on recovery
- Widely used pattern (AWS SDK, gRPC retry policies)
- Simple to implement

**Algorithm:**
- Base delay: 100ms
- Max delay: 5s
- Jitter: random value between 0 and calculated delay
- Max retries: 5

## Risks / Trade-offs

### Risk: Raft Complexity
Raft consensus has many edge cases (leader elections, log consistency, snapshots).

**Mitigation:**
- Use well-tested HashiCorp Raft library
- Start with 3-node fixed cluster (simplest case)
- Extensive logging for debugging
- Unit tests for FSM (Finite State Machine) operations

### Risk: Split-Brain Scenarios
Network partitions could lead to multiple leaders.

**Mitigation:**
- Raft handles this with term numbers and majority voting
- Configurable heartbeat timeouts (tune for environment)
- Document expected behavior during partitions

### Risk: Memory Pressure
In-memory state machine + request ID cache could exhaust RAM.

**Mitigation:**
- Document memory limits
- LRU cache with bounded size for deduplication
- Future: Add persistence to disk for large datasets (Phase 5)

### Risk: Client Complexity
Idempotency and retry logic increases client burden.

**Mitigation:**
- Provide reference client implementation
- Document retry behavior clearly
- Make request_id optional in proto (server generates if missing, but loses idempotency guarantee)

## Migration Plan

**From Phase 3:**
1. Current skeleton has stub implementations - replace with real logic
2. Server startup requires new configuration (Raft peers, data dir)
3. Proto file needs `request_id` field added to PutRequest
4. Update README with new startup instructions

**Rollback:**
- Phase 3 code is archived - can restore if needed
- Database files (BoltDB) can be deleted to reset state

## Open Questions

1. **Cluster Size:** Start with 3 nodes (minimum for fault tolerance)? Or support single-node mode for development?
   - *Decision:* Support both. Single-node for dev, 3-node for production.

2. **Watch Implementation:** Should Watch stream from leader only, or allow follower reads?
   - *Decision:* Leader only for consistency. Follower reads for Watch could introduce stale data.

3. **Log Compaction:** When to trigger snapshots?
   - *Decision:* After every 10000 log entries or every 5 minutes, whichever comes first.

4. **Client Library:** Should we provide a Go client SDK, or just example client code?
   - *Decision:* Example client code in `cmd/client/` for demonstration.
