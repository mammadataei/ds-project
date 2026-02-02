## ADDED Requirements

### Requirement: Local Storage with BoltDB
The system SHALL use BoltDB (or similar embedded KV store) for local data persistence on each node.

#### Scenario: Storage engine selection
- **WHEN** implementing the storage layer
- **THEN** BoltDB (`go.etcd.io/bbolt`) SHOULD be used as the default storage engine
- **AND** the storage engine MUST support ACID transactions
- **AND** the storage engine MUST be embeddable (no separate process)

#### Scenario: Storage interface abstraction
- **WHEN** designing the storage layer
- **THEN** a `Storage` interface MUST be defined
- **AND** the interface MUST abstract Put, Get, Delete operations
- **AND** the interface MUST allow for future storage engine swaps

### Requirement: Raft Log Persistence
The system SHALL persist Raft logs to disk for durability and crash recovery.

#### Scenario: Log storage location
- **WHEN** configuring the node
- **THEN** Raft logs MUST be stored in a dedicated directory
- **AND** the directory SHOULD be on a PersistentVolume in Kubernetes
- **AND** log files MUST survive pod restarts

#### Scenario: Fsync durability
- **WHEN** appending to the Raft log
- **THEN** the system MUST fsync to disk before acknowledging
- **AND** the fsync MUST ensure durability even on power failure
- **AND** batching MAY be used to improve performance (with bounded delay)

### Requirement: Snapshotting for Fast Bootstrap
The system SHALL implement snapshotting to enable fast recovery and bootstrap of new or restarted nodes.

#### Scenario: Snapshot creation
- **WHEN** the Raft log reaches a configured size or age threshold
- **THEN** a snapshot of the current state MUST be created
- **AND** the snapshot MUST include all committed state machine data
- **AND** the snapshot MUST be written to disk atomically

#### Scenario: Snapshot thresholds
- **WHEN** configuring snapshotting
- **THEN** snapshots SHOULD be created every 10,000 log entries OR every 5 minutes
- **AND** the threshold MUST be configurable at startup
- **AND** both thresholds SHOULD trigger snapshot creation

#### Scenario: Snapshot-based recovery
- **WHEN** a new node joins or a node restarts
- **THEN** it MUST first load the latest snapshot if available
- **AND** it MUST replay only log entries after the snapshot
- **AND** recovery time SHOULD be < 30 seconds (RTO requirement)

### Requirement: Log Compaction and Retention
The system SHALL implement log compaction to manage disk usage by removing log entries that are already snapshotted.

#### Scenario: Log truncation
- **WHEN** a snapshot is successfully created
- **THEN** log entries before the snapshot index MAY be truncated
- **AND** disk space used by truncated logs MUST be reclaimed
- **AND** the last log index MUST be tracked for each snapshot

#### Scenario: Retention policy
- **WHEN** configuring log retention
- **THEN** the system SHOULD retain at least 2 snapshots
- **AND** older snapshots MAY be removed automatically
- **AND** log retention MUST be configurable (time or size based)

### Requirement: PersistentVolume Configuration
The system SHALL define Kubernetes PersistentVolume requirements for Raft logs and snapshots.

#### Scenario: Storage class requirements
- **WHEN** defining PVC templates
- **THEN** a StorageClass MUST be specified (or use default)
- **AND** the StorageClass MUST support ReadWriteOnce (RWO) access mode
- **AND** storage provisioner MUST provide durable storage (e.g., SSD recommended)

#### Scenario: Volume size requirements
- **WHEN** requesting storage
- **THEN** each node MUST request minimum 10GB storage
- **AND** storage MUST accommodate Raft logs, snapshots, and state data
- **AND** storage requests SHOULD account for log retention and growth

#### Scenario: VolumeClaimTemplate in StatefulSet
- **WHEN** defining the StatefulSet
- **THEN** a volumeClaimTemplate MUST be specified
- **AND** the template MUST define storage class and size
- **AND** Kubernetes MUST create and bind a PVC for each pod

### Requirement: Data Durability Guarantees
The system SHALL provide durability guarantees ensuring committed writes survive node failures.

#### Scenario: Write durability
- **WHEN** a write is acknowledged to the client
- **THEN** it MUST be persisted to the Raft log on the leader
- **AND** it MUST be replicated to at least 1 follower (quorum)
- **AND** it MUST survive failure of any single node

#### Scenario: Crash recovery
- **WHEN** a node crashes and restarts
- **THEN** it MUST recover its state from disk
- **AND** committed writes MUST NOT be lost (RPO = 0)
- **AND** uncommitted in-flight writes MAY be lost (acceptable)

### Requirement: Storage Directory Structure
The system SHALL define a clear directory structure for organizing Raft logs, snapshots, and state data.

#### Scenario: Directory layout
- **WHEN** initializing the node
- **THEN** the following directory structure MUST be created:
  - `/data/raft/` - Raft log files
  - `/data/snapshots/` - Snapshot files
  - `/data/state/` - BoltDB state database
- **AND** the base data directory MUST be configurable

#### Scenario: File naming conventions
- **WHEN** creating files
- **THEN** Raft log files MUST include the node ID in filename
- **AND** snapshot files MUST include the term and index (e.g., `snapshot-{term}-{index}.bin`)
- **AND** temporary files MUST use `.tmp` suffix during creation
