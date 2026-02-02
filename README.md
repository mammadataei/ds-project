# Distributed Key-Value Store

A fault-tolerant distributed key-value store service built with gRPC and Go, implementing Raft consensus for strong consistency.

## Overview

This project implements a distributed key-value store service with the following features:
- gRPC API with unary and streaming RPCs
- Strong consistency via Raft consensus (planned for Phase 4)
- Health checking and observability
- Kubernetes-ready deployment support

## Project Structure

```
.
├── cmd/
│   └── server/         # Server entry point
├── internal/
│   ├── health/         # gRPC health checking implementation
│   ├── kv/             # KV service implementation
│   └── storage/        # Storage layer (future: Raft storage)
├── pkg/
│   └── api/            # Generated protobuf code
├── proto/
│   └── kv.proto        # Protocol Buffer definitions
├── bin/                # Compiled binaries
├── Makefile            # Build automation
├── go.mod              # Go module definition
└── README.md           # This file
```

## Prerequisites

- Go 1.21 or later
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

This will:
1. Compile `proto/kv.proto`
2. Generate Go code in `pkg/api/`

## Running the Server

```bash
# Build and run
make run

# Or manually
./bin/server
```

The server listens on port 50051 by default. Set the `PORT` environment variable to change this:

```bash
PORT=8080 ./bin/server
```

## API

The service exposes the following gRPC endpoints:

### KVService

- **Put** - Write a key-value pair (unary RPC)
- **Get** - Read a value by key (unary RPC)
- **Watch** - Subscribe to key changes (server streaming RPC)

### Health

Standard gRPC health checking protocol endpoints for liveness and readiness probes.

## Development

### Running Tests

```bash
make test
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

## Architecture

This project follows a layered architecture:

1. **Transport Layer** (`cmd/server`): gRPC server setup, interceptors, graceful shutdown
2. **Service Layer** (`internal/kv`): Business logic, request handling
3. **Storage Layer** (`internal/storage`): Data persistence (currently in-memory, future: Raft)
4. **Health Layer** (`internal/health`): Health checking for Kubernetes integration

## Roadmap

- [x] Phase 3: API Definition & Skeleton (current)
- [ ] Phase 4: Core Implementation with Raft consensus
- [ ] Phase 5: Fault Tolerance enhancements
- [ ] Phase 6: Testing & Fault Injection
- [ ] Phase 7: Observability & Monitoring
- [ ] Phase 8: Kubernetes Deployment

## License

MIT
