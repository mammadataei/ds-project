## 1. Raft Consensus Implementation
- [ ] 1.1 Create `internal/storage/raftstore.go` with Raft FSM integration
- [ ] 1.2 Implement `Apply()` method for log entry processing
- [ ] 1.3 Implement `Snapshot()` and `Restore()` for state persistence
- [ ] 1.4 Create `internal/raft/transport.go` for Raft RPC layer over gRPC
- [ ] 1.5 Configure Raft with 3-node cluster (bootstrap logic)
- [ ] 1.6 Add Raft state metrics (term, index, commit index)
- [ ] 1.7 Write unit tests for FSM operations
- [ ] 1.8 Write integration test for 3-node cluster bootstrap

## 2. Leader Election & Failover
- [ ] 2.1 Track leader state in `internal/storage/raftstore.go`
- [ ] 2.2 Implement leader detection via Raft callbacks
- [ ] 2.3 Modify `internal/kv/service.go` to reject non-leader writes
- [ ] 2.4 Add leader ID to PutResponse for client routing
- [ ] 2.5 Update health checks to report leader status
- [ ] 2.6 Implement fast failover detection (< 30s RTO target)
- [ ] 2.7 Write integration test: kill leader, verify new election
- [ ] 2.8 Measure and document actual RTO under test

## 3. State Transfer & Recovery
- [ ] 3.1 Implement automatic snapshotting (every 10k entries or 5 min)
- [ ] 3.2 Create snapshot storage directory (`/data/snapshots/`)
- [ ] 3.3 Implement atomic snapshot write (temp file + rename)
- [ ] 3.4 Add snapshot CRC32 checksum validation
- [ ] 3.5 Implement log compaction after snapshot
- [ ] 3.6 Add snapshot recovery for new/crashed followers
- [ ] 3.7 Write test: simulate follower crash, verify snapshot restore
- [ ] 3.8 Document snapshot size and retention policy

## 4. Client-Side Resilience
- [ ] 4.1 Create `pkg/client/resilient_client.go` with retry logic
- [ ] 4.2 Implement exponential backoff with jitter (1s, 2s, 4s, max 30s)
- [ ] 4.3 Implement circuit breaker (5 failures in 10 attempts)
- [ ] 4.4 Add circuit breaker half-open state with probe requests
- [ ] 4.5 Implement hedged requests (parallel RPCs for tail latency)
- [ ] 4.6 Add client metrics (retry count, circuit state, latency)
- [ ] 4.7 Write unit tests for retry/circuit breaker logic
- [ ] 4.8 Write integration test: simulate failures, verify resilience

## 5. Graceful Shutdown
- [ ] 5.1 Implement signal handler in `cmd/server/main.go` (SIGTERM, SIGINT)
- [ ] 5.2 Add request draining with timeout (30s drain window)
- [ ] 5.3 Stop accepting new connections during shutdown
- [ ] 5.4 Wait for in-flight Raft operations to complete
- [ ] 5.5 Gracefully close gRPC server
- [ ] 5.6 Flush Raft log to disk before exit
- [ ] 5.7 Write test: verify no request loss during shutdown
- [ ] 5.8 Document shutdown procedure for operators

## 6. Data Durability
- [ ] 6.1 Implement fsync on Raft log write before commit acknowledgment
- [ ] 6.2 Configure BoltDB (or chosen storage) with Sync mode
- [ ] 6.3 Add disk write metrics (fsync latency, queue depth)
- [ ] 6.4 Document durability guarantees (fsync per write vs batch)
- [ ] 6.5 Test: simulate power loss, verify no committed data loss

## 7. Partition Tolerance Documentation
- [ ] 7.1 Document CAP theorem decision (CP system)
- [ ] 7.2 Document behavior during network partition scenarios
- [ ] 7.3 Document minority partition behavior (unavailable)
- [ ] 7.4 Document majority partition behavior (continues operating)
- [ ] 7.5 Document automatic recovery after partition heals
- [ ] 7.6 Create failure scenario runbook (node crash, partition, disk full)
- [ ] 7.7 Document mitigation strategies for each failure type

## 8. Testing & Validation
- [ ] 8.1 Unit tests: Raft FSM, snapshot, client resilience (>80% coverage)
- [ ] 8.2 Integration test: 3-node cluster, leader kill, failover
- [ ] 8.3 Integration test: network partition (split-brain prevention)
- [ ] 8.4 Measure RTO under controlled leader failure
- [ ] 8.5 Verify zero data loss (RPO = 0) test
- [ ] 8.6 Validate graceful shutdown with pending requests
- [ ] 8.7 Run `go test ./...` and ensure all tests pass
- [ ] 8.8 Run `gofmt -l .` and fix any formatting issues

## 9. Documentation
- [ ] 9.1 Write fault tolerance architecture document
- [ ] 9.2 Document failure scenarios (node crash, partition, disk full)
- [ ] 9.3 Document mitigation strategies and recovery procedures
- [ ] 9.4 Create client SDK usage guide with resilience patterns
- [ ] 9.5 Update README with Phase 5 completion status
- [ ] 9.6 Document Raft configuration parameters
- [ ] 9.7 Document monitoring metrics and alerts

## 10. Validation & Sign-off
- [ ] 10.1 Run `openspec validate implement-phase5-fault-tolerance --strict`
- [ ] 10.2 Review all tasks with stakeholder
- [ ] 10.3 Archive Phase 4 changes
- [ ] 10.4 Mark proposal as ready for implementation
