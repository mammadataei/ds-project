package storage

import (
	"encoding/json"
	"fmt"

	"github.com/hashicorp/raft"
)

// FSMSnapshot implements raft.FSMSnapshot for persisting FSM state
type FSMSnapshot struct {
	Data    map[string][]byte `json:"data"`
	Applied uint64            `json:"applied"`
}

// Persist writes the snapshot to the given sink
func (f *FSMSnapshot) Persist(sink raft.SnapshotSink) error {
	data, err := json.Marshal(f)
	if err != nil {
		sink.Cancel()
		return fmt.Errorf("failed to marshal snapshot: %w", err)
	}

	if _, err := sink.Write(data); err != nil {
		sink.Cancel()
		return fmt.Errorf("failed to write snapshot: %w", err)
	}

	return sink.Close()
}

// Release is called when the snapshot is no longer needed
func (f *FSMSnapshot) Release() {
	// Nothing to release
}
