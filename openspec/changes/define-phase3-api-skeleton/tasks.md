## 1. Proto Definition

- [x] 1.1 Create `proto/kv.proto` with KVService definition
  - Define Put RPC (unary) with PutRequest/PutResponse messages
  - Define Get RPC (unary) with GetRequest/GetResponse messages  
  - Define Watch RPC (server streaming) with WatchRequest/WatchEvent messages
  - Include proper proto3 syntax, package declaration, and field numbers
- [x] 1.2 Review proto definitions for consistency with Phase 1/2 requirements
- [x] 1.3 Document proto design decisions (field naming, optional fields, versioning approach)

## 2. Go Module & Dependencies

- [x] 2.1 Initialize Go module (`go mod init github.com/ds-project`)
- [x] 2.2 Add required dependencies:
  - `google.golang.org/grpc` (gRPC framework)
  - `google.golang.org/protobuf` (Protocol Buffers runtime)
  - `github.com/hashicorp/raft` (consensus library - future use)
- [x] 2.3 Run `go mod tidy` to lock dependencies

## 3. Code Generation

- [x] 3.1 Install protoc compiler and Go plugins
  - protoc (v3.19+ or later)
  - protoc-gen-go (v1.28+)
  - protoc-gen-go-grpc (v1.2+)
- [x] 3.2 Create Makefile with proto generation target
  - Command: `protoc --go_out=. --go_opt=paths=source_relative --go-grpc_out=. --go-grpc_opt=paths=source_relative proto/kv.proto`
- [x] 3.3 Generate Go stubs and verify output in `pkg/api/` directory
- [x] 3.4 Validate generated code compiles successfully

## 4. Project Skeleton

- [x] 4.1 Create directory structure:
  - `cmd/server/` - Server entry point
  - `internal/kv/` - Service implementation
  - `internal/storage/` - Storage layer (placeholder)
  - `internal/health/` - Health check implementation
  - `pkg/api/` - Generated protobuf code
  - `proto/` - Proto definitions
- [x] 4.2 Implement basic `cmd/server/main.go`:
  - gRPC server setup and configuration
  - Service registration with generated stubs
  - Graceful shutdown handling
  - Basic logging setup
- [x] 4.3 Implement skeleton `internal/kv/service.go`:
  - KVServiceServer interface implementation (stub methods)
  - Placeholder logic for Put, Get, Watch (return not implemented errors)
  - Server struct with storage interface dependency

## 5. Health Check Service

- [x] 5.1 Implement gRPC health checking protocol in `internal/health/health.go`
- [x] 5.2 Register health service with gRPC server
- [x] 5.3 Add readiness and liveness probe endpoints

## 6. Build & Verification

- [x] 6.1 Create Makefile with build targets:
  - `make proto` - Generate code from proto files
  - `make build` - Compile the server binary
  - `make clean` - Clean generated files
- [x] 6.2 Verify server compiles successfully (`go build ./cmd/server`)
- [x] 6.3 Test server starts and responds to health checks
- [x] 6.4 Validate proto definitions with `protoc` linting
- [x] 6.5 Run `go vet` and `gofmt` on all code

## 7. Documentation

- [x] 7.1 Update README with:
  - Build instructions (proto generation, dependencies)
  - Project structure overview
  - How to run the server locally
- [x] 7.2 Document API endpoints and message formats
- [x] 7.3 Add development setup guide

## Dependencies

- Requires Phase 1 completion (requirements defined)
- Requires Phase 2 completion (architecture decisions)
- Blocks Phase 4 (core implementation cannot begin without API contracts)

## Success Criteria

- [x] Proto file compiles without errors
- [x] Go stubs generated successfully and compile
- [x] Server binary builds and starts
- [x] gRPC health check endpoint responds correctly
- [x] All directory structures in place following Go conventions
- [x] Code passes `go vet` and formatting checks
