package kv

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/ds-project/internal/storage"
	kvpb "github.com/ds-project/pkg/api"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Service implements the KVServiceServer interface
type Service struct {
	kvpb.UnimplementedKVServiceServer
	storage    *storage.RaftStore
	nodeID     string
	mu         sync.RWMutex
	watchers   map[string][]kvpb.KVService_WatchServer
	dedupCache map[string]*dedupEntry
	dedupMu    sync.RWMutex
}

type dedupEntry struct {
	response  interface{}
	timestamp time.Time
}

const (
	maxDedupCacheSize = 10000
	dedupCacheTTL     = 5 * time.Minute
)

// NewService creates a new KV service instance with Raft storage
func NewService(store *storage.RaftStore, nodeID string) *Service {
	s := &Service{
		storage:    store,
		nodeID:     nodeID,
		watchers:   make(map[string][]kvpb.KVService_WatchServer),
		dedupCache: make(map[string]*dedupEntry),
	}

	// Start cleanup goroutine for dedup cache
	go s.cleanupDedupCache()

	return s
}

// Put writes a key-value pair to the store via Raft consensus
func (s *Service) Put(ctx context.Context, req *kvpb.PutRequest) (*kvpb.PutResponse, error) {
	// Validate request
	if req.Key == "" {
		return nil, status.Error(codes.InvalidArgument, "key cannot be empty")
	}

	// Generate request ID if not provided
	requestID := req.RequestId
	if requestID == "" {
		requestID = generateRequestID()
		log.Printf("Warning: request_id not provided, idempotency not guaranteed for key: %s", req.Key)
	}

	// Check for duplicate request
	s.dedupMu.RLock()
	if entry, exists := s.dedupCache[requestID]; exists {
		s.dedupMu.RUnlock()
		if resp, ok := entry.response.(*kvpb.PutResponse); ok {
			log.Printf("Deduplicated Put request: %s", requestID)
			return resp, nil
		}
	} else {
		s.dedupMu.RUnlock()
	}

	// Check if we're the leader
	if !s.storage.IsLeader() {
		leader := s.storage.Leader()
		return nil, status.Errorf(codes.FailedPrecondition, "not leader, current leader: %s", leader)
	}

	// Apply through Raft
	if err := s.storage.Put(req.Key, req.Value, requestID); err != nil {
		return nil, status.Errorf(codes.Internal, "failed to replicate: %v", err)
	}

	// Notify watchers
	s.notifyWatchers(req.Key, req.Value)

	// Create response
	resp := &kvpb.PutResponse{
		Ok:     true,
		Leader: s.nodeID,
	}

	// Cache the response for deduplication
	s.dedupMu.Lock()
	s.dedupCache[requestID] = &dedupEntry{
		response:  resp,
		timestamp: time.Now(),
	}
	s.dedupMu.Unlock()

	return resp, nil
}

// Get retrieves a value by key from the local state machine
func (s *Service) Get(ctx context.Context, req *kvpb.GetRequest) (*kvpb.GetResponse, error) {
	if req.Key == "" {
		return nil, status.Error(codes.InvalidArgument, "key cannot be empty")
	}

	value, found, err := s.storage.Get(req.Key)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "get failed: %v", err)
	}

	return &kvpb.GetResponse{
		Value: value,
		Found: found,
	}, nil
}

// Watch subscribes to changes for keys matching a prefix pattern
func (s *Service) Watch(req *kvpb.WatchRequest, stream kvpb.KVService_WatchServer) error {
	// Watch only available on leader for consistency
	if !s.storage.IsLeader() {
		return status.Errorf(codes.FailedPrecondition, "watch only available on leader")
	}

	prefix := req.KeyPrefix

	s.mu.Lock()
	s.watchers[prefix] = append(s.watchers[prefix], stream)
	s.mu.Unlock()

	// Keep the stream open until client disconnects
	<-stream.Context().Done()

	// Clean up watcher on disconnect
	s.mu.Lock()
	streams := s.watchers[prefix]
	for i, w := range streams {
		if w == stream {
			s.watchers[prefix] = append(streams[:i], streams[i+1:]...)
			break
		}
	}
	s.mu.Unlock()

	return stream.Context().Err()
}

// notifyWatchers sends events to all matching watchers
func (s *Service) notifyWatchers(key string, value []byte) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	event := &kvpb.WatchEvent{
		Key:       key,
		Value:     value,
		Timestamp: time.Now().UnixNano(),
		EventType: kvpb.EventType_EVENT_TYPE_PUT,
	}

	// Check exact key watchers
	if streams, ok := s.watchers[key]; ok {
		for _, stream := range streams {
			if err := stream.Send(event); err != nil {
				log.Printf("Failed to send watch event: %v", err)
			}
		}
	}

	// Check prefix watchers
	for prefix, streams := range s.watchers {
		if prefix != "" && len(key) >= len(prefix) && key[:len(prefix)] == prefix {
			for _, stream := range streams {
				if err := stream.Send(event); err != nil {
					log.Printf("Failed to send watch event: %v", err)
				}
			}
		}
	}
}

// cleanupDedupCache periodically removes expired entries
func (s *Service) cleanupDedupCache() {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		s.dedupMu.Lock()
		now := time.Now()
		for id, entry := range s.dedupCache {
			if now.Sub(entry.timestamp) > dedupCacheTTL {
				delete(s.dedupCache, id)
			}
		}

		// Also enforce max size by removing oldest entries
		if len(s.dedupCache) > maxDedupCacheSize {
			// Find and remove oldest entries
			type entryWithID struct {
				id    string
				entry *dedupEntry
			}
			entries := make([]entryWithID, 0, len(s.dedupCache))
			for id, entry := range s.dedupCache {
				entries = append(entries, entryWithID{id, entry})
			}

			// Simple approach: remove 10% of entries
			removeCount := len(entries) / 10
			for i := 0; i < removeCount && i < len(entries); i++ {
				delete(s.dedupCache, entries[i].id)
			}
		}
		s.dedupMu.Unlock()
	}
}

// generateRequestID generates a simple unique request ID
func generateRequestID() string {
	return fmt.Sprintf("%d-%d", time.Now().UnixNano(), time.Now().Unix())
}
