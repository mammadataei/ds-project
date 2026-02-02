package health

import (
	"context"
	"sync"

	"google.golang.org/grpc"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
)

// Service implements the standard gRPC health checking protocol
type Service struct {
	healthpb.UnimplementedHealthServer
	mu     sync.RWMutex
	status map[string]healthpb.HealthCheckResponse_ServingStatus
}

// NewService creates a new health service instance
func NewService() *Service {
	s := &Service{
		status: make(map[string]healthpb.HealthCheckResponse_ServingStatus),
	}
	s.status[""] = healthpb.HealthCheckResponse_SERVING
	s.status["kv.v1.KVService"] = healthpb.HealthCheckResponse_SERVING
	return s
}

// Register registers the health service with a gRPC server
func (s *Service) Register(server *grpc.Server) {
	healthpb.RegisterHealthServer(server, s)
}

// Check implements the health check RPC
func (s *Service) Check(ctx context.Context, req *healthpb.HealthCheckRequest) (*healthpb.HealthCheckResponse, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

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
