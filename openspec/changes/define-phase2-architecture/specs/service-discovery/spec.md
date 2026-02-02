## ADDED Requirements

### Requirement: Kubernetes Headless Service for Discovery
The system SHALL use Kubernetes Headless Services to provide DNS-based service discovery with stable pod identities.

#### Scenario: Headless service configuration
- **WHEN** deploying to Kubernetes
- **THEN** a Headless Service MUST be created (clusterIP: None)
- **AND** the service MUST provide DNS A records for each pod
- **AND** DNS names MUST follow the pattern `<pod-name>.<service-name>.<namespace>.svc.cluster.local`

#### Scenario: Pod DNS resolution
- **WHEN** resolving service endpoints
- **THEN** each pod MUST be individually addressable via DNS
- **AND** the DNS name for pod `kv-0` MUST resolve to `kv-0.kv-service.default.svc.cluster.local`
- **AND** client applications MUST be able to discover all pod IPs via DNS lookup

### Requirement: StatefulSet for Stable Identities
The system SHALL use Kubernetes StatefulSets to manage pod replicas with stable network identities and persistent storage.

#### Scenario: StatefulSet deployment
- **WHEN** deploying the service
- **THEN** a StatefulSet MUST be used (not Deployment)
- **AND** the StatefulSet MUST define 3 replicas
- **AND** pod names MUST be ordinal and stable (kv-0, kv-1, kv-2)

#### Scenario: Stable network identity
- **WHEN** a pod is rescheduled or restarted
- **THEN** the pod MUST retain its hostname and DNS identity
- **AND** the pod's DNS name MUST remain unchanged after restart
- **AND** other pods MUST reach the restarted pod at the same DNS name

#### Scenario: Persistent volume claims
- **WHEN** deploying via StatefulSet
- **THEN** each pod MUST have its own PersistentVolumeClaim
- **AND** storage MUST survive pod restarts
- **AND** PVC names MUST follow the pattern `<pvc-template-name>-<pod-name>`

### Requirement: gRPC Client-Side Load Balancing
The system SHALL implement gRPC client-side load balancing to distribute requests across replicas and handle failover.

#### Scenario: Client load balancer configuration
- **WHEN** configuring the gRPC client
- **THEN** the client MUST use a load balancing policy (round_robin or pick_first)
- **AND** the client MUST resolve service addresses via DNS
- **AND** the client MUST handle endpoint updates dynamically

#### Scenario: Write request routing
- **WHEN** a client sends a write request
- **THEN** the request MAY be routed to any node initially
- **AND** if the node is not the leader, it MUST return the leader's address
- **AND** the client SHOULD cache the leader address for subsequent writes

#### Scenario: Failover handling
- **WHEN** the current leader becomes unreachable
- **THEN** the client MUST detect the failure (via timeout or error)
- **AND** the client MUST retry the request to another endpoint
- **AND** the client MUST discover the new leader via retry or redirection

### Requirement: gRPC Health Checking Protocol
The system SHALL implement the gRPC Health Checking Protocol for Kubernetes liveness and readiness probes.

#### Scenario: Health service implementation
- **WHEN** implementing health checks
- **THEN** the gRPC Health Checking Protocol MUST be implemented
- **AND** the service MUST expose a Health service with Check and Watch methods
- **AND** the health status MUST reflect the node's operational state

#### Scenario: Readiness probe
- **WHEN** Kubernetes checks readiness
- **THEN** the node MUST report NOT_SERVING until fully initialized
- **AND** the node MUST report SERVING when ready to handle requests
- **AND** the node MUST report NOT_SERVING during shutdown

#### Scenario: Liveness probe
- **WHEN** Kubernetes checks liveness
- **THEN** the node MUST report SERVING if the process is running
- **AND** Kubernetes MUST restart the pod if liveness fails repeatedly

### Requirement: Service Registration and Deregistration
The system SHALL handle automatic service registration on startup and graceful deregistration on shutdown.

#### Scenario: Startup registration
- **WHEN** a node starts
- **THEN** it MUST join the Raft cluster
- **AND** it MUST register itself in the health check system
- **AND** it MUST be discoverable via Kubernetes DNS

#### Scenario: Graceful shutdown
- **WHEN** a node receives a shutdown signal
- **THEN** it MUST stop accepting new requests
- **THEN** it MUST complete in-flight requests (drain)
- **THEN** it MUST leave the Raft cluster gracefully
- **AND** it MUST mark itself as NOT_SERVING in health checks
