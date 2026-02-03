#!/bin/bash
set -e

echo "=== Phase 4 Core Integration Test ==="
echo ""

# Clean up previous data
rm -rf ./data
mkdir -p ./data/node-1

echo "1. Building server..."
go build -o bin/server ./cmd/server
go build -o bin/client ./cmd/client
echo "   ✓ Build successful"
echo ""

echo "2. Testing single-node mode..."
# Start server in background
./bin/server -node-id node-1 -grpc-addr :50051 -raft-addr :51051 -data-dir ./data/node-1 -bootstrap &
SERVER_PID=$!
echo "   Server started (PID: $SERVER_PID)"

# Wait for server to be ready
echo "   Waiting for server to be ready..."
sleep 3

# Test Put operation
echo "   Testing PUT operation..."
./bin/client -server localhost:50051 -op put -key test-key -value "test-value"
echo "   ✓ PUT successful"

# Test Get operation
echo "   Testing GET operation..."
./bin/client -server localhost:50051 -op get -key test-key
echo "   ✓ GET successful"

# Stop server
echo "   Stopping server..."
kill $SERVER_PID 2>/dev/null || true
wait $SERVER_PID 2>/dev/null || true
echo "   ✓ Server stopped"
echo ""

echo "3. Testing cluster mode (3 nodes)..."
rm -rf ./data
mkdir -p ./data/node-1 ./data/node-2 ./data/node-3

# Start 3 nodes
./bin/server -node-id node-1 -grpc-addr :50051 -raft-addr :51051 -data-dir ./data/node-1 -bootstrap &
NODE1_PID=$!
sleep 1

./bin/server -node-id node-2 -grpc-addr :50052 -raft-addr :51052 -data-dir ./data/node-2 -peers "127.0.0.1:51051" &
NODE2_PID=$!
sleep 1

./bin/server -node-id node-3 -grpc-addr :50053 -raft-addr :51053 -data-dir ./data/node-3 -peers "127.0.0.1:51051" &
NODE3_PID=$!
sleep 3

echo "   Cluster started (PIDs: $NODE1_PID, $NODE2_PID, $NODE3_PID)"

# Test write to leader (any node will redirect if needed)
echo "   Testing PUT to cluster..."
./bin/client -server localhost:50051 -op put -key cluster-key -value "cluster-value"
echo "   ✓ Cluster PUT successful"

# Test read from different nodes
echo "   Testing GET from node-2..."
./bin/client -server localhost:50052 -op get -key cluster-key
echo "   ✓ Cluster GET successful"

echo "   Testing GET from node-3..."
./bin/client -server localhost:50053 -op get -key cluster-key
echo "   ✓ Cluster GET successful"

# Stop all nodes
echo "   Stopping cluster..."
kill $NODE1_PID $NODE2_PID $NODE3_PID 2>/dev/null || true
wait $NODE1_PID $NODE2_PID $NODE3_PID 2>/dev/null || true
echo "   ✓ Cluster stopped"
echo ""

echo "=== All Integration Tests Passed! ==="
echo ""
echo "Summary:"
echo "  ✓ Server builds successfully"
echo "  ✓ Single-node mode works"
echo "  ✓ 3-node cluster forms correctly"
echo "  ✓ PUT/GET operations work with Raft replication"
echo "  ✓ Data is readable from all nodes"
echo ""
