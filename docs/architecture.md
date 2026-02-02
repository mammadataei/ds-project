# Phase 2: Architecture Design

## Overview

This document defines the general architecture for the distributed Key-Value Store, including component interactions, data flow, deployment topology, and technology integration patterns established in Phase 2.

## Architecture Principles

1. **Single Leader Pattern**: Only the leader accepts writes; followers replicate via Raft
2. **Strong Consistency**: Prioritize Consistency and Partition Tolerance (CP in CAP)
3. **Kubernetes-Native**: Leverage StatefulSets and Headless Services for orchestration
4. **Embedded Consensus**: HashiCorp Raft library integrated directly in the service
5. **Local Persistence**: Each node maintains local storage with Raft log replication

## System Architecture

### Component Diagram

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                           Kubernetes Cluster                                 │
│                                                                              │
│  ┌──────────────────────────────────────────────────────────────────────┐  │
│  │                    Headless Service (kv-service)                      │  │
│  │                    clusterIP: None                                    │  │
│  └──────────────────────────────────────────────────────────────────────┘  │
│                                    │                                        │
│        ┌───────────────────────────┼───────────────────────────┐            │
│        │                           │                           │            │
│        ▼                           ▼                           ▼            │
│  ┌──────────┐              ┌──────────┐              ┌──────────┐          │
│  │  kv-0    │◄────────────►│  kv-1    │◄────────────►│  kv-2    │          │
│  │ (Leader) │   Raft Log   │(Follower)│   Raft Log   │(Follower)│          │
│  └──────────┘   Replication └──────────┘  Replication └──────────┘          │
│        │                           │                           │            │
│        │                           │                           │            │
│        ▼                           ▼                           ▼            │
│  ┌──────────┐              ┌──────────┐              ┌──────────┐          │
│  │  BoltDB  │              │  BoltDB  │              │  BoltDB  │          │
│  │  /data/  │              │  /data/  │              │  /data/  │          │
│  │ /state/  │              │ /state/  │              │ /state/  │          │
│  └──────────┘              └──────────┘              └──────────┘          │
│        │                           │                           │            │
│        ▼                           ▼                           ▼            │
│  ┌──────────┐              ┌──────────┐              ┌──────────┐          │
│  │  Raft    │              │  Raft    │              │  Raft    │          │
│  │  /data/  │              │  /data/  │              │  /data/  │          │
│  │  /raft/  │              │  /raft/  │              │  /raft/  │          │
│  │/snapshots│              │/snapshots│              │/snapshots│          │
│  └──────────┘              └──────────┘              └──────────┘          │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
                                    │
                                    │ gRPC Client LB
                                    ▼
┌─────────────────────────────────────────────────────────────────────────────┐
│                              Client Application                              │
│  ┌──────────────────────────────────────────────────────────────────────┐  │
│  │                    gRPC Client with Load Balancer                     │  │
│  │   • DNS Discovery: kv-service.default.svc.cluster.local              │  │
│  │   • Policy: round_robin or pick_first                                │  │
│  │   • Leader Detection: via NOT_LEADER error + redirect                │  │
│  └──────────────────────────────────────────────────────────────────────┘  │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

### Component Responsibilities

#### 1. gRPC Service Layer (`internal/kv/`)

**Responsibilities:**

- Handle client RPC requests (Put, Get, Watch)
- Forward write operations to Raft layer
- Return appropriate error codes (including NOT_LEADER with leader hint)
- Implement request validation and rate limiting

**Key Components:**

- `KVServer`: Main gRPC service implementation
- `RequestRouter`: Routes requests to appropriate handlers
- `LeaderRedirector`: Returns leader address for write retries

#### 2. Raft Consensus Layer (`internal/raft/`)

**Responsibilities:**

- Leader election and management
- Log replication to followers
- Quorum-based commit decisions
- State machine application coordination

**Key Components:**

- `RaftNode`: HashiCorp Raft library wrapper
- `FSM` (Finite State Machine): Applies committed log entries to storage
- `Transport`: gRPC-based Raft transport for inter-node communication
- `SnapshotManager`: Handles snapshot creation and restoration

#### 3. Storage Layer (`internal/storage/`)

**Responsibilities:**

- Local key-value persistence via BoltDB
- ACID transactions for state updates
- Snapshot creation for fast recovery
- Storage interface abstraction

**Key Components:**

