package client

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/ds-project/internal/resilience"
	kvpb "github.com/ds-project/pkg/api"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

// ResilientKVClient provides a fault-tolerant client for the KV service
type ResilientKVClient struct {
	mu             sync.RWMutex
	servers        []string
	leader         string
	retryConfig    resilience.RetryConfig
	circuitBreaker *resilience.CircuitBreaker

	// Metrics
	retryCount     int
	circuitState   int
	requestLatency time.Duration
}

// ClientMetrics exposes client-side metrics
type ClientMetrics struct {
	RetryCount      int
	CircuitState    int
	LastRequestTime time.Duration
	LeaderAddress   string
}

// ClientOption allows configuring the client
type ClientOption func(*ResilientKVClient)

// WithRetryConfig sets a custom retry configuration
func WithRetryConfig(config resilience.RetryConfig) ClientOption {
	return func(c *ResilientKVClient) {
		c.retryConfig = config
	}
}

// WithCircuitBreakerConfig sets a custom circuit breaker configuration
func WithCircuitBreakerConfig(config resilience.CircuitBreakerConfig) ClientOption {
	return func(c *ResilientKVClient) {
		c.circuitBreaker = resilience.NewCircuitBreaker(config)
	}
}

// NewResilientClient creates a new resilient KV client
func NewResilientClient(servers []string, opts ...ClientOption) *ResilientKVClient {
	client := &ResilientKVClient{
		servers:        servers,
		retryConfig:    resilience.DefaultRetryConfig(),
		circuitBreaker: resilience.NewCircuitBreaker(resilience.DefaultCircuitBreakerConfig()),
	}

	for _, opt := range opts {
		opt(client)
	}

	return client
}

// Put writes a key-value pair with resilience patterns
func (c *ResilientKVClient) Put(ctx context.Context, key string, value []byte, requestID string) (*kvpb.PutResponse, error) {
	c.mu.RLock()
	leader := c.leader
	c.mu.RUnlock()

	var lastErr error

	// Try the known leader first
	if leader != "" {
		r, err := c.putWithRetry(ctx, leader, key, value, requestID)
		if err == nil {
			return r, nil
		}
		// If leader failed, try other servers
		c.discoverLeader(ctx)
	}

	// Try all servers
	for _, server := range c.servers {
		r, err := c.putWithRetry(ctx, server, key, value, requestID)
		if err == nil {
			c.mu.Lock()
			c.leader = server
			c.mu.Unlock()
			return r, nil
		}
		lastErr = err
	}

	return nil, fmt.Errorf("failed to put on any server: %w", lastErr)
}

// Get retrieves a value with resilience patterns
func (c *ResilientKVClient) Get(ctx context.Context, key string) (*kvpb.GetResponse, error) {
	c.mu.RLock()
	leader := c.leader
	servers := make([]string, len(c.servers))
	copy(servers, c.servers)
	c.mu.RUnlock()

	// Prioritize known leader
	serverList := []string{}
	if leader != "" {
		serverList = append(serverList, leader)
	}
	for _, s := range servers {
		if s != leader {
			serverList = append(serverList, s)
		}
	}

	var lastErr error
	for _, server := range serverList {
		r, err := c.getWithRetry(ctx, server, key)
		if err == nil {
			return r, nil
		}
		lastErr = err
	}

	return nil, fmt.Errorf("failed to get from any server: %w", lastErr)
}

// Metrics returns current client metrics
func (c *ResilientKVClient) Metrics() ClientMetrics {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return ClientMetrics{
		RetryCount:      c.retryCount,
		CircuitState:    int(c.circuitBreaker.State()),
		LastRequestTime: c.requestLatency,
		LeaderAddress:   c.leader,
	}
}

// putWithRetry performs a put operation with retry logic
func (c *ResilientKVClient) putWithRetry(ctx context.Context, server, key string, value []byte, requestID string) (*kvpb.PutResponse, error) {
	start := time.Now()
	defer func() {
		c.mu.Lock()
		c.requestLatency = time.Since(start)
		c.mu.Unlock()
	}()

	var putResp *kvpb.PutResponse
	err := c.circuitBreaker.Execute(func() error {
		return resilience.RetryWithBackoff(ctx, c.retryConfig, func() error {
			c.mu.Lock()
			c.retryCount++
			c.mu.Unlock()

			conn, client, err := c.connect(server)
			if err != nil {
				return err
			}
			defer conn.Close()

			reqCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
			defer cancel()

			r, err := client.Put(reqCtx, &kvpb.PutRequest{
				Key:       key,
				Value:     value,
				RequestId: requestID,
			})
			if err != nil {
				return c.handleError(err)
			}

			putResp = r
			return nil
		})
	})

	return putResp, err
}

// getWithRetry performs a get operation with retry logic
func (c *ResilientKVClient) getWithRetry(ctx context.Context, server, key string) (*kvpb.GetResponse, error) {
	start := time.Now()
	defer func() {
		c.mu.Lock()
		c.requestLatency = time.Since(start)
		c.mu.Unlock()
	}()

	var resp *kvpb.GetResponse
	err := c.circuitBreaker.Execute(func() error {
		return resilience.RetryWithBackoff(ctx, c.retryConfig, func() error {
			c.mu.Lock()
			c.retryCount++
			c.mu.Unlock()

			conn, client, err := c.connect(server)
			if err != nil {
				return err
			}
			defer conn.Close()

			ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
			defer cancel()

			r, err := client.Get(ctx, &kvpb.GetRequest{Key: key})
			if err != nil {
				return c.handleError(err)
			}

			resp = r
			return nil
		})
	})

	return resp, err
}

// connect establishes a gRPC connection to a server
func (c *ResilientKVClient) connect(server string) (*grpc.ClientConn, kvpb.KVServiceClient, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	conn, err := grpc.DialContext(ctx, server,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithBlock(),
	)
	if err != nil {
		return nil, nil, err
	}

	return conn, kvpb.NewKVServiceClient(conn), nil
}

// handleError determines if an error should trigger a retry
func (c *ResilientKVClient) handleError(err error) error {
	st, ok := status.FromError(err)
	if !ok {
		// Non-gRPC error, retryable
		return err
	}

	switch st.Code() {
	case codes.Unavailable, codes.DeadlineExceeded, codes.ResourceExhausted:
		// Retryable
		return err
	case codes.FailedPrecondition:
		// Not leader - update leader and retry
		c.discoverLeader(context.Background())
		return err
	default:
		// Non-retryable
		return &resilience.PermanentError{Err: err}
	}
}

// discoverLeader attempts to find the current leader
func (c *ResilientKVClient) discoverLeader(ctx context.Context) {
	for _, server := range c.servers {
		conn, _, err := c.connect(server)
		if err != nil {
			continue
		}
		defer conn.Close()

		// Try a simple operation to check if it's the leader
		client := kvpb.NewKVServiceClient(conn)
		_, err = client.Get(ctx, &kvpb.GetRequest{Key: "__health_check__"})
		if err == nil {
			// This server is reachable, mark as potential leader
			c.mu.Lock()
			c.leader = server
			c.mu.Unlock()
			return
		}
	}
}
