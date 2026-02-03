package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/ds-project/internal/resilience"
	kvpb "github.com/ds-project/pkg/api"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

func main() {
	var (
		serverAddr = flag.String("server", "localhost:50051", "Server address")
		key        = flag.String("key", "", "Key to operate on")
		value      = flag.String("value", "", "Value to put (for put operation)")
		operation  = flag.String("op", "get", "Operation: get, put, or watch")
	)
	flag.Parse()

	if *key == "" {
		log.Fatal("Key is required")
	}

	// Create client with resilience patterns
	client, err := NewKVClient(*serverAddr)
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}
	defer client.Close()

	switch *operation {
	case "get":
		err = client.Get(*key)
	case "put":
		if *value == "" {
			log.Fatal("Value is required for put operation")
		}
		err = client.Put(*key, []byte(*value))
	case "watch":
		err = client.Watch(*key)
	default:
		log.Fatalf("Unknown operation: %s", *operation)
	}

	if err != nil {
		log.Fatalf("Operation failed: %v", err)
	}
}

// KVClient wraps the gRPC client with resilience patterns
type KVClient struct {
	conn   *grpc.ClientConn
	client kvpb.KVServiceClient
}

// NewKVClient creates a new KV client with connection pooling and resilience
func NewKVClient(serverAddr string) (*KVClient, error) {
	// Create connection with timeout and keepalive
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	conn, err := grpc.DialContext(ctx, serverAddr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithBlock(),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to connect: %w", err)
	}

	return &KVClient{
		conn:   conn,
		client: kvpb.NewKVServiceClient(conn),
	}, nil
}

// Close closes the client connection
func (c *KVClient) Close() error {
	return c.conn.Close()
}

// Get retrieves a value with retry logic
func (c *KVClient) Get(key string) error {
	retryConfig := resilience.DefaultRetryConfig()

	return resilience.RetryWithBackoff(context.Background(), retryConfig, func() error {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		resp, err := c.client.Get(ctx, &kvpb.GetRequest{Key: key})
		if err != nil {
			return handleRetryableError(err)
		}

		if resp.Found {
			fmt.Printf("Key: %s\nValue: %s\n", key, string(resp.Value))
		} else {
			fmt.Printf("Key not found: %s\n", key)
		}
		return nil
	})
}

// Put stores a value with retry logic and idempotency
func (c *KVClient) Put(key string, value []byte) error {
	retryConfig := resilience.DefaultRetryConfig()

	// Generate unique request ID for idempotency
	requestID := generateRequestID()

	return resilience.RetryWithBackoff(context.Background(), retryConfig, func() error {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		resp, err := c.client.Put(ctx, &kvpb.PutRequest{
			Key:       key,
			Value:     value,
			RequestId: requestID,
		})
		if err != nil {
			return handleRetryableError(err)
		}

		if resp.Ok {
			fmt.Printf("Successfully put key: %s\n", key)
			fmt.Printf("Leader: %s\n", resp.Leader)
		} else {
			return fmt.Errorf("put operation failed")
		}
		return nil
	})
}

// Watch subscribes to changes for a key prefix
func (c *KVClient) Watch(prefix string) error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	stream, err := c.client.Watch(ctx, &kvpb.WatchRequest{KeyPrefix: prefix})
	if err != nil {
		return fmt.Errorf("failed to start watch: %w", err)
	}

	fmt.Printf("Watching for changes to keys with prefix: %s\n", prefix)
	fmt.Println("Press Ctrl+C to stop watching...")

	for {
		event, err := stream.Recv()
		if err != nil {
			return fmt.Errorf("watch stream error: %w", err)
		}

		fmt.Printf("Event: key=%s, type=%s, timestamp=%d\n",
			event.Key, event.EventType.String(), event.Timestamp)
	}
}

// handleRetryableError determines if an error should be retried
func handleRetryableError(err error) error {
	st, ok := status.FromError(err)
	if !ok {
		// Non-gRPC error, might be network related, retry
		return err
	}

	switch st.Code() {
	case codes.Unavailable, codes.DeadlineExceeded, codes.ResourceExhausted:
		// These are retryable errors
		return err
	case codes.FailedPrecondition:
		// Not leader - retry might succeed on a different node
		return err
	default:
		// Non-retryable error - wrap as permanent
		return &resilience.PermanentError{Err: err}
	}
}

// generateRequestID creates a unique request ID
func generateRequestID() string {
	return fmt.Sprintf("client-%d-%d", os.Getpid(), time.Now().UnixNano())
}

// PermanentError wraps an error to indicate it should not be retried
type permanentError struct {
	err error
}

func (e *permanentError) Error() string {
	return e.err.Error()
}

func (e *permanentError) Unwrap() error {
	return e.err
}

// PermanentError creates a non-retryable error
func PermanentError(err error) error {
	return &permanentError{err: err}
}
