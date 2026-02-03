package storage

import (
	"encoding/json"
	"fmt"
	"io"
	"testing"
	"time"

	"github.com/hashicorp/raft"
)

func TestFSMApply(t *testing.T) {
	fsm := NewFSM()

	// Create a log entry for Put operation
	entry := LogEntry{
		Type:      "put",
		Key:       "test-key",
		Value:     []byte("test-value"),
		RequestID: "req-123",
		Timestamp: time.Now(),
	}

	data, err := json.Marshal(entry)
	if err != nil {
		t.Fatalf("Failed to marshal entry: %v", err)
	}

	log := &raft.Log{
		Index: 1,
		Data:  data,
	}

	// Apply the log entry
	result := fsm.Apply(log)
	if result != nil {
		t.Errorf("Expected nil result, got: %v", result)
	}

	// Verify the data was stored
	value, found := fsm.Get("test-key")
	if !found {
		t.Error("Expected key to be found")
	}
	if string(value) != "test-value" {
		t.Errorf("Expected value 'test-value', got '%s'", string(value))
	}

	// Check applied index
	if fsm.AppliedIndex() != 1 {
		t.Errorf("Expected applied index 1, got %d", fsm.AppliedIndex())
	}
}

func TestFSMApplyUnknownType(t *testing.T) {
	fsm := NewFSM()

	entry := LogEntry{
		Type:      "unknown",
		Key:       "test-key",
		Value:     []byte("test-value"),
		Timestamp: time.Now(),
	}

	data, _ := json.Marshal(entry)
	log := &raft.Log{Index: 1, Data: data}

	result := fsm.Apply(log)
	if result == nil {
		t.Error("Expected error for unknown type, got nil")
	}
}

func TestFSMGetNotFound(t *testing.T) {
	fsm := NewFSM()

	value, found := fsm.Get("non-existent-key")
	if found {
		t.Error("Expected key to not be found")
	}
	if value != nil {
		t.Error("Expected nil value for non-existent key")
	}
}

func TestFSMSnapshot(t *testing.T) {
	fsm := NewFSM()

	// Add some data
	fsm.mu.Lock()
	fsm.data["key1"] = []byte("value1")
	fsm.data["key2"] = []byte("value2")
	fsm.applied = 2
	fsm.mu.Unlock()

	// Create snapshot
	snapshot, err := fsm.Snapshot()
	if err != nil {
		t.Fatalf("Failed to create snapshot: %v", err)
	}

	// Verify it's the correct type
	fsmSnapshot, ok := snapshot.(*FSMSnapshot)
	if !ok {
		t.Fatal("Snapshot is not FSMSnapshot type")
	}

	if len(fsmSnapshot.Data) != 2 {
		t.Errorf("Expected 2 entries in snapshot, got %d", len(fsmSnapshot.Data))
	}

	if fsmSnapshot.Applied != 2 {
		t.Errorf("Expected applied index 2, got %d", fsmSnapshot.Applied)
	}
}

// pipeReader simulates a ReadCloser for testing
type pipeReader struct {
	data   []byte
	offset int
}

func (p *pipeReader) Read(b []byte) (n int, err error) {
	if p.offset >= len(p.data) {
		return 0, io.EOF
	}
	n = copy(b, p.data[p.offset:])
	p.offset += n
	return n, nil
}

func (p *pipeReader) Close() error {
	return nil
}

func TestFSMRestore(t *testing.T) {
	fsm := NewFSM()

	// Create a snapshot to restore from
	snapshot := &FSMSnapshot{
		Data: map[string][]byte{
			"restored-key": []byte("restored-value"),
		},
		Applied: 5,
	}

	// Serialize the snapshot
	data, _ := json.Marshal(snapshot)

	// Create a mock ReadCloser
	pr := &pipeReader{data: data}

	// Restore
	err := fsm.Restore(pr)
	if err != nil {
		t.Fatalf("Failed to restore: %v", err)
	}

	// Verify restored data
	value, found := fsm.Get("restored-key")
	if !found {
		t.Error("Expected restored key to be found")
	}
	if string(value) != "restored-value" {
		t.Errorf("Expected 'restored-value', got '%s'", string(value))
	}

	if fsm.AppliedIndex() != 5 {
		t.Errorf("Expected applied index 5, got %d", fsm.AppliedIndex())
	}
}

func TestFSMConcurrentAccess(t *testing.T) {
	fsm := NewFSM()

	// Run concurrent writes
	done := make(chan bool, 10)
	for i := 0; i < 10; i++ {
		go func(idx int) {
			entry := LogEntry{
				Type:      "put",
				Key:       fmt.Sprintf("key-%d", idx),
				Value:     []byte(fmt.Sprintf("value-%d", idx)),
				Timestamp: time.Now(),
			}
			data, _ := json.Marshal(entry)
			log := &raft.Log{Index: uint64(idx + 1), Data: data}
			fsm.Apply(log)
			done <- true
		}(i)
	}

	// Wait for all goroutines
	for i := 0; i < 10; i++ {
		<-done
	}

	// Verify all keys exist
	for i := 0; i < 10; i++ {
		key := fmt.Sprintf("key-%d", i)
		_, found := fsm.Get(key)
		if !found {
			t.Errorf("Expected key %s to be found", key)
		}
	}
}