- `Storage` interface: Abstracts Put, Get, Delete operations
- `BoltDBStore`: BoltDB implementation
- `SnapshotStore`: Manages snapshot files

#### 4. Health Check Layer (`internal/health/`)

**Responsibilities:**

- gRPC Health Checking Protocol implementation
- Kubernetes liveness and readiness probes
- Service state reporting (SERVING/NOT_SERVING)

**Key Components:**

- `HealthServer`: Implements grpc.health.v1.Health
- `ReadinessChecker`: Reports ready when node is initialized
- `LivenessChecker`: Reports alive when process is running

#### 5. Service Discovery Layer (`internal/discovery/`)

**Responsibilities:**

- Kubernetes DNS-based service discovery
- Peer node resolution
- Dynamic endpoint updates

**Key Components:**

- `PeerResolver`: Resolves pod DNS names to addresses
- `ClusterManager`: Manages Raft cluster membership

### Data Flow

#### Write Operation Flow (Put)

```
┌────────┐    ┌──────────┐    ┌────────────┐    ┌─────────────┐    ┌────────┐
│ Client │───►│  gRPC    │───►│   Raft     │───►│   Local     │───►│ Leader │
│        │    │  Server  │    │   Leader   │    │   Storage   │    │ Commit │
└────────┘    └──────────┘    └────────────┘    └─────────────┘    └────────┘
                                    │
                                    │ Log Replication
                                    ▼
                              ┌─────────────┐
                              │  Followers  │
                              │  (Async)    │
                              └─────────────┘
```

**Steps:**

1. Client sends Put request to any node via gRPC
2. If node is not leader, returns NOT_LEADER error with leader address
3. Leader appends operation to Raft log
4. Leader replicates log entry to followers
5. Leader waits for quorum acknowledgment (2 nodes)
6. Leader applies operation to local state machine (BoltDB)
7. Leader responds success to client

#### Read Operation Flow (Get)

```
┌────────┐    ┌──────────┐    ┌────────────┐    ┌─────────┐
│ Client │───►│  gRPC    │───►│   Local    │───►│ Return  │
│        │    │  Server  │    │   Storage  │    │ Value   │
└────────┘    └──────────┘    └────────────┘    └─────────┘
```

**Steps:**

1. Client sends Get request to any node
2. Node reads from local BoltDB (may be stale if follower)
3. Node returns value to client immediately

**Note:** For strong consistency, reads can be routed to leader (configurable)

#### Watch Operation Flow

```
┌────────┐    ┌──────────┐    ┌────────────┐    ┌─────────────┐
│ Client │◄──►│  gRPC    │◄──►│   Watch    │◄──►│   FSM       │
│        │    │  Stream  │    │   Manager  │    │   Events    │
└────────┘    └──────────┘    └────────────┘    └─────────────┘
```

**Steps:**

1. Client establishes server-streaming Watch RPC
2. Watch manager registers for key change notifications
3. FSM emits events when state changes
4. Watch manager sends updates to client stream

## Deployment Topology

### Kubernetes Resource Layout

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                              Namespace: kv-store                             │
│                                                                              │
│  ┌──────────────────────────────────────────────────────────────────────┐  │
│  │                         StatefulSet: kv-store                         │  │
│  │  ┌──────────┐  ┌──────────┐  ┌──────────┐                            │  │
│  │  │ Pod:     │  │ Pod:     │  │ Pod:     │                            │  │
│  │  │ kv-0     │  │ kv-1     │  │ kv-2     │                            │  │
│  │  │          │  │          │  │          │                            │  │
│  │  │ • kv     │  │ • kv     │  │ • kv     │                            │  │
│  │  │ • raft   │  │ • raft   │  │ • raft   │                            │  │
│  │  │ • health │  │ • health │  │ • health │                            │  │
│  │  └──────────┘  └──────────┘  └──────────┘                            │  │
│  │        │              │              │                                │  │
│  │        ▼              ▼              ▼                                │  │
│  │  ┌──────────┐  ┌──────────┐  ┌──────────┐                            │  │
│  │  │ PVC:     │  │ PVC:     │  │ PVC:     │                            │  │
│  │  │data-kv-0 │  │data-kv-1 │  │data-kv-2 │                            │  │
│  │  └──────────┘  └──────────┘  └──────────┘                            │  │
│  └──────────────────────────────────────────────────────────────────────┘  │
│                                                                              │
│  ┌──────────────────────────────────────────────────────────────────────┐  │
│  │                     Headless Service: kv-service                      │  │
│  │   • Port: 9000 (gRPC client traffic)                                 │  │
│  │   • Port: 7000 (Raft inter-node communication)                       │  │
│  │   • clusterIP: None                                                  │  │
│  └──────────────────────────────────────────────────────────────────────┘  │
│                                                                              │
│  ┌──────────────────────────────────────────────────────────────────────┐  │
│  │                      PodDisruptionBudget                             │  │
│  │   • maxUnavailable: 1                                                │  │
│  │   • Ensures quorum during rolling updates                            │  │
│  └──────────────────────────────────────────────────────────────────────┘  │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

