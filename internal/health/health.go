package health

import (
	"context"
	"sync"

	"github.com/hashicorp/raft"
	"google.golang.org/grpc"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
)

// RaftStateGetter interface to check Raft state
type RaftStateGetter interface {
	State() raft.RaftState
	LastIndex() uint64
}

// Service implements the standard gRPC health checking protocol
type Service struct {
	healthpb.UnimplementedHealthServer
	mu          sync.RWMutex
	status      map[string]healthpb.HealthCheckResponse_ServingStatus
	raftState   RaftStateGetter
	initialized bool
}

// NewService creates a new health service instance
func NewService() *Service {
	s := &Service{
		status: make(map[string]healthpb.HealthCheckResponse_ServingStatus),
	}
	s.status[""] = healthpb.HealthCheckResponse_NOT_SERVING
	s.status["kv.v1.KVService"] = healthpb.HealthCheckResponse_NOT_SERVING
	return s
}

// SetRaftStateSetter sets the Raft state getter for health checks
func (s *Service) SetRaftStateGetter(getter RaftStateGetter) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.raftState = getter
}

// Register registers the health service with a gRPC server
func (s *Service) Register(server *grpc.Server) {
	healthpb.RegisterHealthServer(server, s)
}

// Check implements the health check RPC with Raft awareness
func (s *Service) Check(ctx context.Context, req *healthpb.HealthCheckRequest) (*healthpb.HealthCheckResponse, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	// Check Raft state if available
	if s.raftState != nil {
		raftState := s.raftState.State()
		lastIndex := s.raftState.LastIndex()

		// For liveness: just check if process is running
		if req.Service == "" {
			// Overall health - check if Raft is initialized
			if lastIndex > 0 || raftState != raft.Shutdown {
				return &healthpb.HealthCheckResponse{
					Status: healthpb.HealthCheckResponse_SERVING,
				}, nil
			}
			return &healthpb.HealthCheckResponse{
				Status: healthpb.HealthCheckResponse_NOT_SERVING,
			}, nil
		}

		// For readiness: check if part of cluster
		if req.Service == "kv.v1.KVService" {
			// Ready if Raft is running (either leader or follower)
			if raftState == raft.Leader || raftState == raft.Follower || raftState == raft.Candidate {
				return &healthpb.HealthCheckResponse{
					Status: healthpb.HealthCheckResponse_SERVING,
				}, nil
			}
			return &healthpb.HealthCheckResponse{
				Status: healthpb.HealthCheckResponse_NOT_SERVING,
			}, nil
		}
	}

	// Fallback to static status
	status, exists := s.status[req.Service]
	if !exists {
		status = healthpb.HealthCheckResponse_SERVICE_UNKNOWN
	}

	return &healthpb.HealthCheckResponse{
		Status: status,
	}, nil
}

// Watch implements the streaming health check RPC
func (s *Service) Watch(req *healthpb.HealthCheckRequest, stream healthpb.Health_WatchServer) error {
	return nil
}

// SetServingStatus updates the serving status of a service
func (s *Service) SetServingStatus(service string, status healthpb.HealthCheckResponse_ServingStatus) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.status[service] = status
}
