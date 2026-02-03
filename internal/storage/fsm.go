package storage

import (
	"encoding/json"
	"fmt"
	"io"
	"sync"
	"time"

	"github.com/hashicorp/raft"
)

// LogEntry represents a single operation in the Raft log
type LogEntry struct {
	Type      string    `json:"type"`
	Key       string    `json:"key"`
	Value     []byte    `json:"value"`
	RequestID string    `json:"request_id"`
	Timestamp time.Time `json:"timestamp"`
}

// FSM implements the raft.FSM interface for the key-value store
type FSM struct {
	mu      sync.RWMutex
	data    map[string][]byte
	applied uint64
}

// NewFSM creates a new FSM instance
func NewFSM() *FSM {
	return &FSM{
		data: make(map[string][]byte),
	}
}

// Apply applies a Raft log entry to the FSM
func (f *FSM) Apply(log *raft.Log) interface{} {
	f.mu.Lock()
	defer f.mu.Unlock()

	var entry LogEntry
	if err := json.Unmarshal(log.Data, &entry); err != nil {
		return fmt.Errorf("failed to unmarshal log entry: %w", err)
	}

	switch entry.Type {
	case "put":
		f.data[entry.Key] = entry.Value
		f.applied = log.Index
		return nil
	default:
		return fmt.Errorf("unknown log entry type: %s", entry.Type)
	}
}

// Snapshot returns a snapshot of the FSM state
func (f *FSM) Snapshot() (raft.FSMSnapshot, error) {
	f.mu.RLock()
	defer f.mu.RUnlock()

	// Clone the data map
	dataClone := make(map[string][]byte, len(f.data))
	for k, v := range f.data {
		dataClone[k] = v
	}

	return &FSMSnapshot{
		Data:    dataClone,
		Applied: f.applied,
	}, nil
}

// Restore restores the FSM from a snapshot
func (f *FSM) Restore(rc io.ReadCloser) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	var snapshot FSMSnapshot
	if err := json.NewDecoder(rc).Decode(&snapshot); err != nil {
		return fmt.Errorf("failed to decode snapshot: %w", err)
	}

	f.data = snapshot.Data
	f.applied = snapshot.Applied
	return nil
}

// Get retrieves a value from the FSM
func (f *FSM) Get(key string) ([]byte, bool) {
	f.mu.RLock()
	defer f.mu.RUnlock()

	value, exists := f.data[key]
	if !exists {
		return nil, false
	}
	// Return a copy to prevent external modification
	valueCopy := make([]byte, len(value))
	copy(valueCopy, value)
	return valueCopy, true
}

// AppliedIndex returns the last applied log index
func (f *FSM) AppliedIndex() uint64 {
	f.mu.RLock()
	defer f.mu.RUnlock()
	return f.applied
}