### DNS Resolution

| Pod  | DNS Name                                     | Resolved IP |
| ---- | -------------------------------------------- | ----------- |
| kv-0 | `kv-0.kv-service.kv-store.svc.cluster.local` | Pod IP      |
| kv-1 | `kv-1.kv-service.kv-store.svc.cluster.local` | Pod IP      |
| kv-2 | `kv-2.kv-service.kv-store.svc.cluster.local` | Pod IP      |

**DNS Lookup for Service Discovery:**

```bash
# Discover all pod IPs
nslookup kv-service.kv-store.svc.cluster.local

# Result:
# Name: kv-service.kv-store.svc.cluster.local
# Address: 10.0.1.5    (kv-0)
# Address: 10.0.1.6    (kv-1)
# Address: 10.0.1.7    (kv-2)
```

## Inter-Component Communication

### Communication Matrix

| Source  | Destination | Protocol    | Port | Purpose                    |
| ------- | ----------- | ----------- | ---- | -------------------------- |
| Client  | Any Pod     | gRPC        | 9000 | Put/Get/Watch RPCs         |
| Leader  | Follower    | gRPC (Raft) | 7000 | Log replication            |
| Leader  | Follower    | gRPC (Raft) | 7000 | Heartbeats                 |
| Any     | Any         | gRPC (Raft) | 7000 | Leader election            |
| kubelet | Any Pod     | HTTP        | 9000 | Health probes (translated) |

### Raft Communication Details

```
┌─────────────┐                      ┌─────────────┐
│   Leader    │◄──── AppendEntries ─►│  Follower   │
│  (kv-0:7000)│◄──── Heartbeats ────►│ (kv-1:7000) │
│             │◄──── Vote Requests ─►│             │
│             │◄──── InstallSnapshot►│             │
└─────────────┘                      └─────────────┘
```

**Message Types:**

- `AppendEntries`: Replicate log entries or send heartbeats
- `RequestVote`: Leader election voting
- `InstallSnapshot`: Send full state snapshot to lagging follower

## Error Handling and Retry Strategies

### Client-Side Retry Logic

| Error Code           | Behavior                        | Retry Strategy                               |
| -------------------- | ------------------------------- | -------------------------------------------- |
| `NOT_LEADER`         | Retry with leader address       | Immediate retry to leader                    |
| `UNAVAILABLE`        | Service temporarily unavailable | Exponential backoff (100ms, 200ms, 400ms...) |
| `DEADLINE_EXCEEDED`  | Request timeout                 | Retry with increased deadline                |
| `RESOURCE_EXHAUSTED` | Rate limit hit                  | Exponential backoff                          |
| `INTERNAL`           | Unexpected error                | Fail fast, log error                         |

### Server-Side Error Handling

```go
// Example error handling pattern
func (s *KVServer) Put(ctx context.Context, req *PutRequest) (*PutResponse, error) {
    // Check if leader
    if !s.raft.IsLeader() {
        leader := s.raft.GetLeader()
        return nil, status.Error(codes.FailedPrecondition,
            fmt.Sprintf("NOT_LEADER: leader=%s", leader))
    }

    // Apply to Raft
    future := s.raft.Apply(req, 10*time.Second)
    if err := future.Error(); err != nil {
        return nil, status.Errorf(codes.Internal, "raft apply failed: %v", err)
    }

    return &PutResponse{}, nil
}
```

## CAP Theorem Decision

**Selected:** CP System (Consistency + Partition Tolerance)

**Rationale:**

- Strong consistency is required for RPO=0 guarantee
- Network partitions are more likely than total failures
- Clients can handle temporary unavailability better than data inconsistency

