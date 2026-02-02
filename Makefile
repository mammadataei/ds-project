.PHONY: all proto build clean test vet fmt run help

# Default target
all: proto build

# Variables
PROTOC := protoc
PROTO_DIR := proto
API_DIR := pkg/api
GO_MODULE := github.com/ds-project

# Proto generation
proto:
	@echo "Generating Go stubs from proto files..."
	@export PATH="$$PATH:$$(go env GOPATH)/bin" && \
	$(PROTOC) --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		$(PROTO_DIR)/kv.proto
	@mv $(PROTO_DIR)/*.pb.go $(API_DIR)/
	@echo "Proto generation complete"

# Build the server binary
build:
	@echo "Building server binary..."
	go build -o bin/server ./cmd/server
	@echo "Build complete: bin/server"

# Clean generated files
clean:
	@echo "Cleaning generated files..."
	rm -f $(API_DIR)/*.pb.go
	rm -f bin/server
	@echo "Clean complete"

# Run tests
test:
	@echo "Running tests..."
	go test -v ./...

# Run go vet
vet:
	@echo "Running go vet..."
	go vet ./...

# Run go fmt
fmt:
	@echo "Formatting code..."
	go fmt ./...

# Run the server
run: build
	@echo "Starting server..."
	./bin/server

# Install dependencies
deps:
	@echo "Installing dependencies..."
	go mod tidy
	go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

# Lint proto files (requires protoc-gen-lint)
lint-proto:
	@echo "Linting proto files..."
	@$(PROTOC) --lint_out=. $(PROTO_DIR)/kv.proto || true

# Help
help:
	@echo "Available targets:"
	@echo "  make proto      - Generate Go stubs from proto files"
	@echo "  make build      - Build the server binary"
	@echo "  make clean      - Clean generated files"
	@echo "  make test       - Run tests"
	@echo "  make vet        - Run go vet"
	@echo "  make fmt        - Format code with go fmt"
	@echo "  make run        - Build and run the server"
	@echo "  make deps       - Install dependencies and tools"
	@echo "  make all        - Generate proto and build (default)"
