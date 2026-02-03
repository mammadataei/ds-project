## ADDED Requirements

### Requirement: Signal Handling
The server SHALL handle SIGTERM and SIGINT signals to initiate graceful shutdown.

#### Scenario: SIGTERM Reception
- **GIVEN** the server is running and receiving requests
- **WHEN** a SIGTERM signal is received (e.g., from Kubernetes)
- **THEN** the server begins graceful shutdown sequence

#### Scenario: SIGINT Handling
- **GIVEN** the server is running in a terminal
- **WHEN** Ctrl+C (SIGINT) is pressed
- **THEN** the server initiates graceful shutdown

### Requirement: Request Draining
The server SHALL stop accepting new requests and drain in-flight requests during shutdown.

#### Scenario: Stop Accepting New Requests
- **GIVEN** graceful shutdown is initiated
- **WHEN** the server receives new connection attempts
- **THEN** new connections are refused or closed immediately

#### Scenario: Drain In-Flight Requests
- **GIVEN** requests are being processed
- **WHEN** graceful shutdown begins
- **THEN** in-flight requests are allowed to complete (with 30s timeout)

#### Scenario: Drain Timeout
- **GIVEN** requests are taking longer than 30 seconds to complete
- **WHEN** the drain timeout expires
- **THEN** remaining requests are cancelled and connections closed

### Requirement: Raft Shutdown
The server SHALL gracefully shut down the Raft subsystem during server shutdown.

#### Scenario: Stop Raft Operations
- **GIVEN** Raft is processing log entries
- **WHEN** graceful shutdown begins
- **THEN** in-flight Raft operations complete, new operations are rejected

#### Scenario: Persist Raft State
- **GIVEN** graceful shutdown is in progress
- **WHEN** the Raft subsystem stops
- **THEN** all committed log entries are flushed to disk

#### Scenario: Leadership Transfer (Optional)
- **GIVEN** the node is the current leader
- **WHEN** graceful shutdown begins
- **THEN** leadership may be transferred to another healthy node (if supported)

### Requirement: gRPC Server Shutdown
The server SHALL gracefully shut down the gRPC server with proper connection management.

#### Scenario: Graceful gRPC Stop
- **GIVEN** the gRPC server is serving requests
- **WHEN** graceful shutdown is initiated
- **THEN** GracefulStop() is called with a timeout

#### Scenario: Force Stop on Timeout
- **GIVEN** GracefulStop() exceeds the timeout
- **WHEN** the shutdown deadline is reached
- **THEN** Stop() is called to force close remaining connections

### Requirement: Shutdown Metrics and Logging
The server SHALL log shutdown events and expose shutdown timing metrics.

#### Scenario: Shutdown Logging
- **GIVEN** graceful shutdown is initiated
- **WHEN** each shutdown phase completes
- **THEN** structured logs are emitted with phase name and duration

#### Scenario: Shutdown Duration Metric
- **GIVEN** shutdown completes
- **WHEN** metrics are scraped
- **THEN** the `server_shutdown_duration_seconds` histogram is updated

## MODIFIED Requirements

### Requirement: Health Check Shutdown State
The health check endpoint SHALL report shutting-down status during graceful shutdown.

#### Scenario: Not-Ready During Shutdown
- **GIVEN** graceful shutdown is in progress
- **WHEN** a readiness probe queries the health endpoint
- **THEN** the endpoint returns NOT_SERVING status

#### Scenario: Liveness During Shutdown
- **GIVEN** graceful shutdown is in progress but not yet force-stopping
- **WHEN** a liveness probe queries the health endpoint
- **THEN** the endpoint may still return SERVING until final phase
