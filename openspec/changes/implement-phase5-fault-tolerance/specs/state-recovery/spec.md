## ADDED Requirements

### Requirement: Automatic Snapshotting
The system SHALL automatically create Raft snapshots based on log entry count threshold (10,000 entries) or time interval (5 minutes).

#### Scenario: Log Size Trigger
- **GIVEN** the Raft log has accumulated 10,000 entries since last snapshot
- **WHEN** the threshold is reached
- **THEN** a new snapshot is created asynchronously

#### Scenario: Time-Based Trigger
- **GIVEN** 5 minutes have elapsed since the last snapshot
- **WHEN** the time interval expires
- **THEN** a new snapshot is created even if log entry threshold not met

#### Scenario: Non-Blocking Snapshot Creation
- **GIVEN** writes are being processed during snapshot creation
- **WHEN** the snapshot process runs
- **THEN** ongoing writes are not blocked (snapshot captures point-in-time state)

### Requirement: Snapshot Storage
The system SHALL store snapshots atomically with CRC32 checksum validation.

#### Scenario: Atomic Write
- **GIVEN** a snapshot needs to be saved
- **WHEN** writing to disk
- **THEN** the snapshot is written to a temporary file and renamed atomically

#### Scenario: Checksum Validation
- **GIVEN** a snapshot file on disk
- **WHEN** loading the snapshot
- **THEN** CRC32 checksum is validated to detect corruption

### Requirement: State Recovery
The system SHALL support fast state recovery for crashed or new followers using snapshots and log replay.

#### Scenario: New Follower Bootstrap
- **GIVEN** a new node joins the cluster
- **WHEN** it needs to catch up to current state
- **THEN** it receives the latest snapshot first, then replays remaining log entries

#### Scenario: Crash Recovery
- **GIVEN** a follower crashed and lost in-memory state
- **WHEN** it restarts with persisted snapshot and log
- **THEN** it restores from snapshot and replays any committed log entries

#### Scenario: Log Compaction
- **GIVEN** a snapshot has been successfully created and persisted
- **WHEN** the Raft log is compacted
- **THEN** log entries included in the snapshot are safely removed

## MODIFIED Requirements

### Requirement: Storage Persistence
The storage layer SHALL persist both Raft log entries and periodic snapshots for crash recovery.

#### Scenario: Snapshot Persistence
- **GIVEN** the storage layer creates a snapshot
- **WHEN** persisting to disk
- **THEN** it uses the configured snapshot directory (`/data/snapshots/`)

#### Scenario: Recovery on Restart
- **GIVEN** a node restarts after crash
- **WHEN** the storage layer initializes
- **THEN** it loads the latest snapshot and replays any new log entries
