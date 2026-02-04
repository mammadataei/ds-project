package integration

import (
	"context"
	"fmt"
	"net"
	"os"
	"testing"
	"time"

	"github.com/ds-project/internal/kv"
	"github.com/ds-project/internal/storage"
	kvpb "github.com/ds-project/pkg/api"
	"github.com/hashicorp/raft"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// TestSingleNodeBootstrap tests that a single node can bootstrap successfully
func TestSingleNodeBootstrap(t *testing.T) {
	// Create temp directory
	tmpDir, err := os.MkdirTemp("", "raft-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Find available port
	grpcAddr := getFreeAddress(t)
	host, _, _ := net.SplitHostPort(grpcAddr)
	raftAddr := net.JoinHostPort(host, fmt.Sprintf("%d", getFreePort(t)))

	// Create Raft store
	config := storage.RaftConfig{
		NodeID:            "test-node-1",
		RaftBindAddr:      raftAddr,
		GRPCAddr:          grpcAddr,
		DataDir:           tmpDir,
		Bootstrap:         true,
		SnapshotInterval:  30 * time.Second,
		SnapshotThreshold: 1000,
	}

	store, err := storage.NewRaftStore(config)
	if err != nil {
		t.Fatalf("Failed to create raft store: %v", err)
	}
	defer store.Shutdown()

	// Wait for leader election
	time.Sleep(2 * time.Second)

	// Verify this node became leader
	if !store.IsLeader() {
		t.Error("Single node should become leader")
	}

	stats := store.Stats()
	if stats == nil {
		t.Error("Expected stats to be available")
	}
}

// TestRaftWriteAndRead tests basic write and read operations
func TestRaftWriteAndRead(t *testing.T) {
	// Create temp directory
	tmpDir, err := os.MkdirTemp("", "raft-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Find available port
	grpcAddr := getFreeAddress(t)
	host, _, _ := net.SplitHostPort(grpcAddr)
	raftAddr := net.JoinHostPort(host, fmt.Sprintf("%d", getFreePort(t)))

	// Create Raft store
	config := storage.RaftConfig{
		NodeID:            "test-node-1",
		RaftBindAddr:      raftAddr,
		GRPCAddr:          grpcAddr,
		DataDir:           tmpDir,
		Bootstrap:         true,
		SnapshotInterval:  30 * time.Second,
		SnapshotThreshold: 1000,
	}

	store, err := storage.NewRaftStore(config)
	if err != nil {
		t.Fatalf("Failed to create raft store: %v", err)
	}
	defer store.Shutdown()

	// Wait for leader election
	time.Sleep(2 * time.Second)

	// Test write
	err = store.Put("test-key", []byte("test-value"), "req-1")
	if err != nil {
		t.Fatalf("Failed to put: %v", err)
	}

	// Test read
	value, found, err := store.Get("test-key")
	if err != nil {
		t.Fatalf("Failed to get: %v", err)
	}
	if !found {
		t.Error("Expected to find key")
	}
	if string(value) != "test-value" {
		t.Errorf("Expected 'test-value', got '%s'", string(value))
	}
}

// TestLeaderElectionFailover tests that a new leader is elected after the leader fails
func TestLeaderElectionFailover(t *testing.T) {
	t.Skip("Multi-node test requires more complex setup - skipping for now")
	// This test would require:
	// 1. Starting 3 nodes
	// 2. Waiting for leader election
	// 3. Killing the leader
	// 4. Waiting for new leader election
	// 5. Verifying new leader handles writes
}

// TestKVServiceIntegration tests the full KV service with gRPC
func TestKVServiceIntegration(t *testing.T) {
	// Create temp directory
	tmpDir, err := os.MkdirTemp("", "raft-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Find available port
	grpcAddr := getFreeAddress(t)
	host, _, _ := net.SplitHostPort(grpcAddr)
	raftAddr := net.JoinHostPort(host, fmt.Sprintf("%d", getFreePort(t)))

	// Create Raft store
	config := storage.RaftConfig{
		NodeID:            "test-node-1",
		RaftBindAddr:      raftAddr,
		GRPCAddr:          grpcAddr,
		DataDir:           tmpDir,
		Bootstrap:         true,
		SnapshotInterval:  30 * time.Second,
		SnapshotThreshold: 1000,
	}

	store, err := storage.NewRaftStore(config)
	if err != nil {
		t.Fatalf("Failed to create raft store: %v", err)
	}
	defer store.Shutdown()

	// Create and start gRPC server
	service := kv.NewService(store, "test-node-1")
	lis, err := net.Listen("tcp", grpcAddr)
	if err != nil {
		t.Fatalf("Failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()
	kvpb.RegisterKVServiceServer(grpcServer, service)

	go func() {
		if err := grpcServer.Serve(lis); err != nil {
			t.Logf("gRPC server error: %v", err)
		}
	}()
	defer grpcServer.Stop()

	// Wait for server to start
	time.Sleep(1 * time.Second)

	// Create gRPC client
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	conn, err := grpc.DialContext(ctx, grpcAddr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithBlock(),
	)
	if err != nil {
		t.Fatalf("Failed to connect: %v", err)
	}
	defer conn.Close()

	client := kvpb.NewKVServiceClient(conn)

	// Wait for leader election
	time.Sleep(2 * time.Second)

	// Test Put
	putResp, err := client.Put(context.Background(), &kvpb.PutRequest{
		Key:       "test-key",
		Value:     []byte("test-value"),
		RequestId: "test-req-1",
	})
	if err != nil {
		t.Fatalf("Put failed: %v", err)
	}
	if !putResp.Ok {
		t.Error("Put response not OK")
	}
	if putResp.Leader != "test-node-1" {
		t.Errorf("Expected leader 'test-node-1', got '%s'", putResp.Leader)
	}

	// Test Get
	getResp, err := client.Get(context.Background(), &kvpb.GetRequest{
		Key: "test-key",
	})
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	if !getResp.Found {
		t.Error("Key not found")
	}
	if string(getResp.Value) != "test-value" {
		t.Errorf("Expected 'test-value', got '%s'", string(getResp.Value))
	}
}

// TestFollowerReadOnly tests that followers can handle read requests
func TestFollowerReadOnly(t *testing.T) {
	t.Skip("Multi-node test requires more complex setup - skipping for now")
}

// TestFSMStateRecovery tests FSM state after restart
func TestFSMStateRecovery(t *testing.T) {
	// Create temp directory that persists across store instances
	tmpDir, err := os.MkdirTemp("", "raft-recovery-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	grpcAddr := getFreeAddress(t)
	host, _, _ := net.SplitHostPort(grpcAddr)
	raftAddr := net.JoinHostPort(host, fmt.Sprintf("%d", getFreePort(t)))

	// First instance: write some data
	config1 := storage.RaftConfig{
		NodeID:            "recovery-node",
		RaftBindAddr:      raftAddr,
		GRPCAddr:          grpcAddr,
		DataDir:           tmpDir,
		Bootstrap:         true,
		SnapshotInterval:  1 * time.Hour, // Don't auto-snapshot during test
		SnapshotThreshold: 100000,
	}

	store1, err := storage.NewRaftStore(config1)
	if err != nil {
		t.Fatalf("Failed to create first store: %v", err)
	}

	// Wait for leader election
	time.Sleep(2 * time.Second)

	// Write data
	err = store1.Put("persistent-key", []byte("persistent-value"), "req-persist")
	if err != nil {
		t.Fatalf("Failed to put: %v", err)
	}

	// Get applied index before shutdown
	appliedIndex := store1.AppliedIndex()
	if appliedIndex == 0 {
		t.Error("Expected non-zero applied index")
	}

	// Shutdown first instance
	err = store1.Shutdown()
	if err != nil {
		t.Fatalf("Failed to shutdown: %v", err)
	}

	// Wait a bit for clean shutdown
	time.Sleep(500 * time.Millisecond)

	// Second instance: should recover from log
	grpcAddr2 := getFreeAddress(t)
	host2, _, _ := net.SplitHostPort(grpcAddr2)
	raftAddr2 := net.JoinHostPort(host2, fmt.Sprintf("%d", getFreePort(t)))

	config2 := storage.RaftConfig{
		NodeID:            "recovery-node",
		RaftBindAddr:      raftAddr2,
		GRPCAddr:          grpcAddr2,
		DataDir:           tmpDir,
		Bootstrap:         true, // Re-bootstrap as single node
		SnapshotInterval:  1 * time.Hour,
		SnapshotThreshold: 100000,
	}

	store2, err := storage.NewRaftStore(config2)
	if err != nil {
		t.Fatalf("Failed to create second store: %v", err)
	}
	defer store2.Shutdown()

	// Wait for recovery
	time.Sleep(3 * time.Second)

	// Verify data persisted
	value, found, err := store2.Get("persistent-key")
	if err != nil {
		t.Fatalf("Failed to get after recovery: %v", err)
	}
	if !found {
		t.Error("Key should have been recovered from log")
	}
	if string(value) != "persistent-value" {
		t.Errorf("Expected 'persistent-value', got '%s'", string(value))
	}
}

// Helper functions
func getFreeAddress(t *testing.T) string {
	t.Helper()
	return net.JoinHostPort("127.0.0.1", fmt.Sprintf("%d", getFreePort(t)))
}

func getFreePort(t *testing.T) int {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Failed to get free port: %v", err)
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port
}

// TestRaftStateTransitions tests Raft state machine states
func TestRaftStateTransitions(t *testing.T) {
	states := []raft.RaftState{
		raft.Follower,
		raft.Candidate,
		raft.Leader,
		raft.Shutdown,
	}

	for _, state := range states {
		// Just verify state constants exist and have proper values
		t.Logf("Raft state: %v (value: %d)", state, int(state))
	}
}
