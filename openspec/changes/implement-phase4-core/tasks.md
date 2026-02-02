## 1. Project Setup & Configuration

- [ ] 1.1 Add Raft dependencies to go.mod
  - `github.com/hashicorp/raft`
  - `github.com/hashicorp/raft-boltdb`
  - Update `go mod tidy`
- [ ] 1.2 Create configuration structure
  - Node ID (unique per node)
  - Raft bind address (for internal consensus)
  - gRPC server address (for client requests)
  - Data directory (for Raft logs and snapshots)
  - Peer list (other nodes in cluster)
- [ ] 1.3 Add CLI flags or config file support to `cmd/server/main.go`
  - Use standard library `flag` or lightweight config library
  - Support environment variables for Kubernetes deployment

## 2. Proto Updates

- [ ] 2.1 Update `proto/kv.proto` to add idempotency support
  - Add `string request_id` field to `PutRequest` (optional)
  - Consider adding `int64 term` and `string leader_id` to `PutResponse` for debugging
- [ ] 2.2 Regenerate Go stubs
  - Run `make proto`
  - Verify generated code compiles

## 3. Raft Storage Layer Implementation

- [ ] 3.1 Create `internal/storage/fsm.go` (Finite State Machine)
  - Implement `raft.FSM` interface
  - Methods: `Apply(log *raft.Log) interface{}`, `Snapshot() (raft.FSMSnapshot, error)`, `Restore(io.ReadCloser) error`
  - In-memory map for KV data: `map[string][]byte`
  - Thread-safe access with sync.RWMutex
- [ ] 3.2 Create `internal/storage/raftstore.go`
  - `RaftStore` struct to manage Raft instance
  - Methods:
    - `NewRaftStore(config RaftConfig) (*RaftStore, error)` - Initialize Raft
    - `Put(key string, value []byte, requestID string) error` - Apply put to Raft log
    - `Get(key string) ([]byte, bool, error)` - Read from local state machine
    - `IsLeader() bool` - Check if this node is leader
    - `Leader() string` - Get current leader address
    - `Shutdown() error` - Graceful shutdown
- [ ] 3.3 Implement log application in FSM
  - Define `LogEntry` struct for Raft log: `{Type: "put", Key: "...", Value: "...", RequestID: "..."}`
  - Serialize to bytes for Raft log storage
  - Deserialize and apply to in-memory map
- [ ] 3.4 Implement snapshotting
  - Create `internal/storage/snapshot.go`
  - Implement `raft.FSMSnapshot` interface
  - Persist to disk in data directory
  - Handle restore from snapshot on startup
- [ ] 3.5 Add request deduplication cache
  - LRU cache for recent request IDs (max 10000 entries)
  - TTL of 5 minutes
  - Thread-safe implementation

## 4. gRPC Service Implementation

- [ ] 4.1 Update `internal/kv/service.go` with real implementation
  - Inject `RaftStore` dependency
  - Implement `Put` RPC:
    - Check if leader (if not, return leader address for redirection)
    - Validate request (key non-empty, request_id present)
    - Call `raftStore.Put()` to replicate
    - Handle deduplication (check cache before applying)
    - Return success or error
  - Implement `Get` RPC:
    - Read from local state machine (no need to be leader)
    - Return value and found flag
  - Implement `Watch` RPC (basic version):
    - Leader-only for consistency
    - Stream changes for watched key prefix
    - Use Go channels for internal event distribution
- [ ] 4.2 Add error handling and status codes
  - Use proper gRPC status codes (codes.NotLeader, codes.Unavailable, etc.)
  - Include retry hints in error details
- [ ] 4.3 Implement request ID generation helper
  - If client doesn't provide request_id, generate UUID
  - Log warning that idempotency is not guaranteed

## 5. Health Check Implementation

- [ ] 5.1 Complete `internal/health/health.go`
  - Implement `grpc.health.v1.Health` service
  - Check Raft state: serving if FSM is ready
  - Readiness: node is member of cluster and has caught up
  - Liveness: process is running and responsive
