package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/ds-project/internal/health"
	"github.com/ds-project/internal/kv"
	"github.com/ds-project/internal/storage"
	kvpb "github.com/ds-project/pkg/api"
	"google.golang.org/grpc"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"
)

// Config holds all server configuration
type Config struct {
	NodeID    string
	RaftAddr  string
	GRPCAddr  string
	DataDir   string
	PeersStr  string
	Peers     []string
	Bootstrap bool
}

func main() {
	config := parseConfig()

	log.Printf("Starting KV Store Server")
	log.Printf("Node ID: %s", config.NodeID)
	log.Printf("Raft Address: %s", config.RaftAddr)
	log.Printf("GRPC Address: %s", config.GRPCAddr)
	log.Printf("Data Directory: %s", config.DataDir)
	log.Printf("Peers: %v", config.Peers)
	log.Printf("Bootstrap: %v", config.Bootstrap)

	// Create data directory
	if err := os.MkdirAll(config.DataDir, 0755); err != nil {
		log.Fatalf("Failed to create data directory: %v", err)
	}

	// Initialize Raft storage
	raftConfig := storage.RaftConfig{
		NodeID:            config.NodeID,
		RaftBindAddr:      config.RaftAddr,
		GRPCAddr:          config.GRPCAddr,
		DataDir:           config.DataDir,
		Peers:             config.Peers,
		Bootstrap:         config.Bootstrap,
		SnapshotInterval:  5 * time.Minute,
		SnapshotThreshold: 10000,
	}

	log.Printf("Initializing Raft storage...")
	raftStore, err := storage.NewRaftStore(raftConfig)
	if err != nil {
		log.Fatalf("Failed to initialize Raft storage: %v", err)
	}
	log.Printf("Raft storage initialized successfully")

	// Create gRPC listener
	lis, err := net.Listen("tcp", config.GRPCAddr)
	if err != nil {
		log.Fatalf("Failed to listen on %s: %v", config.GRPCAddr, err)
	}

	// Create gRPC server
	grpcServer := grpc.NewServer(
		grpc.UnaryInterceptor(unaryInterceptor),
		grpc.StreamInterceptor(streamInterceptor),
	)

	// Create and register KV service
	kvService := kv.NewService(raftStore, config.NodeID)
	kvpb.RegisterKVServiceServer(grpcServer, kvService)

	// Create and register health service
	healthService := health.NewService()
	healthService.SetRaftStateGetter(raftStore)
	healthService.Register(grpcServer)

	// Register reflection for debugging
	reflection.Register(grpcServer)

	// Start gRPC server
	log.Printf("Starting gRPC server on %s", config.GRPCAddr)
	go func() {
		if err := grpcServer.Serve(lis); err != nil {
			log.Fatalf("Failed to serve gRPC: %v", err)
		}
	}()

	// Mark health service as serving
	healthService.SetServingStatus("", healthpb.HealthCheckResponse_SERVING)
	healthService.SetServingStatus("kv.v1.KVService", healthpb.HealthCheckResponse_SERVING)

	log.Printf("Server started successfully. Waiting for signals...")

	// Wait for shutdown signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutdown signal received, initiating graceful shutdown...")

	// Mark as not serving to stop new traffic
	healthService.SetServingStatus("", healthpb.HealthCheckResponse_NOT_SERVING)
	healthService.SetServingStatus("kv.v1.KVService", healthpb.HealthCheckResponse_NOT_SERVING)

	// Graceful shutdown with timeout
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	// Stop gRPC server (stops accepting new connections)
	log.Println("Stopping gRPC server...")
	grpcServer.GracefulStop()

	// Shutdown Raft
	log.Println("Shutting down Raft...")
	if err := raftStore.Shutdown(); err != nil {
		log.Printf("Error shutting down Raft: %v", err)
	}

	// Wait for shutdown context or timeout
	select {
	case <-shutdownCtx.Done():
		if shutdownCtx.Err() == context.DeadlineExceeded {
			log.Println("Shutdown timeout reached, forcing exit")
		}
	}

	log.Println("Server stopped gracefully")
}

func parseConfig() Config {
	var config Config

	// Command line flags
	flag.StringVar(&config.NodeID, "node-id", "", "Unique node ID (required)")
	flag.StringVar(&config.RaftAddr, "raft-addr", "", "Raft bind address (host:port)")
	flag.StringVar(&config.GRPCAddr, "grpc-addr", ":50051", "gRPC server address (host:port)")
	flag.StringVar(&config.DataDir, "data-dir", "./data", "Data directory for Raft logs")
	flag.StringVar(&config.PeersStr, "peers", "", "Comma-separated list of peer addresses")
	flag.BoolVar(&config.Bootstrap, "bootstrap", false, "Bootstrap a new cluster")
	flag.Parse()

	// Environment variable overrides
	if v := os.Getenv("NODE_ID"); v != "" {
		config.NodeID = v
	}
	if v := os.Getenv("RAFT_ADDR"); v != "" {
		config.RaftAddr = v
	}
	if v := os.Getenv("GRPC_ADDR"); v != "" {
		config.GRPCAddr = v
	}
	if v := os.Getenv("DATA_DIR"); v != "" {
		config.DataDir = v
	}
	if v := os.Getenv("PEERS"); v != "" {
		config.PeersStr = v
	}
	if v := os.Getenv("BOOTSTRAP"); v != "" {
		config.Bootstrap = v == "true" || v == "1"
	}

	// Validation and defaults
	if config.NodeID == "" {
		// Generate default node ID based on hostname
		hostname, _ := os.Hostname()
		if hostname == "" {
			hostname = "node"
		}
		config.NodeID = fmt.Sprintf("%s-%d", hostname, time.Now().Unix())
		log.Printf("No node ID provided, using generated ID: %s", config.NodeID)
	}

	if config.RaftAddr == "" {
		// Default Raft address based on gRPC address
		host, port, err := net.SplitHostPort(config.GRPCAddr)
		if err != nil {
			log.Fatalf("Invalid GRPC address: %v", err)
		}
		// Use same host, port + 1000 for Raft
		raftPort := fmt.Sprintf("%d", parsePort(port)+1000)
		if host == "" {
			host = "127.0.0.1"
		}
		config.RaftAddr = net.JoinHostPort(host, raftPort)
		log.Printf("No Raft address provided, using default: %s", config.RaftAddr)
	}

	// Parse peers string into slice
	if config.PeersStr != "" {
		config.Peers = strings.Split(config.PeersStr, ",")
		// Trim spaces
		for i, peer := range config.Peers {
			config.Peers[i] = strings.TrimSpace(peer)
		}
	}

	// Auto-bootstrap if no peers specified (single-node mode)
	if len(config.Peers) == 0 && !config.Bootstrap {
		config.Bootstrap = true
		log.Printf("No peers specified, auto-bootstrapping single-node cluster")
	}

	return config
}

func parsePort(portStr string) int {
	var port int
	fmt.Sscanf(portStr, "%d", &port)
	return port
}

func unaryInterceptor(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
	start := time.Now()
	resp, err := handler(ctx, req)
	log.Printf("Unary RPC: %s, Duration: %v, Error: %v", info.FullMethod, time.Since(start), err)
	return resp, err
}

func streamInterceptor(srv interface{}, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
	start := time.Now()
	err := handler(srv, ss)
	log.Printf("Stream RPC: %s, Duration: %v, Error: %v", info.FullMethod, time.Since(start), err)
	return err
}
