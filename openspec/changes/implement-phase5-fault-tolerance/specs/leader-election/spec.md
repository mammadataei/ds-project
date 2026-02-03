## ADDED Requirements

### Requirement: Leader Election
The system SHALL automatically elect a leader using Raft's built-in election mechanism when the current leader fails or becomes unreachable.

#### Scenario: Initial Leader Election
- **GIVEN** a 3-node cluster is bootstrapped
- **WHEN** nodes start without a leader
- **THEN** one node is elected as leader within 5-10 seconds

#### Scenario: Leader Failure Detection
- **GIVEN** an operational 3-node cluster with a leader
- **WHEN** the leader node crashes or becomes unreachable
- **THEN** remaining nodes detect failure within 1-2 heartbeat intervals (default: 1s)

#### Scenario: Fast Failover
- **GIVEN** a leader has failed
- **WHEN** remaining nodes trigger new election
- **THEN** a new leader is elected within 10-20 seconds (RTO < 30s target)

### Requirement: Leader Routing
The system SHALL reject write operations on follower nodes and redirect clients to the current leader.

#### Scenario: Follower Write Rejection
- **GIVEN** a follower node receives a Put request
- **WHEN** the request is processed
- **THEN** the follower returns an error with the leader's address

#### Scenario: Leader Information in Response
- **GIVEN** any node (leader or follower) handles a request
- **WHEN** it responds to the client
- **THEN** the response includes the current leader's ID and address

### Requirement: Leader Tracking
The system SHALL track and expose the current leader identity through health checks and metrics.

#### Scenario: Health Check Reports Leader
- **GIVEN** a health check endpoint is queried
- **WHEN** the node is a follower
- **THEN** the health check indicates follower status and leader ID

#### Scenario: Leader Metrics
- **GIVEN** Prometheus metrics are scraped
- **WHEN** the node is leader
- **THEN** the `raft_leader` metric is set to 1, with term and commit index labels

## MODIFIED Requirements

### Requirement: Service Request Handling
The KV service SHALL only accept write operations when the node is the Raft leader.

#### Scenario: Leader Write Acceptance
- **GIVEN** the node is the Raft leader
- **WHEN** a Put request is received
- **THEN** the request is processed and committed through Raft

#### Scenario: Follower Write Rejection
- **GIVEN** the node is a Raft follower
- **WHEN** a Put request is received
- **THEN** the request is rejected with `NOT_LEADER` error code and leader hint