- [ ] 5.2 Add health check logic
  - Readiness probe: returns SERVING if node has joined cluster
  - Liveness probe: always returns SERVING (Kubernetes will kill if process dies)
- [ ] 5.3 Integrate with server startup
  - Register health service with gRPC server
  - Update health status based on Raft state changes

## 6. Resilience Patterns

- [ ] 6.1 Create `internal/resilience/retry.go`
  - Exponential backoff with jitter
  - Configurable max retries and delays
  - Helper function: `RetryWithBackoff(ctx context.Context, operation func() error) error`
- [ ] 6.2 Create `internal/resilience/circuitbreaker.go` (optional for Phase 4)
  - Simple circuit breaker: Closed, Open, Half-Open states
  - Threshold for failure count to open circuit
  - Timeout before attempting reset
- [ ] 6.3 Add client-side examples
  - Create `cmd/client/main.go` with retry logic
  - Demonstrate idempotency with request IDs
  - Show exponential backoff in action

## 7. Server Startup & Lifecycle

- [ ] 7.1 Refactor `cmd/server/main.go`
  - Parse configuration (flags/env vars)
  - Initialize Raft store with data directory
  - Bootstrap cluster or join existing cluster
  - Start gRPC server
  - Register services (KVService, Health)
- [ ] 7.2 Implement graceful shutdown
  - Listen for SIGINT, SIGTERM
  - Stop accepting new connections
  - Drain in-flight requests (timeout: 30s)
  - Shutdown Raft gracefully
  - Close gRPC server
- [ ] 7.3 Add startup logging
  - Log node ID, addresses, peers
  - Log Raft configuration
  - Log successful startup message

## 8. Testing

- [ ] 8.1 Unit tests for FSM
  - Test `Apply` with different log entries
  - Test `Snapshot` and `Restore`
  - Test concurrent access
- [ ] 8.2 Unit tests for service layer
  - Mock RaftStore for isolation
  - Test Put/Get handlers
  - Test error cases (not leader, invalid requests)
- [ ] 8.3 Integration test script
  - Start 3-node cluster locally
  - Send Put request, verify replication
  - Kill leader, verify new leader elected
  - Query data from follower
- [ ] 8.4 Manual testing checklist
  - Single node starts and serves requests
  - 3-node cluster forms and elects leader
  - Data written to leader is readable from followers
  - Leader failure triggers new election (< 30s)
  - Health checks return correct status
  - Graceful shutdown completes without errors

## 9. Documentation

- [ ] 9.1 Update README with Phase 4 changes
  - New startup flags and configuration
  - Cluster setup instructions
  - Client usage examples with idempotency
- [ ] 9.2 Document Raft configuration
  - Heartbeat timeout settings
  - Snapshot frequency
  - Data directory structure
- [ ] 9.3 Add architecture notes
  - Explain leader-based writes
  - Document consistency guarantees
  - Describe failover process

## 10. Build & Validation

- [ ] 10.1 Update Makefile
  - Add `make test` target
  - Add `make run-single` for single-node dev mode
  - Add `make run-cluster` for 3-node local cluster
- [ ] 10.2 Run linting and formatting
  - `go fmt ./...`
  - `go vet ./...`
  - `golangci-lint run` (if available)
- [ ] 10.3 Validate build
  - `go build ./cmd/server` compiles successfully
  - Binary runs without crashes
  - Health check responds correctly

## Dependencies

- Requires Phase 3 completion (proto definitions, skeleton structure)
- Blocks Phase 5 (fault tolerance enhancements build on this foundation)
- Related to Phase 7 (observability - add metrics hooks during implementation)

## Success Criteria

- [ ] Server starts in single-node mode and handles Get/Put
- [ ] 3-node cluster forms, elects leader, replicates writes
- [ ] Leader failure triggers election within 30 seconds (RTO)
- [ ] Client retries with exponential backoff work correctly
- [ ] Idempotent writes prevent duplicates on retry
- [ ] Health checks return appropriate status for K8s
- [ ] Graceful shutdown drains requests without data loss
- [ ] All unit tests pass
- [ ] Code passes linting and formatting checks
