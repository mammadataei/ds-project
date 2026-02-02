## ADDED Requirements

### Requirement: gRPC Health Checking Protocol

The system SHALL implement the standard gRPC Health Checking Protocol to enable Kubernetes and other orchestrators to monitor service health.

#### Scenario: Health service registration
- **WHEN** the gRPC server starts
- **THEN** it SHALL register the `grpc.health.v1.Health` service
- **AND** it SHALL implement the `Check` and `Watch` methods as defined in the protocol

#### Scenario: Health status check
- **WHEN** a client calls the `Check` method
- **THEN** it SHALL return the current health status as one of:
  - UNKNOWN: Health status is unknown
  - SERVING: Service is healthy and ready to handle requests
  - NOT_SERVING: Service is running but not ready (e.g., joining cluster)
  - SERVICE_UNKNOWN: Service name is not recognized

#### Scenario: Service-specific health checks
- **WHEN** calling `Check` with a specific service name (e.g., "kv.KVService")
- **THEN** it SHALL return health status for that specific service
- **AND** when called with empty service name, it SHALL return overall server health

#### Scenario: Health status transitions
- **WHEN** the server starts and joins Raft cluster
- **THEN** health status SHALL transition from NOT_SERVING to SERVING
- **AND** if the node loses Raft leadership or connectivity
- **THEN** status MAY transition back to NOT_SERVING

### Requirement: Kubernetes Liveness Probe

The system SHALL support Kubernetes liveness probes to detect when the application is running but stuck or deadlocked.

#### Scenario: Liveness probe endpoint
- **WHEN** Kubernetes calls the liveness probe
- **THEN** the server SHALL respond with SERVING if the process is running
- **AND** it SHALL return quickly (< 1 second response time)
- **AND** the probe SHALL be implemented via HTTP or gRPC health check

#### Scenario: Liveness failure handling
- **WHEN** the liveness probe fails (returns NOT_SERVING or times out)
- **THEN** Kubernetes SHALL restart the container
- **AND** the liveness probe SHOULD be conservative (only fail on critical issues)

#### Scenario: Liveness configuration
- **WHEN** deploying to Kubernetes
- **THEN** the liveness probe SHALL be configured with:
  - Initial delay: 10 seconds (wait for startup)
  - Period: 10 seconds (check interval)
  - Timeout: 5 seconds
  - Failure threshold: 3 consecutive failures

### Requirement: Kubernetes Readiness Probe

The system SHALL support Kubernetes readiness probes to determine when the pod is ready to receive traffic.

#### Scenario: Readiness probe endpoint
- **WHEN** Kubernetes calls the readiness probe
- **THEN** it SHALL return SERVING only when:
  - The node has successfully joined the Raft cluster, OR
  - The node is operating in single-node mode and is ready
- **AND** it SHALL return NOT_SERVING during startup or cluster joining

#### Scenario: Readiness during leader election
- **WHEN** a node starts up and joins a cluster
- **THEN** readiness SHALL be NOT_SERVING until the node has caught up with the cluster
- **AND** once caught up, it SHALL transition to SERVING
- **AND** followers SHALL be considered ready (can serve read requests)

#### Scenario: Readiness configuration
- **WHEN** deploying to Kubernetes
- **THEN** the readiness probe SHALL be configured with:
  - Initial delay: 5 seconds
  - Period: 5 seconds
  - Timeout: 3 seconds
  - Failure threshold: 3 consecutive failures
  - Success threshold: 1 successful check to become ready

#### Scenario: Traffic routing based on readiness
- **WHEN** a pod's readiness probe fails
- **THEN** Kubernetes SHALL remove the pod from service endpoints
- **AND** new requests SHALL not be routed to that pod
- **AND** existing connections MAY continue (graceful handling)

### Requirement: Graceful Shutdown

The system SHALL implement graceful shutdown to allow in-flight requests to complete before terminating.

#### Scenario: Signal handling
- **WHEN** the server receives SIGINT or SIGTERM
- **THEN** it SHALL initiate graceful shutdown sequence
- **AND** it SHALL stop accepting new connections
- **AND** it SHALL wait for in-flight requests to complete

#### Scenario: Request draining
- **WHEN** graceful shutdown begins
- **THEN** the server SHALL:
  1. Mark health status as NOT_SERVING (trigger Kubernetes to stop traffic)
  2. Stop the gRPC server (no new requests accepted)
  3. Wait up to 30 seconds for active requests to complete
  4. Shutdown the Raft instance
  5. Close persistent storage (BoltDB)
  6. Exit cleanly

#### Scenario: Drain timeout
- **WHEN** the drain timeout (30 seconds) is reached
- **AND** some requests are still in-flight
- **THEN** the server SHALL log a warning about forced shutdown
- **AND** it SHALL force-close remaining connections
- **AND** it SHALL exit to prevent indefinite hanging

#### Scenario: Raft shutdown
- **WHEN** shutting down the Raft instance
- **THEN** it SHALL step down as leader if currently leader
- **AND** it SHALL stop processing new log entries
- **AND** it SHALL flush any pending writes to storage
- **AND** it SHALL close the BoltDB connection cleanly
