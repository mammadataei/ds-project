package kv

import (
	"context"
	"fmt"

	kvpb "github.com/ds-project/pkg/api"
)

// Service implements the KVServiceServer interface
type Service struct {
	kvpb.UnimplementedKVServiceServer
	storage Storage
}

// Storage defines the interface for the storage layer
type Storage interface {
	Put(key string, value []byte) error
	Get(key string) ([]byte, bool, error)
}

// NewService creates a new KV service instance
func NewService() *Service {
	return &Service{
		storage: NewMemoryStorage(),
	}
}

// Put writes a key-value pair to the store
func (s *Service) Put(ctx context.Context, req *kvpb.PutRequest) (*kvpb.PutResponse, error) {
	if err := s.storage.Put(req.Key, req.Value); err != nil {
		return nil, fmt.Errorf("put failed: %w", err)
	}
	return &kvpb.PutResponse{
		Ok:     true,
		Leader: "node-1",
	}, nil
}

// Get retrieves a value by key from the store
func (s *Service) Get(ctx context.Context, req *kvpb.GetRequest) (*kvpb.GetResponse, error) {
	value, found, err := s.storage.Get(req.Key)
	if err != nil {
		return nil, fmt.Errorf("get failed: %w", err)
	}
	return &kvpb.GetResponse{
		Value: value,
		Found: found,
	}, nil
}

// Watch subscribes to changes for keys matching a prefix pattern
func (s *Service) Watch(req *kvpb.WatchRequest, stream kvpb.KVService_WatchServer) error {
	return fmt.Errorf("watch not implemented")
}