**Behavior During Partition:**

```
┌───────────────────────────────────────────────────────────────┐
│                     Network Partition                          │
│                         (Split)                                │
│  ┌────────────────────────┐    ┌──────────────────────────┐  │
│  │    Majority (2 nodes)  │    │    Minority (1 node)     │  │
│  │  ┌────┐    ┌────┐      │    │      ┌────┐              │  │
│  │  │Ldr │◄──►│Flwr│      │    │      │Flwr│              │  │
│  │  │ kv-0│   │ kv-1│     │    │      │ kv-2│             │  │
│  │  └────┘    └────┘      │    │      └────┘              │  │
│  │                        │    │                          │  │
│  │  ✓ Writes allowed      │    │  ✗ Writes rejected        │  │
│  │  ✓ Reads served         │    │  ✓ Reads served (stale)   │  │
│  │  ✓ New leader if needed │    │  ✗ No leader election     │  │
│  └────────────────────────┘    └──────────────────────────┘  │
│                                                                │
│  When partition heals: kv-2 syncs to match kv-0/kv-1           │
└───────────────────────────────────────────────────────────────┘
```

## Directory Structure

### Runtime Directory Layout

```
/data/
├── raft/
│   ├── raft.db           # Raft log storage (BoltDB format)
│   └── meta.json         # Raft node metadata
├── snapshots/
│   ├── snapshot-5-10000.bin   # Snapshot at term 5, index 10000
│   ├── snapshot-5-20000.bin   # Snapshot at term 5, index 20000
│   └── tmp/
│       └── snapshot-5-30000.bin.tmp  # In-progress snapshot
└── state/
    └── kvstore.db        # Application state (BoltDB)
```

### Code Organization

```
internal/
├── kv/
│   ├── server.go         # gRPC KV service implementation
│   ├── router.go         # Request routing logic
│   └── handler.go        # RPC handlers
├── raft/
│   ├── node.go           # HashiCorp Raft wrapper
│   ├── fsm.go            # Finite State Machine
│   ├── transport.go      # gRPC transport for Raft
│   └── snapshot.go       # Snapshot management
├── storage/
│   ├── storage.go        # Storage interface
│   ├── boltdb.go         # BoltDB implementation
│   └── snapshot_store.go # Snapshot storage
├── health/
│   ├── server.go         # gRPC Health service
│   └── checker.go        # Health check logic
└── discovery/
    ├── resolver.go       # DNS-based peer resolution
    └── cluster.go        # Cluster membership management
```

## Technology Integration

### HashiCorp Raft Configuration

```go
// Raft configuration defaults
raftConfig := raft.DefaultConfig()
raftConfig.HeartbeatTimeout = 150 * time.Millisecond
raftConfig.ElectionTimeout = 300 * time.Millisecond
raftConfig.LeaderLeaseTimeout = 250 * time.Millisecond
raftConfig.CommitTimeout = 50 * time.Millisecond
raftConfig.MaxAppendEntries = 64
raftConfig.SnapshotInterval = 5 * time.Minute
raftConfig.SnapshotThreshold = 10000
raftConfig.LogLevel = "INFO"
```

### gRPC Client Load Balancing

```go
// Client configuration for load balancing
conn, err := grpc.Dial(
    "dns:///kv-service.kv-store.svc.cluster.local:9000",
    grpc.WithDefaultServiceConfig(`{
        "loadBalancingPolicy": "round_robin"
    }`),
    grpc.WithInsecure(), // TODO: Add TLS
)
```

### Kubernetes Headless Service

```yaml
apiVersion: v1
kind: Service
metadata:
  name: kv-service
  namespace: kv-store
spec:
  clusterIP: None # Headless
  selector:
    app: kv-store
  ports:
    - name: grpc
      port: 9000
      targetPort: 9000
    - name: raft
      port: 7000
      targetPort: 7000
```

## References

- [Technology Rationale](technology-rationale.md) - Detailed technology decisions
- [SLO Definition](slo-definition.md) - Performance and availability targets
- [Phase 1 Requirements](phase1-requirements.md) - API and SLO specifications
- Specs:
  - `openspec/specs/architecture/` - Architecture requirements
  - `openspec/specs/service-discovery/` - Discovery mechanisms
  - `openspec/specs/data-persistence/` - Persistence requirements
