## ADDED Requirements

### Requirement: Raft Consensus Integration

The system SHALL implement distributed consensus using the HashiCorp Raft library to provide strong consistency and leader-based replication for the Key-Value Store.

#### Scenario: Raft node initialization
- **WHEN** a server node starts with Raft configuration (node ID, bind address, peer list)
- **THEN** it SHALL initialize a Raft instance with BoltDB-backed log storage
- **AND** it SHALL either bootstrap a new cluster (if first node) or join existing cluster
- **AND** it SHALL create data directory for logs and snapshots if not exists

#### Scenario: Leader election
- **WHEN** a cluster with 3+ nodes is formed
- **THEN** the nodes SHALL elect a single leader through Raft consensus
- **AND** only the leader SHALL accept write operations
- **AND** followers SHALL forward write requests or return leader information to clients

#### Scenario: Log replication
- **WHEN** a Put operation is submitted to the leader
- **THEN** the leader SHALL append the operation to its Raft log
- **AND** the leader SHALL replicate the log entry to a majority of followers (quorum)
- **AND** upon successful replication, the operation SHALL be applied to the state machine
- **AND** the leader SHALL respond success to the client

#### Scenario: State machine application
- **WHEN** a log entry is committed by Raft consensus
- **THEN** the FSM (Finite State Machine) SHALL apply the operation to its in-memory KV store
- **AND** the FSM SHALL maintain thread-safe access with proper locking
- **AND** the applied index SHALL be tracked for recovery purposes

### Requirement: KVService RPC Implementation

The system SHALL provide complete implementations for all KVService RPC methods (Put, Get, Watch) with proper integration to the Raft-backed storage layer.

#### Scenario: Put operation with Raft replication
- **WHEN** a client sends a PutRequest to any node
- **AND** the request includes a valid key, value, and request_id
- **THEN** if the node is leader, it SHALL replicate the write via Raft
- **AND** if the node is not leader, it SHALL return the leader address or forward the request
- **AND** upon successful replication, it SHALL return PutResponse with ok=true

#### Scenario: Get operation from local state
- **WHEN** a client sends a GetRequest to any node
- **THEN** the node SHALL read from its local FSM state (no Raft consensus needed)
- **AND** it SHALL return GetResponse with value and found flag
- **AND** the operation SHALL work on both leaders and followers

#### Scenario: Watch operation streaming
- **WHEN** a client sends a WatchRequest with a key prefix to the leader
- **THEN** the server SHALL establish a streaming gRPC connection
- **AND** it SHALL send WatchEvent messages for any Put operations matching the prefix
- **AND** events SHALL include key, value, and timestamp

#### Scenario: Write request on follower
- **WHEN** a client sends a PutRequest to a follower node
- **THEN** the follower SHALL either:
  - Return an error with leader information (client must retry on leader), OR
  - Proxy the request to the leader internally
- **AND** the client SHALL be able to complete the operation successfully

### Requirement: Storage Layer Architecture

The system SHALL provide a storage abstraction layer that integrates Raft consensus with an in-memory state machine and persistent log storage.

#### Scenario: In-memory state machine
- **WHEN** examining the storage layer
- **THEN** it SHALL maintain KV data in memory using a thread-safe map
- **AND** it SHALL support fast reads (Get operations) without disk access
- **AND** it SHALL apply committed Raft log entries to update the state

#### Scenario: Persistent Raft log
- **WHEN** the Raft instance replicates operations
- **THEN** log entries SHALL be persisted to BoltDB for durability
- **AND** the system SHALL recover state from logs on restart
- **AND** log compaction SHALL be supported via snapshots

#### Scenario: Snapshotting for recovery
- **WHEN** the Raft log grows beyond configured threshold (10000 entries or 5 minutes)
- **THEN** the system SHALL create a snapshot of the current FSM state
- **AND** the snapshot SHALL be persisted to disk
- **AND** new nodes joining the cluster SHALL receive the latest snapshot for fast bootstrap

#### Scenario: Data recovery on startup
- **WHEN** a node restarts after crash
- **THEN** it SHALL restore FSM state from latest snapshot if available
- **AND** it SHALL replay any Raft log entries after the snapshot index
- **AND** it SHALL resume normal operation once caught up

### Requirement: Cluster Membership

The system SHALL support multi-node clusters with static membership configuration (fixed set of nodes for Phase 4).

#### Scenario: Single-node mode (development)
- **WHEN** a server starts with no peers configured
- **THEN** it SHALL operate as a single-node cluster
- **AND** it SHALL accept reads and writes normally
- **AND** it SHALL be suitable for development and testing

#### Scenario: Multi-node cluster formation
- **WHEN** 3 nodes start with each other in their peer lists
- **THEN** they SHALL discover each other via Raft protocol
- **AND** they SHALL elect a leader once quorum is available (2 of 3 nodes)
- **AND** the cluster SHALL be operational for read and write operations

#### Scenario: Node identification
- **WHEN** configuring a cluster
- **THEN** each node SHALL have a unique node ID
- **AND** each node SHALL have a Raft bind address for internal consensus traffic
- **AND** each node SHALL have a gRPC address for client traffic
- **AND** node IDs SHALL be stable across restarts
