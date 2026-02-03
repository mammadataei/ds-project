package storage

import (
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"time"

	"github.com/hashicorp/raft"
	raftboltdb "github.com/hashicorp/raft-boltdb"
)

// RaftConfig holds configuration for the Raft store
type RaftConfig struct {
	NodeID            string
	RaftBindAddr      string
	GRPCAddr          string
	DataDir           string
	Peers             []string
	Bootstrap         bool
	SnapshotInterval  time.Duration
	SnapshotThreshold uint64
}

// RaftStore manages the Raft consensus and storage
type RaftStore struct {
	config      RaftConfig
	raft        *raft.Raft
	fsm         *FSM
	logStore    raft.LogStore
	stableStore raft.StableStore
	snapStore   raft.SnapshotStore
	transport   *raft.NetworkTransport
}

// NewRaftStore creates and initializes a new Raft store
func NewRaftStore(config RaftConfig) (*RaftStore, error) {
	// Create data directory
	if err := os.MkdirAll(config.DataDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create data directory: %w", err)
	}

	store := &RaftStore{
		config: config,
		fsm:    NewFSM(),
	}

	// Create BoltDB stores
	boltDB, err := raftboltdb.NewBoltStore(filepath.Join(config.DataDir, "raft.db"))
	if err != nil {
		return nil, fmt.Errorf("failed to create bolt store: %w", err)
	}
	store.logStore = boltDB
	store.stableStore = boltDB

	// Create snapshot store
	snapStore, err := raft.NewFileSnapshotStore(config.DataDir, 2, os.Stderr)
	if err != nil {
		return nil, fmt.Errorf("failed to create snapshot store: %w", err)
	}
	store.snapStore = snapStore

	// Create transport
	addr, err := net.ResolveTCPAddr("tcp", config.RaftBindAddr)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve bind address: %w", err)
	}

	transport, err := raft.NewTCPTransport(addr.String(), addr, 3, 10*time.Second, os.Stderr)
	if err != nil {
		return nil, fmt.Errorf("failed to create transport: %w", err)
	}
	store.transport = transport

	// Raft configuration
	raftConfig := raft.DefaultConfig()
	raftConfig.LocalID = raft.ServerID(config.NodeID)
	raftConfig.SnapshotInterval = config.SnapshotInterval
	if raftConfig.SnapshotInterval == 0 {
		raftConfig.SnapshotInterval = 5 * time.Minute
	}
	raftConfig.SnapshotThreshold = config.SnapshotThreshold
	if raftConfig.SnapshotThreshold == 0 {
		raftConfig.SnapshotThreshold = 10000
	}
	raftConfig.LogLevel = "INFO"

	// Create Raft instance
	r, err := raft.NewRaft(raftConfig, store.fsm, store.logStore, store.stableStore, store.snapStore, transport)
	if err != nil {
		return nil, fmt.Errorf("failed to create raft: %w", err)
	}
	store.raft = r

	// Bootstrap or join cluster
	if config.Bootstrap {
		configuration := raft.Configuration{
			Servers: []raft.Server{
				{
					ID:      raft.ServerID(config.NodeID),
					Address: transport.LocalAddr(),
				},
			},
		}
		for _, peer := range config.Peers {
			configuration.Servers = append(configuration.Servers, raft.Server{
				ID:      raft.ServerID(peer),
				Address: raft.ServerAddress(peer),
			})
		}
		if err := r.BootstrapCluster(configuration).Error(); err != nil {
			// Ignore "node already exists" error - means we're rejoining
			if err.Error() != "node already exists" {
				r.Shutdown()
				return nil, fmt.Errorf("failed to bootstrap cluster: %w", err)
			}
		}
	}

	return store, nil
}

// Put applies a put operation through Raft
func (s *RaftStore) Put(key string, value []byte, requestID string) error {
	if s.raft.State() != raft.Leader {
		return fmt.Errorf("not leader")
	}

	entry := LogEntry{
		Type:      "put",
		Key:       key,
		Value:     value,
		RequestID: requestID,
		Timestamp: time.Now(),
	}

	data, err := json.Marshal(entry)
	if err != nil {
		return fmt.Errorf("failed to marshal log entry: %w", err)
	}

	future := s.raft.Apply(data, 10*time.Second)
	if err := future.Error(); err != nil {
		return fmt.Errorf("failed to apply log entry: %w", err)
	}

	return nil
}

// Get retrieves a value from the local state machine
func (s *RaftStore) Get(key string) ([]byte, bool, error) {
	value, exists := s.fsm.Get(key)
	return value, exists, nil
}

// IsLeader returns true if this node is the leader
func (s *RaftStore) IsLeader() bool {
	return s.raft.State() == raft.Leader
}

// Leader returns the address of the current leader
func (s *RaftStore) Leader() string {
	return string(s.raft.Leader())
}

// Shutdown gracefully shuts down the Raft store
func (s *RaftStore) Shutdown() error {
	if s.raft != nil {
		if err := s.raft.Shutdown().Error(); err != nil {
			return fmt.Errorf("failed to shutdown raft: %w", err)
		}
	}
	if s.transport != nil {
		s.transport.Close()
	}
	return nil
}

// Stats returns Raft statistics
func (s *RaftStore) Stats() map[string]string {
	if s.raft == nil {
		return nil
	}
	return s.raft.Stats()
}

// AppliedIndex returns the last applied log index
func (s *RaftStore) AppliedIndex() uint64 {
	return s.fsm.AppliedIndex()
}

// State returns the current Raft state (Leader, Follower, Candidate, etc.)
func (s *RaftStore) State() raft.RaftState {
	if s.raft == nil {
		return raft.Shutdown
	}
	return s.raft.State()
}

// LastIndex returns the last log index
func (s *RaftStore) LastIndex() uint64 {
	if s.raft == nil {
		return 0
	}
	return s.raft.LastIndex()
}
