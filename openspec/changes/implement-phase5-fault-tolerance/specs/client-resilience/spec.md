## ADDED Requirements

### Requirement: Exponential Backoff Retry
The client SDK SHALL implement automatic retry with exponential backoff and jitter for transient failures.

#### Scenario: Retry on Failure
- **GIVEN** a gRPC request fails with a retryable error (e.g., NOT_LEADER, UNAVAILABLE)
- **WHEN** the client SDK receives the error
- **THEN** it retries with exponential backoff (1s, 2s, 4s, max 30s) plus jitter

#### Scenario: Max Retry Limit
- **GIVEN** a request continues to fail
- **WHEN** 5 retry attempts are exhausted
- **THEN** the error is returned to the caller

#### Scenario: Non-Retryable Errors
- **GIVEN** a request fails with a non-retryable error (e.g., INVALID_ARGUMENT)
- **WHEN** the error is received
- **THEN** no retry is attempted and error is returned immediately

### Requirement: Circuit Breaker Pattern
The client SDK SHALL implement a circuit breaker to prevent cascading failures during outages.

#### Scenario: Circuit Opens on Failures
- **GIVEN** 5 out of 10 consecutive requests fail
- **WHEN** the failure threshold (50%) is reached
- **THEN** the circuit breaker opens and subsequent requests fail fast

#### Scenario: Half-Open State
- **GIVEN** the circuit breaker has been open for 30 seconds
- **WHEN** the timeout expires
- **THEN** the circuit enters half-open state and allows a probe request

#### Scenario: Circuit Closes on Success
- **GIVEN** the circuit is half-open
- **WHEN** a probe request succeeds
- **THEN** the circuit closes and normal operation resumes

#### Scenario: Circuit Opens on Probe Failure
- **GIVEN** the circuit is half-open
- **WHEN** a probe request fails
- **THEN** the circuit reopens for another 30 seconds

### Requirement: Leader Discovery
The client SDK SHALL automatically discover and route to the current leader.

#### Scenario: Leader Hint Handling
- **GIVEN** a follower returns a NOT_LEADER error with leader hint
- **WHEN** the client SDK receives the error
- **THEN** it updates its leader cache and retries on the new leader

#### Scenario: Leader Cache Refresh
- **GIVEN** the cached leader is unreachable
- **WHEN** a request to that leader fails
- **THEN** the client queries other nodes to discover the new leader

### Requirement: Client Metrics
The client SDK SHALL expose metrics for retry count, circuit breaker state, and request latency.

#### Scenario: Retry Metrics
- **GIVEN** retries are occurring
- **WHEN** metrics are scraped or queried
- **THEN** the client exposes `client_retries_total` counter with attempt labels

#### Scenario: Circuit State Metrics
- **GIVEN** the circuit breaker changes state
- **WHEN** metrics are queried
- **THEN** the client exposes `client_circuit_state` gauge (0=closed, 1=open, 2=half-open)
