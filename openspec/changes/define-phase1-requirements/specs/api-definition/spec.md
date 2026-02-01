## ADDED Requirements

### Requirement: gRPC API Definition
The system SHALL expose a gRPC service `KVService` with Protocol Buffers contracts supporting unary and streaming RPC types.

#### Scenario: Service definition
- **WHEN** defining the API contract
- **THEN** a `KVService` MUST be defined with the following RPC methods:
  - `Put` - Unary RPC for writing key-value pairs
  - `Get` - Unary RPC for reading values by key
  - `Watch` - Server streaming RPC for subscribing to key changes

### Requirement: Put Operation
The system SHALL provide a `Put` RPC method for writing key-value pairs with idempotency support.

#### Scenario: Put request structure
- **WHEN** a client sends a Put request
- **THEN** the request MUST include:
  - `key` (string) - The key to store
  - `value` (bytes) - The value to store
  - `request_id` (string, optional) - Client-generated ID for idempotency

#### Scenario: Put response structure
- **WHEN** a Put operation completes
- **THEN** the response MUST include:
  - `ok` (bool) - Indicates success/failure
  - `leader` (string, optional) - Node ID that handled the write

### Requirement: Get Operation
The system SHALL provide a `Get` RPC method for retrieving values by key.

#### Scenario: Get request structure
- **WHEN** a client sends a Get request
- **THEN** the request MUST include:
  - `key` (string) - The key to retrieve

#### Scenario: Get response structure
- **WHEN** a Get operation completes
- **THEN** the response MUST include:
  - `value` (bytes) - The retrieved value (empty if not found)
  - `found` (bool) - Indicates whether the key exists

### Requirement: Watch Operation
The system SHALL provide a `Watch` RPC method using server streaming for real-time key change notifications.

#### Scenario: Watch request structure
- **WHEN** a client subscribes to changes
- **THEN** the request MUST include:
  - `key_prefix` (string) - Prefix pattern to watch (empty = all keys)

#### Scenario: Watch event structure
- **WHEN** a watched key changes
- **THEN** the server MUST stream `WatchEvent` messages containing:
  - `key` (string) - The key that changed
  - `value` (bytes) - The new value
  - `timestamp` (int64) - Unix timestamp of the change
  - `event_type` (enum) - Type of change (PUT, DELETE)

### Requirement: Protocol Buffers Conventions
The system SHALL follow proto3 syntax with consistent naming conventions.

#### Scenario: Proto file structure
- **WHEN** defining the `.proto` file
- **THEN** the file MUST use proto3 syntax
- **AND** the package MUST be named `kv` or `kv.v1` for versioning
- **AND** message names MUST use PascalCase (e.g., `PutRequest`, `GetResponse`)
- **AND** field names MUST use snake_case (e.g., `key_prefix`, `request_id`)

#### Scenario: RPC type selection
- **WHEN** designing API operations
- **THEN** unary RPCs MUST be used for simple request-response operations (Put, Get)
- **AND** server streaming RPCs MUST be used for subscription/watch patterns
