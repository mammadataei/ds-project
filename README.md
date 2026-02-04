# Distributed Key-Value Store

A fault-tolerant distributed key-value store service built with gRPC and Go, implementing Raft consensus for strong consistency.

## Overview

This project implements a distributed key-value store service with the following features:
- gRPC API with unary and streaming RPCs (Put, Get, Watch)
- **Raft consensus** for leader election and log replication
- In-memory state machine with persistent Raft log (BoltDB)
- Health checking for Kubernetes integration (liveness/readiness probes)
- Client-side resilience: exponential backoff retry, idempotency keys, timeouts
- Graceful shutdown with request draining
- Single-node and multi-node cluster modes

## Project Structure

```
.
├── cmd/
│   ├── server/         # Server entry point with Raft integration
│   └── client/         # Example client with retry logic
├── internal/
│   ├── health/         # gRPC health checking with Raft awareness
│   ├── kv/             # KV service with Raft-backed storage
│   ├── resilience/     # Retry, circuit breaker patterns
│   └── storage/        # Raft FSM, storage, and snapshotting
├── pkg/
│   ├── api/            # Generated protobuf code
│   └── client/         # Resilient client SDK
├── proto/
│   └── kv.proto        # Protocol Buffer definitions
├── bin/                # Compiled binaries
├── Makefile            # Build automation
├── go.mod              # Go module definition
└── README.md           # This file
```

## Prerequisites

- Go 1.23 or later
- Protocol Buffers compiler (protoc) v3.19+
- protoc-gen-go and protoc-gen-go-grpc plugins

### Installing protoc and plugins

**macOS:**
```bash
brew install protobuf
```

**Ubuntu/Debian:**
```bash
apt-get install -y protobuf-compiler
```

**Install Go plugins:**
```bash
make deps
```

## Building

### Quick Start

```bash
# Install dependencies and build
make deps
make all

# Or build directly
make build
```

### Proto Generation

Generate Go stubs from proto definitions:

```bash
make proto
```

## Running the Server

### Single-Node Mode (Development)

```bash
# Using Makefile
make run-single

# Or manually
./bin/server -node-id node-1 -data-dir ./data/node-1 -bootstrap
```

### Multi-Node Cluster

```bash
# Using Makefile (starts 3 nodes)
make run-cluster

# Or manually - Node 1 (bootstrap)
./bin/server -node-id node-1 -grpc-addr :50051 -raft-addr :51051 -data-dir ./data/node-1 -bootstrap

# Node 2
./bin/server -node-id node-2 -grpc-addr :50052 -raft-addr :51052 -data-dir ./data/node-2 -peers "127.0.0.1:51051"

# Node 3
./bin/server -node-id node-3 -grpc-addr :50053 -raft-addr :51053 -data-dir ./data/node-3 -peers "127.0.0.1:51051"
```

### Configuration

The server supports both command-line flags and environment variables:

| Flag | Environment Variable | Description | Default |
|------|---------------------|-------------|---------|
| `-node-id` | `NODE_ID` | Unique node ID | auto-generated |
| `-grpc-addr` | `GRPC_ADDR` | gRPC server address | `:50051` |
| `-raft-addr` | `RAFT_ADDR` | Raft consensus address | `:60051` |
| `-data-dir` | `DATA_DIR` | Data directory | `./data` |
| `-peers` | `PEERS` | Comma-separated peer addresses | none |
| `-bootstrap` | `BOOTSTRAP` | Bootstrap new cluster | auto (single-node) |

### Examples

```bash
# Custom configuration
./bin/server -node-id my-node -grpc-addr :8080 -raft-addr :9000 -data-dir /var/lib/kvstore -bootstrap

# With environment variables
NODE_ID=node-1 GRPC_ADDR=:8080 ./bin/server
```

## Using the Client

The example client demonstrates retry logic and idempotency:

```bash
# Put a key-value pair
./bin/client -server localhost:50051 -op put -key mykey -value "my value"

# Get a value
./bin/client -server localhost:50051 -op get -key mykey

# Watch for changes
./bin/client -server localhost:50051 -op watch -key "prefix/"
```

## API

### KVService

- **Put** - Write a key-value pair via Raft consensus (leader only)
- **Get** - Read a value from local state machine (any node)
- **Watch** - Subscribe to key changes (leader only)

### Idempotency

PUT operations support idempotency via the `request_id` field:
- Client should generate a unique request ID (UUID recommended)
- Server deduplicates requests within a 5-minute window
- Duplicate requests return the cached response without re-executing

### Health

Standard gRPC health checking protocol:
- **Liveness**: Returns SERVING if process is running
- **Readiness**: Returns SERVING if node has joined Raft cluster

## Architecture

### Raft Consensus

The system uses HashiCorp's Raft implementation for distributed consensus:

1. **Leader Election**: Nodes elect a single leader for writes
2. **Log Replication**: All writes go through Raft log, replicated to majority
3. **State Machine**: In-memory KV store updated from committed log entries
4. **Snapshots**: Periodic snapshots to disk for fast recovery

### Storage Layer

- **FSM**: In-memory map with thread-safe access
- **Raft Log**: Persisted to BoltDB for durability
- **Snapshots**: Stored in data directory, triggered every 10,000 entries or 5 minutes

### Resilience Patterns

- **Exponential Backoff**: 100ms initial, doubles each retry, max 5s, with jitter
- **Circuit Breaker**: Optional protection against cascading failures
- **Request Timeout**: 10 seconds default for unary operations
- **Graceful Shutdown**: 30-second drain timeout

## Development

### Running Tests

```bash
# Unit tests
make test

# Integration tests (starts actual cluster)
make test-integration

# Manual test
./bin/server -node-id test -data-dir ./data/test -bootstrap &
./bin/client -server localhost:50051 -op put -key test -value hello
./bin/client -server localhost:50051 -op get -key test
```

### Code Quality

```bash
make vet      # Run go vet
make fmt      # Format code
```

### Clean Build

```bash
make clean    # Remove generated files and binaries
make all      # Regenerate and rebuild
```

## Kubernetes Deployment

Health check endpoints for Kubernetes probes:

```yaml
livenessProbe:
  grpc:
    port: 50051
  initialDelaySeconds: 10
  periodSeconds: 10

readinessProbe:
  grpc:
    port: 50051
  initialDelaySeconds: 5
  periodSeconds: 5
```

## Roadmap

- [x] Phase 3: API Definition & Skeleton
- [x] **Phase 4: Core Implementation with Raft consensus** ✓
  - [x] Raft integration with HashiCorp Raft
  - [x] In-memory FSM with snapshotting
  - [x] Health checks with Raft awareness
  - [x] Client resilience (retry, idempotency)
  - [x] Graceful shutdown
- [x] **Phase 5: Fault Tolerance enhancements** ✓
  - [x] Client-side resilience with circuit breaker
  - [x] Resilient client SDK in pkg/client/
  - [x] Leader election and failover (< 30s RTO)
  - [x] State recovery via snapshots
  - [x] Graceful shutdown with request draining
  - [x] Data durability with fsync
  - [x] CAP theorem compliance documentation
- [ ] Phase 6: Testing & Fault Injection
- [ ] Phase 7: Observability & Monitoring
- [ ] Phase 8: Kubernetes Deployment

## License

MIT
