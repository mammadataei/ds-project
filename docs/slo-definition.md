# Service Level Objectives (SLO) and Service Level Agreement (SLA)

## Overview

This document defines the performance expectations, availability targets, and error budgets for the distributed Key-Value Store service.

## Service Level Objectives (SLOs)

SLOs are internal targets that guide our engineering decisions and alert us when service health degrades.

### Latency SLOs

| Metric      | Target  | Measurement Window | Alert Threshold |
| ----------- | ------- | ------------------ | --------------- |
| p50 Latency | < 10ms  | 1 hour             | > 15ms          |
| p95 Latency | < 50ms  | 1 hour             | > 75ms          |
| p99 Latency | < 100ms | 1 hour             | > 150ms         |

**Measurement Criteria:**

- Applies to unary Get and Put RPCs only
- Measured from client request to complete response
- Excludes Watch streaming RPCs (inherently longer-lived)
- Measured under normal operating conditions (steady-state load)

### Availability SLO

| Metric       | Target  | Measurement Window | Error Budget       |
| ------------ | ------- | ------------------ | ------------------ |
| Availability | > 99.9% | 30 days            | 43.2 minutes/month |

**Calculation:**

```
Availability = (Total Time - Downtime) / Total Time × 100%
```

**Downtime Definition:**

- Period when > 50% of Get/Put requests fail or timeout
- Period when quorum cannot be established (writes unavailable)

**Exclusions:**

- Planned maintenance windows (with 24-hour advance notice)
- Force majeure events (network partitions beyond our control)
- Client-side issues (misconfigured clients, rate limiting exceeded)

### Throughput SLOs

| Metric           | Minimum Target | Ideal Target  |
| ---------------- | -------------- | ------------- |
| Write Throughput | 1000 ops/sec   | 5000 ops/sec  |
| Read Throughput  | 5000 ops/sec   | 20000 ops/sec |

**Conditions:**

- Write throughput measured at leader node
- Read throughput measured across all follower nodes (stale reads allowed)
- Value size: 1KB average
- Concurrent clients: 100+

## Error Budget Policy

### Budget Calculation

With a 99.9% availability target over 30 days:

- Total minutes in 30 days: 43,200
- Allowed downtime (0.1%): 43.2 minutes

### Budget Usage Triggers

| Budget Consumed | Action                                               |
| --------------- | ---------------------------------------------------- |
| 25% (10.8 min)  | Page on-call engineer, investigate root cause        |
| 50% (21.6 min)  | Halt non-critical deployments, focus on stability    |
| 75% (32.4 min)  | All feature work stops, emergency fixes only         |
| 100% (43.2 min) | Mandatory post-mortem, architectural review required |

### Budget Recovery

Error budget resets monthly. Unused budget does not roll over.

## Recovery Objectives

### Recovery Point Objective (RPO): 0

**Definition:** No committed writes are lost during failures.

**Implementation:**

- All writes are replicated to majority (quorum) before acknowledgment
- Raft log ensures ordered, persistent replication
- Synchronous disk writes on commit

### Recovery Time Objective (RTO): < 30 seconds

**Definition:** Service must recover and resume operations within 30 seconds of a failure.

**Breakdown:**

- Leader failure detection: 5-10 seconds (heartbeat timeout)
- New leader election: 10-15 seconds (Raft election timeout)
- Client redirection: < 5 seconds (service discovery update)
- **Total**: < 30 seconds

## Failure Scenarios and SLO Impact

### Single Node Failure (Tolerated)

| SLO          | Impact       | Expected Behavior                   |
| ------------ | ------------ | ----------------------------------- |
| Availability | No impact    | 2-node quorum maintained            |
| Latency      | +10-20ms     | Slight increase due to re-routing   |
| RPO          | No data loss | Committed writes already replicated |
| RTO          | N/A          | No service interruption             |

### Two Node Failure (Not Tolerated)

| SLO          | Impact        | Expected Behavior                      |
| ------------ | ------------- | -------------------------------------- |
| Availability | Degraded      | Writes unavailable (no quorum)         |
| Latency      | N/A           | Writes fail fast with error            |
| RPO          | No data loss  | Reads still served from remaining node |
| RTO          | Target: < 30s | Manual intervention or auto-recovery   |

### Network Partition

| Partition Type    | Impact                                                               |
| ----------------- | -------------------------------------------------------------------- |
| Leader isolated   | New leader elected in < 30s, partitioned node catches up on recovery |
| Follower isolated | Leader continues, isolated follower rejoins with log sync            |
| Client isolated   | Client retries with exponential backoff                              |

## Alerting Thresholds

### Critical Alerts (Page Immediately)

- Availability drops below 99.9% over 5-minute window
- p95 latency exceeds 100ms for > 2 minutes
- Error rate exceeds 1% for > 1 minute
- Quorum lost (unable to elect leader)

### Warning Alerts (Ticket/Notify)

- p99 latency exceeds 150ms
- Single node down for > 5 minutes
- Error budget consumption > 25% in current window

### Informational Alerts

- Node joined/left cluster
- Leader re-election occurred
- Watch connection count exceeds threshold

## Monitoring and Measurement

### Metrics to Track

1. **Request Metrics**
   - Request count by RPC method (Put, Get, Watch)
   - Request latency histograms (p50, p95, p99)
   - Error rate by error type

2. **Consensus Metrics**
   - Leader election events
   - Log replication lag per node
   - Commit index progression

3. **Resource Metrics**
   - CPU utilization per node
   - Memory usage
   - Disk I/O latency
   - Network throughput

### Dashboards

- Real-time SLO compliance dashboard
- Error budget burn rate visualization
- Node health and consensus status
- Client request patterns and latency distributions

## Review and Revision

**Review Cadence:**

- Monthly: Error budget review
- Quarterly: SLO achievement assessment
- Annually: Full SLO/SLA review and adjustment

**Revision Criteria:**

- SLOs may be tightened if consistently met with headroom
- SLOs may be relaxed if consistently missed despite engineering effort
- All changes require documentation update and stakeholder approval
