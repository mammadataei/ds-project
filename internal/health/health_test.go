package health

import (
	"context"
	"testing"

	"github.com/hashicorp/raft"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
)

// mockRaftStateGetter implements RaftStateGetter for testing
type mockRaftStateGetter struct {
	state     raft.RaftState
	lastIndex uint64
}

func (m *mockRaftStateGetter) State() raft.RaftState {
	return m.state
}

func (m *mockRaftStateGetter) LastIndex() uint64 {
	return m.lastIndex
}

func TestNewService(t *testing.T) {
	svc := NewService()

	if svc == nil {
		t.Fatal("NewService() returned nil")
	}

	if svc.status == nil {
		t.Error("Service status map is nil")
	}

	// Check initial status
	if svc.status[""] != healthpb.HealthCheckResponse_NOT_SERVING {
		t.Error("Expected NOT_SERVING for empty service initially")
	}
}

func TestSetRaftStateGetter(t *testing.T) {
	svc := NewService()
	mock := &mockRaftStateGetter{state: raft.Leader, lastIndex: 100}

	svc.SetRaftStateGetter(mock)

	if svc.raftState == nil {
		t.Error("Raft state getter not set")
	}
}

func TestCheckOverallHealthWithRaft(t *testing.T) {
	svc := NewService()
	mock := &mockRaftStateGetter{state: raft.Leader, lastIndex: 100}
	svc.SetRaftStateGetter(mock)

	req := &healthpb.HealthCheckRequest{Service: ""}
	resp, err := svc.Check(context.Background(), req)

	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}

	if resp.Status != healthpb.HealthCheckResponse_SERVING {
		t.Errorf("Expected SERVING status, got %v", resp.Status)
	}
}

func TestCheckKVServiceHealth(t *testing.T) {
	svc := NewService()

	// Test as leader
	mock := &mockRaftStateGetter{state: raft.Leader, lastIndex: 50}
	svc.SetRaftStateGetter(mock)

	req := &healthpb.HealthCheckRequest{Service: "kv.v1.KVService"}
	resp, err := svc.Check(context.Background(), req)

	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}

	if resp.Status != healthpb.HealthCheckResponse_SERVING {
		t.Errorf("Expected SERVING status for leader, got %v", resp.Status)
	}

	// Test as follower
	mock.state = raft.Follower
	resp, err = svc.Check(context.Background(), req)

	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}

	if resp.Status != healthpb.HealthCheckResponse_SERVING {
		t.Errorf("Expected SERVING status for follower, got %v", resp.Status)
	}
}

func TestCheckNotServingWhenShutdown(t *testing.T) {
	svc := NewService()
	mock := &mockRaftStateGetter{state: raft.Shutdown, lastIndex: 0}
	svc.SetRaftStateGetter(mock)

	req := &healthpb.HealthCheckRequest{Service: ""}
	resp, err := svc.Check(context.Background(), req)

	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}

	if resp.Status != healthpb.HealthCheckResponse_NOT_SERVING {
		t.Errorf("Expected NOT_SERVING status for shutdown state, got %v", resp.Status)
	}
}

func TestCheckUnknownService(t *testing.T) {
	svc := NewService()

	req := &healthpb.HealthCheckRequest{Service: "unknown.service"}
	resp, err := svc.Check(context.Background(), req)

	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}

	if resp.Status != healthpb.HealthCheckResponse_SERVICE_UNKNOWN {
		t.Errorf("Expected SERVICE_UNKNOWN status, got %v", resp.Status)
	}
}

func TestCheckWithoutRaftState(t *testing.T) {
	svc := NewService()

	// First set a serving status manually
	svc.SetServingStatus("kv.v1.KVService", healthpb.HealthCheckResponse_SERVING)

	// Check without raft state getter set - should fallback to static status
	req := &healthpb.HealthCheckRequest{Service: "kv.v1.KVService"}
	resp, err := svc.Check(context.Background(), req)

	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}

	if resp.Status != healthpb.HealthCheckResponse_SERVING {
		t.Errorf("Expected SERVING status from fallback, got %v", resp.Status)
	}
}

func TestSetServingStatus(t *testing.T) {
	svc := NewService()

	svc.SetServingStatus("test.service", healthpb.HealthCheckResponse_SERVING)

	req := &healthpb.HealthCheckRequest{Service: "test.service"}
	resp, err := svc.Check(context.Background(), req)

	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}

	if resp.Status != healthpb.HealthCheckResponse_SERVING {
		t.Errorf("Expected SERVING status, got %v", resp.Status)
	}
}

func TestWatch(t *testing.T) {
	svc := NewService()

	req := &healthpb.HealthCheckRequest{Service: ""}
	// Watch implementation returns nil
	err := svc.Watch(req, nil)

	if err != nil {
		t.Errorf("Watch should return nil, got: %v", err)
	}
}
