# Temporal Server — Full Alert Index

Complete reference for all server alert definitions. Includes both implemented and planned alerts.

## Alert Files

| File | Scope | Drop in if… |
|---|---|---|
| [`temporal-server-alerts.yaml`](./temporal-server-alerts.yaml) | Single and multi-cluster — core server health, persistence, shard queues, visibility, pollers | All deployments |
| [`temporal-failover-alerts.yaml`](./temporal-failover-alerts.yaml) | Multi-cluster replication only — graceful handover pre-flight, drain, and post-flip | You run global namespaces with active-standby replication |

Sections 0–19 below are all in `temporal-server-alerts.yaml`. Section 20 is in `temporal-failover-alerts.yaml`.

> **Essential Set:** A curated subset of 29 alerts has been selected for deployment from `temporal-server-alerts.yaml`. See [README.md](./README.md) for setup instructions and runbook links.
> **Planning document:** See [planning.md](./planning.md) for design decisions and the full working notes.

> **Tuning note:** All thresholds and `for` durations documented here are baselines — calibrated starting points that should work well for most production deployments. Different workloads, cluster sizes, and SLO requirements will need different values. The `for` duration controls how long a condition must hold continuously before the alert fires: shorter values catch problems faster at the cost of more noise from transient spikes; longer values reduce false positives but delay detection. Treat every value here as a starting point and adjust to your environment.

---

## Status Key

- ✅ **Implemented** — alert is in `temporal-server-alerts.yaml` and deployed
- 📋 **Planned** — defined in planning.md, not yet implemented

---

## Table of Contents

- [Section 0 — History Host Health](#section-0--history-host-health) (#0a, #0b, #0b-critical, #0c, #94, #95)
- [Section 1 — Cluster Throughput](#section-1--cluster-throughput) (#1–#6)
- [Section 2 — Shard and Workflow Lock Latencies](#section-2--shard-and-workflow-lock-latencies) (#7–#10)
- [Section 3 — Persistence](#section-3--persistence) (#11–#18, #89)
- [Section 4 — Service Latencies](#section-4--service-latencies) (#19–#24)
- [Section 5 — Service Requests and Errors](#section-5--service-requests-and-errors) (#25–#28)
- [Section 6 — Throttling and Limits](#section-6--throttling-and-limits) (#29–#30)
- [Section 7 — Busy Workflow Throttling](#section-7--busy-workflow-throttling) (#31–#33)
- [Section 8 — Shard Movement](#section-8--shard-movement) (#34, #78, #79)
- [Section 8a — Archival Health](#section-8a--archival-health) (#81–#82)
- [Section 8b — History Scavenger](#section-8b--history-scavenger) (#90)
- [Section 8c — History Task Cleanup](#section-8c--history-task-cleanup) (#91)
- [Section 8d — Namespace Deletion](#section-8d--namespace-deletion) (#92)
- [Section 8e — Dynamic Config](#section-8e--dynamic-config) (#96)
- [Section 9 — Shard Queue Health](#section-9--shard-queue-health) (#34a–#34j)
- [Section 10 — History Timer Task Info](#section-10--history-timer-task-info) (#35–#39)
- [Section 11 — Workflow Stats](#section-11--workflow-stats) (#40–#41)
- [Section 12 — Workflow History, State and Payload Sizes](#section-12--workflow-history-state-and-payload-sizes) (#42–#47, #75)
- [Section 13 — Matching Task Queue Info](#section-13--matching-task-queue-info) (#74, #88)
- [Section 14 — SDK Workers Info](#section-14--sdk-workers-info) (#48–#56, #76–#77)
- [Section 15 — Pollers](#section-15--pollers) (#57–#58)
- [Section 16 — Visibility](#section-16--visibility) (#59–#63, #59a–#59c)
- [Section 18 — Cluster Replication](#section-18--cluster-replication) (#64–#71, #93)
- [Section 19 — Authorization](#section-19--authorization) (#72–#73)
- [Section 20 — Namespace Failover: Graceful Handover](#section-20--namespace-failover-graceful-handover) (#FAILOVER-PRE-01–#FAILOVER-POST-03)

---

## Section 0 — History Host Health

> **Dashboard:** [Temporal History Host Health Dashboard](../../dashboards/server/history-health-dashboard.json) (`history-health-dashboard.json`) — **not** the main Temporal Server Dashboard. This is the only section that references the companion health dashboard.
> **Metric:** `host_health` — emitted only when an external poller calls `AdminHandler.DeepHealthCheck` on the frontend, which fans out to each history pod. Alerts 94 and 95 use other metrics, listed on each.

### Alert 0a — History Pod Disappeared

| Field | Value |
|---|---|
| Status | 📋 Planned |
| Severity | critical |
| Component | history |

**Condition:** `clamp_min(max_over_time(count(host_health{service_name="history"})[1h:1m]) - (count(host_health{service_name="history"}) or vector(0)), 0) >= 1`

Fires when any pod stops emitting `host_health` compared to the fleet baseline seen in the last hour. A crashed or killed pod goes absent rather than reporting NOT_SERVING — this alert is required alongside 0b to catch pod loss. Alert 0b cannot detect this case.

---

### Alert 0b — History Pod Degraded (Warning)

| Field | Value |
|---|---|
| Status | 📋 Planned |
| Severity | warning |
| Component | history |

**Condition:** `sum(clamp_max(host_health{service_name="history"} == 2, 1)) >= 1`

Fires when any pod is reporting `NOT_SERVING` (`host_health == 2`). This is the early signal — the cluster is still functional and a graceful namespace failover (handover) is still possible. Investigate immediately. Do not wait for this to escalate to 0b-critical before acting, as a graceful failover requires the active cluster to still be partially operational to drain replication tasks.

Covers persistence/RPC threshold breaches (checks 2–5) and the degenerate case where the pod's in-process health component errors (check 1a). Note: `host_health == 3` (DECLINED_SERVING — pod starting up or shutting down) is intentionally excluded to avoid noise during normal rolling restarts.

**By server release:** on v1.28.x the gauge never records `2`, so 0b never fires there. From v1.32.0 a history pod never records `3`. A pod that is still not ready 60 seconds after it starts records `2`, so 0b can fire during a normal restart. See [How `host_health` differs by server release](../../../playbooks/history-host-health.md#how-host_health-differs-by-server-release).

---

### Alert 0b-critical — History Fleet Majority Degraded (Critical)

| Field | Value |
|---|---|
| Status | 📋 Planned |
| Severity | critical |
| Component | history |

**Condition:** `sum(clamp_max(host_health{service_name="history"} == 2, 1)) / count(host_health{service_name="history"}) > 0.5`

Fires when more than 50% of history pods are reporting `NOT_SERVING`. At this point the cluster is severely degraded. If the infrastructure issue is confirmed and not recovering, initiate failover for all global namespaces immediately. If the cluster is no longer responsive, graceful failover (handover) may no longer be possible — forced failover with potential replication task loss may be the only option. See the failover guidance in the runbook.

---

### Alert 0c — Metric Freshness Stale

| Field | Value |
|---|---|
| Status | 📋 Planned |
| Severity | critical |
| Component | history |

**Condition:** `time() - max(timestamp(host_health{service_name="history"})) > 120`

Fires when `host_health` hasn't been updated in 120 seconds. Means the external poller cannot reach the frontend, or the frontend is down. Absence of data from a running poller is itself a health signal.

---

### Alert 94 — History Pod Has Shards but Gets No Requests

| Field | Value |
|---|---|
| Status | ✅ Essential Set |
| UID | `temporal-alert-094` |
| Severity | critical |
| Panel | History Pods With Shards but No Requests (Last 5 Minutes) (73) |
| `for` | 5m |
| `noDataState` | OK |

**Condition:**
```promql
max by (instance) (numshards_gauge{service_name="history"} > 0 unless on (instance) (sum by (instance) (rate(service_requests{service_name="history"}[5m])) > 0))
  and on () (count(sum by (instance) (rate(service_requests{service_name="history"}[5m])) > 0) > 0)
```

A history pod owns shards but got no requests for 5 minutes while another history pod did. The most likely reason is that the frontend cannot reach it, so every call for a workflow on its shards fails. Uses server metrics only. On a cluster with very little traffic and no health poller it can fire for a reachable pod. See the [runbook](./runbooks/94-history-pod-shards-no-requests.md) and the [History Host Health playbook](../../../playbooks/history-host-health.md).

---

### Alert 95 — Frontend Cannot Reach a History Pod

| Field | Value |
|---|---|
| Status | ✅ Essential Set |
| UID | `temporal-alert-095` |
| Severity | critical |
| Panel | History Pods Frontend Cannot Reach (Health Poller) (74) |
| `for` | 1m |
| `noDataState` | OK |

**Condition:**
```promql
max by (host) (temporal_health_poller_history_host_unreachable) > 0
```

The health poller's DeepHealthCheck reported that the frontend could not reach a history pod. The earliest signal for this case. The metric comes from the health poller, not the server, and needs server v1.31.0 or later: without the poller exporting its per-pod results, or on an earlier server, the alert never fires, and alert 94 is the fallback. See the [runbook](./runbooks/95-frontend-cannot-reach-history-pod.md) and the [History Host Health playbook](../../../playbooks/history-host-health.md).

---

## Section 1 — Cluster Throughput

> **Dashboard panels:** Total RPS (panel 21), RPS per Namespace (panel 20)
> **Metric:** `service_requests`
> **Component:** frontend

### Alert 1 — Total RPS Drops to Zero

| Field | Value |
|---|---|
| Status | ✅ Implemented |
| UID | `temporal-alert-001` |
| Severity | critical |
| Panel | 21 |
| `for` | 5m |
| `noDataState` | NoData |

**Condition:** `sum(rate(service_requests{service_name="frontend"}[5m])) < 1`

Total frontend RPS has dropped to zero. The frontend is up and reporting metrics but receiving no requests — the cluster is unreachable from clients and from other Temporal services.

**Runbook:** [01-total-rps-zero.md](./runbooks/01-total-rps-zero.md)

---

### Alert 1b — Frontend Metrics Absent

| Field | Value |
|---|---|
| Status | ✅ Implemented |
| UID | `temporal-alert-001b` |
| Severity | critical |
| Panel | 21 |
| `for` | 2m |
| `noDataState` | OK |

**Condition:** `absent(rate(service_requests{service_name="frontend"}[5m])) > 0`

Companion to alert 1. Fires when the `service_requests` series for the frontend disappears entirely (pod crash, scrape failure). Alert 1 cannot fire in this case because there is no value to evaluate. `noDataState: OK` — when the series is present, `absent()` returns no data, which is the healthy state.

**Runbook:** [01b-frontend-metrics-absent.md](./runbooks/01b-frontend-metrics-absent.md)

---

### Alert 2 — Total RPS Approaching Limit

| Field | Value |
|---|---|
| Status | 📋 Planned |
| Severity | warning |
| Panel | Total RPS |

**Condition:** Total frontend RPS exceeds warning threshold (default ~2,000 — assumes ~3 frontend instances; adjust to `frontend.rps` × instance count).

---

### Alert 3 — Total RPS Over Limit

| Field | Value |
|---|---|
| Status | 📋 Planned |
| Severity | critical |
| Panel | Total RPS |

**Condition:** Total frontend RPS exceeds red threshold (default ~7,000) — active throttling is happening, users are receiving `RpsLimit` errors.

---

### Alert 4 — Namespace RPS Drops to Zero

| Field | Value |
|---|---|
| Status | ✅ Implemented |
| UID | `temporal-alert-004` |
| Severity | critical |
| Panel | 20 |
| `for` | 5m |
| `noDataState` | NoData |

**Condition:** `sum by (namespace) (rate(service_requests{service_name="frontend",namespace!="_unknown_"}[5m])) < 1`

A specific namespace is receiving no frontend requests. Other namespaces may be healthy. Check if alert 1 is also firing — if so this is cluster-wide; otherwise check if workers for this namespace are running and connected.

**Runbook:** [04-namespace-rps-zero.md](./runbooks/04-namespace-rps-zero.md)

---

### Alert 5 — Namespace RPS Approaching Limit

| Field | Value |
|---|---|
| Status | 📋 Planned |
| Severity | warning |
| Panel | RPS per Namespace |

**Condition:** Per-namespace RPS approaches `frontend.namespaceRPS` warning level (default 2,400/host).

---

### Alert 6 — Namespace RPS Over Limit

| Field | Value |
|---|---|
| Status | 📋 Planned |
| Severity | critical |
| Panel | RPS per Namespace |

**Condition:** Per-namespace RPS exceeds `frontend.namespaceRPS` hard limit — users are receiving `RpsLimit` throttle errors for this namespace.

---

## Section 2 — Shard and Workflow Lock Latencies

> **Dashboard panels:** Shard Lock Latency (panel 14), Workflow Lock Latency
> **Metrics:** `semaphore_latency`
> **Component:** history

### Alert 7 — Shard Lock Latency High

| Field | Value |
|---|---|
| Status | 📋 Planned |
| Severity | warning |
| Panel | Shard Lock Latency (14) |

**Condition:** `histogram_quantile(0.99, ...(semaphore_latency_bucket{operation="ShardInfo"}...)) > 0.15`

p99 shard lock latency exceeds 150ms.

---

### Alert 8 — Shard Lock Latency Critical

| Field | Value |
|---|---|
| Status | ✅ Implemented |
| UID | `temporal-alert-008` |
| Severity | critical |
| Panel | 14 |
| `for` | 5m |
| `noDataState` | NoData |

**Condition:** `histogram_quantile(0.99, sum by (le) (rate(semaphore_latency_bucket{operation="ShardInfo",service_name="history"}[5m]))) > 0.3`

**Threshold:** p99 > 300ms

p99 shard lock latency exceeds 300ms. Indicates history service issues, elevated DB latencies holding the lock longer, or hot shard conditions from high-frequency reuse of the same workflow ID.

**Runbook:** [08-shard-lock-latency-critical.md](./runbooks/08-shard-lock-latency-critical.md)

---

### Alert 9 — Workflow Lock Latency High

| Field | Value |
|---|---|
| Status | 📋 Planned |
| Severity | warning |
| Panel | Workflow Lock Latency |

**Condition:** p99 workflow lock latency exceeds 200ms.

---

### Alert 10 — Workflow Lock Latency Critical

| Field | Value |
|---|---|
| Status | 📋 Planned |
| Severity | critical |
| Panel | Workflow Lock Latency |

**Condition:** p99 workflow lock latency exceeds 400ms.

---

## Section 3 — Persistence

> **Dashboard panels:** Persistence Latencies (panel 71), Persistence Requests Total, Persistence Availability, Persistence Errors by Namespace, SQL DB Connection Pool
> **Metric:** `persistence_latency`, `persistence_requests`, `persistence_errors`
> **Component:** persistence

### Alert 11 — Persistence Latency High

| Field | Value |
|---|---|
| Status | 📋 Planned |
| Severity | warning |
| Panel | Persistence Latencies (71) |

**Condition:** p99 persistence latency exceeds 300ms for any covered critical-path operation.

---

### Alert 12 — Persistence Latency Critical

| Field | Value |
|---|---|
| Status | ✅ Implemented |
| UID | `temporal-alert-012` |
| Severity | critical |
| Panel | 71 |
| `for` | 5m |
| `noDataState` | NoData |

**Condition:**
```promql
histogram_quantile(0.99, sum by (operation, le) (rate(persistence_latency_bucket{
  operation=~"CreateWorkflowExecution|UpdateWorkflowExecution|ConflictResolveWorkflowExecution|
              GetWorkflowExecution|GetCurrentExecution|AppendHistoryNodes|ReadHistoryBranch|
              CreateTasks|GetTasks|GetTransferTasks|GetTimerTasks|CompleteTransferTask|CompleteTimerTask"
}[5m]))) > 1
```

**Threshold:** p99 > 1s

p99 persistence latency has exceeded 1s for a critical-path DB operation. Persistence latencies can cause delays writing and reading from the database, causing slowness for critical operations that support forward progress of workflow executions.

**Runbook:** [12-persistence-latency-critical.md](./runbooks/12-persistence-latency-critical.md)

---

### Alert 13 — Persistence QPS Approaching Limit

| Field | Value |
|---|---|
| Status | 📋 Planned |
| Severity | warning |
| Panel | Persistence Requests Total |

**Condition:** Total persistence req/s exceeds 7,000 (based on `history.persistenceMaxQPS` default 9,000/host).

---

### Alert 14 — Persistence Availability Degraded

| Field | Value |
|---|---|
| Status | 📋 Planned |
| Severity | warning |
| Panel | Persistence Availability |

**Condition:** Persistence success rate drops below 99%.

---

### Alert 15 — Persistence Availability Critical

| Field | Value |
|---|---|
| Status | 📋 Planned |
| Severity | critical |
| Panel | Persistence Availability |

**Condition:** Persistence success rate drops below 95%.

---

### Alert 16 — Persistence Errors Elevated

| Field | Value |
|---|---|
| Status | 📋 Planned |
| Severity | warning |
| Panel | Persistence Errors by Namespace |

**Condition:** Sustained persistence error rate above zero for any namespace.

---

### Alert 17 — SQL Connection Pool Near Saturation

| Field | Value |
|---|---|
| Status | 📋 Planned |
| Severity | warning |
| Panel | SQL DB Connection Pool |

**Condition:** Open connections exceeding 90% of configured max. SQL backends only.

---

### Alert 18 — SQL Connection Pool Saturated

| Field | Value |
|---|---|
| Status | 📋 Planned |
| Severity | critical |
| Panel | SQL DB Connection Pool |

**Condition:** Open connections at or exceeding configured max. SQL backends only.

---

### Alert 89 — Hot Shard: Uneven Per-Shard Load

| Field | Value |
|---|---|
| Status | 📋 Planned |
| Severity | warning |
| Panel | Per-Shard Persistence RPS Distribution (Hot-Shard Detector) (2304), Hottest Shard RPS (2305) |

**Condition:** `histogram_quantile(1.00, sum by (le) (rate(persistence_shard_rps_bucket{service_name="history"}[5m]))) > 200 and (histogram_quantile(1.00, sum by (le) (rate(persistence_shard_rps_bucket{service_name="history"}[5m]))) / clamp_min(histogram_quantile(0.50, sum by (le) (rate(persistence_shard_rps_bucket{service_name="history"}[5m]))), 1)) > 8` for 15m.

At least one history shard is doing far more persistence work than the rest — the **hottest** shard (`max`) is above a meaningful floor (200 requests/sec) and at least 8× the typical shard (`p50`). Uses `max` (not p999) so it catches a **single** hot shard even on a large fleet, where one hot shard sits above the 99.9th percentile and p999 would miss it. This detects a hot shard early, before it surfaces as shard-lock latency (alerts 7 / 8) or queue lag (alerts 34a–34d). No metric carries a shard id, so this fires on the distribution shape; use the playbook to find which shard and what is driving it. **Caveats:** `max` is coarse (rounded to the histogram bucket boundary), so the ratio's magnitude is approximate; the metric only reflects shards active in the window, so this needs a **busy fleet of many active shards** to be meaningful (noisy on tiny or idle clusters); and both numbers are cluster-specific starting points — **tune the floor and the ratio to your cluster's normal skew before enabling.** The metric `persistence_shard_rps` is default-on (`system.persistenceHealthSignalMetricsEnabled`) and works on both SQL and Cassandra.

**Playbook:** [Hot Shard — Detection & Remediation](../../../playbooks/hot-shard-detection-remediation.md)

---

## Section 4 — Service Latencies

> **Dashboard panels:** Frontend/History/Matching Service Latency panels
> **Metric:** `service_latency`
> **Component:** frontend, history, matching

### Alert 19 — Frontend Service Latency High

| Field | Value |
|---|---|
| Status | 📋 Planned |
| Severity | warning |
| Panel | Frontend Service Latency |

**Condition:** p99 frontend latency exceeds 300ms (excludes `PollWorkflowTaskQueue`, `PollActivityTaskQueue`).

---

### Alert 20 — Frontend Service Latency Critical

| Field | Value |
|---|---|
| Status | 📋 Planned |
| Severity | critical |
| Panel | Frontend Service Latency |

**Condition:** p99 frontend latency exceeds 2s.

---

### Alert 21 — History Service Latency High

| Field | Value |
|---|---|
| Status | 📋 Planned |
| Severity | warning |
| Panel | History Service Latency |

**Condition:** p99 history latency exceeds 400ms.

---

### Alert 22 — History Service Latency Critical

| Field | Value |
|---|---|
| Status | 📋 Planned |
| Severity | critical |
| Panel | History Service Latency |

**Condition:** p99 history latency exceeds 2s.

---

### Alert 23 — Matching Service Latency High

| Field | Value |
|---|---|
| Status | 📋 Planned |
| Severity | warning |
| Panel | Matching Service Latency |

**Condition:** p99 matching latency exceeds 400ms (excludes `PollWorkflowTaskQueue`, `PollActivityTaskQueue`, `MatchingClientGetTaskQueueUserData`).

---

### Alert 24 — Matching Service Latency Critical

| Field | Value |
|---|---|
| Status | 📋 Planned |
| Severity | critical |
| Panel | Matching Service Latency |

**Condition:** p99 matching latency exceeds 2s.

---

## Section 5 — Service Requests and Errors

> **Dashboard panels:** Service Panics (panel 99), Service Errors by Namespace (panel 92), Service Requests by Namespace
> **Metrics:** `service_panics`, `service_errors`, `service_requests`
> **Component:** server, frontend

### Alert 25 — Service Panic Detected

| Field | Value |
|---|---|
| Status | ✅ Implemented |
| UID | `temporal-alert-025` |
| Severity | critical |
| Panel | 99 |
| `for` | 1m |
| `noDataState` | NoData |

**Condition:** `sum by (service_name) (rate(service_panics[5m])) > 0`

A Go panic has been detected in a Temporal service. Depending on where the panic occurs this can cause shard loss, incomplete workflow state transitions, or task corruption. The panic stack trace in pod logs is the primary diagnostic artifact.

**Runbook:** [25-service-panic-detected.md](./runbooks/25-service-panic-detected.md)

---

### Alert 26 — Service Error Rate Elevated

| Field | Value |
|---|---|
| Status | 📋 Planned |
| Severity | warning |
| Panel | Service Errors by Namespace (92) |

**Condition:** Sustained service error rate for any namespace above zero.

---

### Alert 27 — Service Error Rate Critical

| Field | Value |
|---|---|
| Status | ✅ Implemented |
| UID | `temporal-alert-027` |
| Severity | critical |
| Panel | 92 |
| `for` | 2m |
| `noDataState` | NoData |

**Condition:** `sum by (namespace) (rate(service_errors{service_name="frontend",namespace!="_unknown_"}[5m])) / sum by (namespace) (rate(service_requests{service_name="frontend",namespace!="_unknown_"}[5m])) > 0.3`

**Threshold:** > 30% error ratio

More than 30% of frontend requests are returning errors for a namespace. Check Service Errors by Namespace and Persistence Latencies panels to identify root cause.

**Runbook:** [27-service-error-rate-critical.md](./runbooks/27-service-error-rate-critical.md)

---

### Alert 28 — Namespace RPS Approaching Limit

| Field | Value |
|---|---|
| Status | 📋 Planned |
| Severity | warning |
| Panel | Service Requests by Namespace |

**Condition:** Per-namespace request rate approaching `frontend.namespaceRPS` limit.

---

## Section 6 — Throttling and Limits

> **Dashboard panel:** Resource Exhausted with Cause (panel 121)
> **Metric:** `service_errors_resource_exhausted`
> **Component:** persistence

### Alert 29 — RPS/QPS Throttling Active

| Field | Value |
|---|---|
| Status | 📋 Planned |
| Severity | warning |
| Panel | Resource Exhausted with Cause (121) |

**Condition:** `sum(rate(service_errors_resource_exhausted{resource_exhausted_cause=~"RpsLimit|PersistenceLimit"}[5m])) > 0`

Resource exhausted errors with cause `RpsLimit` or `QpsLimit` — configured rate limits are being hit.

---

### Alert 30 — System Overload Throttling

| Field | Value |
|---|---|
| Status | ✅ Implemented |
| UID | `temporal-alert-030` |
| Severity | critical |
| Panel | 121 |
| `for` | 1m |
| `noDataState` | NoData |

**Condition:** `sum(rate(service_errors_resource_exhausted{resource_exhausted_cause=~"SystemOverloaded|CircuitBreakerOpen"}[5m])) > 0`

Resource exhausted errors with cause `SYSTEM_OVERLOADED` or `CIRCUIT_BREAKER_OPEN`. Unlike configured RPS/QPS limits, these are dynamic self-protection responses — the cluster is actively shedding load because it cannot keep up.

**Runbook:** [30-system-overload-throttling.md](./runbooks/30-system-overload-throttling.md)

---

## Section 7 — Busy Workflow Throttling

> **Dashboard panels:** Transfer Tasks Throttled by a Busy Workflow (panel 143), Transfer Active Task Errors Discarded (panel 141)
> **Metric:** `task_errors`, `task_errors_discarded`
> **Component:** history

### Alert 31 — Busy Workflow Throttling Elevated

| Field | Value |
|---|---|
| Status | 📋 Planned |
| Severity | warning |
| Panel | Transfer Tasks Throttled by a Busy Workflow |

**Condition:** Sustained busy workflow error rate above zero.

---

### Alert 32 — Busy Workflow Throttling Critical

| Field | Value |
|---|---|
| Status | 📋 Planned |
| Severity | critical |
| Panel | Transfer Tasks Throttled by a Busy Workflow |

**Condition:** High sustained busy workflow error rate.

---

### Alert 33 — Transfer Tasks Being Discarded

| Field | Value |
|---|---|
| Status | 📋 Planned (removed from Essential Set) |
| Severity | critical |
| Panel | Transfer Active Task Errors Discarded (141) |

**Condition:** Any tasks being discarded — cluster gave up retrying, tasks are lost.

> Removed from Essential Set: `task_errors_discarded` only emits on standby clusters. Not applicable to single active cluster deployments.

---

## Section 8 — Shard Movement

> **Dashboard panels:** Shards Created/Removed/Closed (panel 60), Service Restarts (panel 63), Owned Shards (Total) (panel 2120)
> **Metrics:** `sharditem_created_count`, `sharditem_removed_count`, `shard_closed_count`, `restarts`, `numshards_gauge`, `persistence_error_with_type`
> **Component:** history

### Alert 34 — Unexpected Shard Movement

| Field | Value |
|---|---|
| Status | ✅ Implemented |
| UID | `temporal-alert-034` |
| Severity | critical |
| Panel | 60 |
| `for` | 10m |
| `noDataState` | NoData |

**Condition:**
```promql
(
  sum(rate(sharditem_created_count{service_name="history"}[5m]))
  + sum(rate(sharditem_removed_count{service_name="history"}[5m]))
  + sum(rate(shard_closed_count{service_name="history"}[5m]))
  > 0
)
unless (sum(increase(restarts{service_name="history"}[8m])) > 0)
```

Shard churn detected without a corresponding history pod restart in the last 8 minutes. Shard movement during planned restarts or scaling is expected and filtered. Unexpected movement indicates DB pressure causing ownership loss, membership instability, or a history pod unable to maintain shard leases.

**Runbook:** [34-unexpected-shard-movement.md](./runbooks/34-unexpected-shard-movement.md)

---

### Alert 78 — Shard Fleet Deficit

| Field | Value |
|---|---|
| Status | ✅ Implemented |
| UID | `temporal-alert-078` |
| Severity | critical |
| Panel | 2120 |
| `for` | 15m |
| `noDataState` | NoData |

**Condition:**
```promql
sum(numshards_gauge{service_name="history"}) < 2048
```

> **IMPORTANT:** `2048` is a placeholder for this cluster's configured `NumberOfShards`. Update it to match your deployment before enabling.

Sum of shards currently owned across the entire history fleet has stayed below the cluster's configured total shard count for 15 minutes straight — a genuinely unowned shard, not just a slow one. Alert 34 (shard churn) can miss this case: a permanently stuck shard often stops churning entirely once acquisition attempts settle into an identical, repeating CAS failure, rather than continuing to generate create/remove/close events. `numshards_gauge` catches the coverage gap directly regardless of whether churn is still happening.

If Cassandra persistence is used, a common root cause is a `range_id` divergence — the shard row's `range_id` column and the `RangeId` embedded in its serialized blob get out of sync, most often from a prior non-atomic manual repair, a backup/restore from an inconsistent snapshot, or legacy server code. Every acquisition attempt then fails an identical CAS check forever; no automatic self-healing is possible.

**Runbook:** [78-shard-fleet-deficit.md](./runbooks/78-shard-fleet-deficit.md)

---

### Alert 79 — Shard Ownership Loss Persisting

| Field | Value |
|---|---|
| Status | ✅ Implemented |
| UID | `temporal-alert-079` |
| Severity | critical |
| Panel | 77 |
| `for` | 10m |
| `noDataState` | NoData |

**Condition:**
```promql
sum(rate(persistence_error_with_type{service_name="history",operation="UpdateShard",error_type="persistence_ShardOwnershipLostError"}[5m])) > 0
```

`UpdateShard` is failing its conditional write with `ShardOwnershipLostError` continuously for at least 10 minutes. A single occurrence during a normal ownership handoff (rolling restart, rebalance) is expected and self-resolves within seconds — this error type is deliberately excluded from the generic `persistence_errors` counter for exactly that reason, so this alert queries `persistence_error_with_type` directly with the specific `operation`/`error_type` label pair instead of relying on the generic error rate. A sustained rate means at least one shard is permanently unable to complete its CAS check on acquisition; this typically fires alongside Alert 78 (Shard Fleet Deficit).

**Runbook:** [79-shard-ownership-loss-persisting.md](./runbooks/79-shard-ownership-loss-persisting.md)

### Alert 80 — History Task DLQ Stranding

| Field | Value |
|---|---|
| Status | ✅ Implemented |
| UID | `temporal-alert-080` |
| Severity | critical |
| Panel | 2202 |
| `for` | 10m |
| `noDataState` | OK |

**Condition:**
```promql
sum(rate(task_terminal_failures{operation=~"Timer(Active|Standby)Task(ActivityRetryTimer|ActivityTimeout|UserTimer|WorkflowBackoffTimer)|Transfer(Active|Standby)Task(Activity|WorkflowTask)"}[5m])) > 0
```

> **Why `task_terminal_failures` and not `dlq_writes`.** `dlq_writes` only carries the
> `operation` label from server **v1.32.0**; on older servers an operation-filtered query on it
> returns nothing, so this alert would never fire. `task_terminal_failures` carries `operation`
> on every version. It records the moment a task is marked terminally failed — the same moment.
> With `history.TaskDLQEnabled` off this alert goes blind rather than quiet: a corrupt or
> otherwise non-retryable task is dropped and marked complete, counted by
> `task_errors_corruption` instead, and a task failing with unexpected but retryable errors is
> never dead-lettered at all — it retries with no limit. Neither path records
> `task_terminal_failures`, so silence here does not mean nothing is being abandoned.

Execution-stranding history tasks (activity retry/timeout timers, user timers, workflow start timers, activity/workflow-task dispatch; Active + Standby) are being written to the history task DLQ. A DLQ'd task is removed from the active queue and **not** auto-retried — for a retrying activity this strands it until an operator redrives the DLQ or pause/unpauses it. The usual trigger is a prolonged database outage/overload that drives persistence operations to time out (`context deadline exceeded` / `context canceled`), which count toward `history.TaskDLQUnexpectedErrorAttempts` (default 70 ≈ 1h). DB-agnostic — fires the same on Cassandra and SQL. Visibility, retention (`DeleteHistoryEvent`), and workflow-task-timeout DLQ writes are deliberately excluded (WFT timeouts covered by alerts 56/76), as are rate-limit rejections (`ResourceExhausted`, which are excused and never dead-lettered). Intentionally strict (`> 0` sustained 10m); tunable — see the runbook. Cluster-wide (no namespace filter), consistent with the Essential Set.

**Runbook:** [80-history-task-dlq-stranding.md](./runbooks/80-history-task-dlq-stranding.md)

---

## Section 8a — Archival Health

> **Dashboard panels:** Archival Health row — Signal 1 Archival Attempt Error Rate (panel 2211), Archival Attempts by Status (panel 2212), Signal 2 History Task DLQ Writes & Write Failures (panel 2213)
> **Metrics:** `archiver_archive_latency` (`status` = ok / err / rate_limit_exceeded), `task_terminal_failures` (`operation="ArchivalTaskArchiveExecution"`), `task_dlq_failures`
> **Component:** history
>
> Detection surface for a **sustained archival-backend (S3 / GCS / custom) outage**. A dead backend fails every closed workflow's archival task; after `history.TaskDLQUnexpectedErrorAttempts` (default 70 ≈ 1h) each is dead-lettered, and a large burst of DLQ writes can back-pressure the whole database. Full mechanism and recovery in the [Archival Backend Outage playbook](../../../playbooks/detecting-recovering-archival-outage.md).

### Alert 81 — Archival Backend Failing

| Field | Value |
|---|---|
| Status | ✅ Implemented |
| UID | `temporal-alert-081` |
| Severity | critical |
| Panel | 2211 |
| `for` | 10m |
| `noDataState` | OK |

**Condition:**
```promql
sum(rate(archiver_archive_latency_count{status="err"}[5m])) > 0
```

Archival attempts to the configured backend are failing (`archiver_archive_latency`, `status="err"`). `status="err"` excludes rate-limit rejections (`status="rate_limit_exceeded"`), so this reflects genuine backend failures — the backend is unreachable or persistently erroring. This is the **earliest** signal of an archival outage: it fires roughly **1 hour before** failing archival tasks reach the history task DLQ (they must first accumulate `history.TaskDLQUnexpectedErrorAttempts`, default 70). Catching it here gives ~1h of lead time to pause archival before any DLQ pressure begins. Intentionally simple (`> 0` sustained 10m); for a workload with occasional benign archival blips, switch to a ratio condition or raise the window — see the runbook. Essential Set.

**Runbook:** [81-archival-backend-failing.md](./runbooks/81-archival-backend-failing.md)

---

### Alert 82 — History Task DLQ Write Failures

| Field | Value |
|---|---|
| Status | ✅ Implemented |
| UID | `temporal-alert-082` |
| Severity | critical |
| Panel | 2213 |
| `for` | 5m |
| `noDataState` | OK |

**Condition:**
```promql
sum(rate(task_dlq_failures[5m])) > 0
```

Writes to the history task DLQ are themselves **failing** (`task_dlq_failures`). General — applies to **any** history task type (transfer, timer, visibility, archival, outbound) — and severe: the database cannot even accept DLQ writes, typically because it is overloaded (e.g. a flood of tasks being dead-lettered onto the single-partition DLQ driving lightweight-transaction / row-lock contention). Failed DLQ writes are retried indefinitely, adding more load. This is a **worse** condition than Alert 80 (tasks *being written* to the DLQ): here the writes are *failing*, indicating active database distress. A common driver is a sustained archival-backend outage under load (Alert 81) — pause archival to stop the flood. Essential Set.

**Runbook:** [82-history-task-dlq-write-failures.md](./runbooks/82-history-task-dlq-write-failures.md)

---

## Section 8b — History Scavenger

> **Dashboard panels:** History Scavenger row — Scavenger Activity — Skipped vs Handled (panel 2302), Scavenger Errors (panel 2303)
> **Metrics:** `scavenger_skips`, `scavenger_success`, `scavenger_errors` (tag `operation="HistoryScavenger"`; append `_total` on the OpenTelemetry reporter)
> **Component:** worker

### Alert 90 — History Scavenger Errors

| Field | Value |
|---|---|
| Status | Documented — **not in the Essential Set** (multi-cluster-specific, warning-level, cluster-tunable threshold) |
| UID | `temporal-alert-090` |
| Severity | warning |
| Panel | 2303 |
| `for` | 30m |
| `noDataState` | OK |

**Condition:**
```promql
sum(increase(scavenger_errors{operation="HistoryScavenger"}[24h])) > 5
```

**Why it's not in the Essential Set:** it targets the XDC standby database-growth scenario (multi-cluster only), it's warning-level hygiene rather than an outage, the metric name is reporter-dependent (`scavenger_errors` on the tally reporter, `scavenger_errors_total` on OpenTelemetry), and the `>5 / 24h` threshold is a heuristic that wants tuning on very large clusters (there, prefer an error-*fraction* expression). Provision it only if you run global namespaces on SQL persistence.

The history scavenger is erroring while processing branches (`scavenger_errors`) — it can't read a branch, can't check whether a branch's workflow still exists, or a delete is failing. Healthy baseline is ~0, so >5 errors/24h filters transient blips while catching systematic failure (usually the database under pressure). While it errors, leftover history isn't cleared and those tables can grow — a different cause than the scavenger's normal 60-day age wait. Covers only the scavenger-erroring sub-case of standby database growth; the fuller diagnosis (unreplicated deletes, the 60-day wait, comparing table sizes between clusters) is in the playbook.

**Playbook:** [XDC Standby Database Growth on SQL](../../../playbooks/xdc-standby-database-growth-sql.md#11-watch-the-scavengers-own-metrics-the-history-gap)

---

## Section 8c — History Task Cleanup

> **Dashboard panels:** History Task Cleanup row — Task Row Cleanup Attempts by Category (panel 2414), Task Row Cleanup Failures by Category (2412), Task Row Cleanup Latency by Category (2411), Task Row Cleanup Success Rate (2413)
> **Metrics:** `persistence_requests`, `persistence_errors`, `persistence_error_with_type`, `persistence_latency`, all filtered to `operation=~"RangeComplete.*"`
> **Component:** history

### Alert 91 — Task Row Cleanup Failing

| Field | Value |
|---|---|
| Status | ✅ Essential Set |
| UID | `temporal-alert-091` |
| Severity | critical |
| Panel | Task Row Cleanup Failures by Category (2412), Task Row Cleanup Latency by Category (2411) |
| `for` | 10m |
| `noDataState` | OK |

**Condition:**
```promql
sum by (operation) (rate(persistence_errors{operation=~"RangeComplete.*",service_name="history"}[5m])) > 0
```

Task rows are removed by one `DELETE` per shard per checkpoint, covering everything older than the queue's deletion watermark. **On a healthy cluster those deletes never fail**, so the baseline is a true zero and the alert needs no tuned threshold — any sustained non-zero is actionable.

**What firing means.** The statement is unchunked — no `LIMIT`, no batching — and runs under a **hard-coded 5-second timeout that no dynamic config changes**. Once the span is too large to clear inside it, the attempt is cancelled and deletes nothing, and because the lower bound only advances on success **the next attempt covers the same span**. A span too large to clear in five seconds stays exactly that large, retried roughly every ten seconds, and does not recover on its own. Each cancelled attempt still pays full cost in CPU, I/O and WAL on the database while removing zero rows, which is why this is severity high rather than a hygiene warning: it is actively consuming capacity your workloads need.

**Do not respond by raising task throughput.** Draining faster moves more watermarks, which produces more oversized deletes. The fix is reducing the number of rows the statement matches — see the playbook.

---

## Section 8d — Namespace Deletion

> **Dashboard panels:** Namespace Deletion row — Namespace Deletions Failed (panel 2604), Namespace Deletions Completed (2603), Namespace Deletion — Executions Deleted per Second (2601)
> **Metrics:** `reclaim_resources_namespace_delete_failure`, `reclaim_resources_namespace_delete_success`, `delete_executions_success`, `delete_executions_failure`
> **Component:** worker

### Alert 92 — Namespace Deletion Failed

| Field | Value |
|---|---|
| Status | Documented — **not in the Essential Set** (warning-level, and a single firing is often self-recovering) |
| UID | `temporal-alert-092` |
| Severity | warning |
| Panel | Namespace Deletions Failed (2604) |
| `for` | 5m |
| `noDataState` | OK |

**Condition:**
```promql
sum by (namespace) (increase(reclaim_resources_namespace_delete_failure[15m])) > 0
```

**Why it's not in the Essential Set:** a single firing is frequently a false alarm that fixes itself. A namespace deletion gets three workflow attempts, and on Elasticsearch visibility the remaining-execution count comes from an index that lags behind the deletes themselves — so a healthy deletion can report the same count twice, trip the no-progress check, fail one attempt, and then be completed by its own retry. Both deletions observed failing on a test cluster recovered exactly that way. The alert is worth provisioning on clusters where namespaces are deleted regularly, but it needs the runbook's first check rather than an immediate response.

**What firing means.** A reclaim workflow run ended without deleting the namespace. Every run that ends writes either this counter or the success counter, never both. **Check `reclaim_resources_namespace_delete_success` for the same namespace first** — if it has since appeared, the deletion completed and no action is needed.

If no success follows, the deletion has stopped and nothing will restart it. The `DeleteNamespace` call returned success long before, so no client is told. The namespace is left renamed, marked deleted and partly emptied: it cannot serve traffic, cannot be recovered, and its remaining executions cannot be listed.

**The `namespace` label is the renamed namespace with hyphens replaced by underscores** — a deletion of `orders-prod` appears as `orders_prod_deleted_a3f91`.

**Playbook:** [Namespace Deletion — System Workflow Playbook](../../../playbooks/namespace-deletion.md#7-when-a-namespace-deletion-stops-making-progress)

**Why `persistence_errors` and not `persistence_error_with_type`.** Both record a timed-out cleanup delete: the SQL layer returns `serviceerror.Unavailable`, which is not treated as a context cancellation and is not in the no-op list, so it reaches the default branch and increments both. `persistence_errors` is the narrower counter and keeps the expression simple; use `persistence_error_with_type` on the dashboard when you want the error broken out by type.

**Companion signal, not alertable.** The quiet half of this failure — the watermark pinned so that **no** delete is attempted — shows as Cleanup Attempts falling to zero. An alert on that needs a guard for "this category has traffic at all", since a category with no work legitimately reports nothing. Read it on the dashboard rather than alerting on it.

**Runbook:** [91-task-row-cleanup-failing.md](./runbooks/91-task-row-cleanup-failing.md) — deliberately short; it routes to the playbook rather than restating it.

**Playbook:** [History Task Table Growth](../../../playbooks/history-task-table-growth.md)

---

## Section 8e — Dynamic Config

> **Dashboard panel:** Dynamic Config Load Failures by Pod (panel 3501)
> **Metric:** `dynamic_config_update_failure`
> **Component:** server

### Alert 96 — Dynamic Config File Failed to Load

| Field | Value |
|---|---|
| Status | Documented — **not in the Essential Set** (needs v1.31.0 or later and the file-based dynamic config client) |
| UID | `temporal-alert-096` |
| Severity | warning |
| Panel | Dynamic Config Load Failures by Pod (3501) |
| `for` | 0s |
| `noDataState` | OK |

**Condition:**
```promql
max by (instance) (max_over_time(dynamic_config_update_failure[10m])) > 0
```

**What firing means.** A pod failed to load the dynamic config file at least once in the last 10 minutes and keeps using the dynamic config values it loaded before. A broken file, such as one with a key written twice, sets the metric to `1` for only one poll of the file (`dynamicConfigClient.pollInterval`) and then back to `0` while the file is still broken, so the alert looks back 10 minutes and resolves on its own about 10 minutes later. A missing or unreadable file keeps the metric at `1` and the alert firing until the file is back. Measured on a test cluster (v1.32.3): one broken edit read `1` for one 30-second poll and `0` after; a deleted file read `1` on every poll.

**What it does not tell you.** Resolving does not mean the file loaded: check the pod log for `Updated dynamic config`. Warnings, such as an unregistered key or a value of the wrong type, never fire it. The one-poll spike can be missed when Prometheus scrapes less often than the pod polls the file. Before v1.31.0 and with a custom dynamic config client the metric does not exist; alert on the ERROR log line `Unable to update dynamic config.` there.

**Why it's not in the Essential Set:** the metric exists only from v1.31.0 and only with the file-based dynamic config client.

**Playbook:** [Production Dynamic Config — Baseline](../../../playbooks/production-baseline-dynamic-config.md#rec-alert-dynamic-config-load-failure)

---

## Section 9 — Shard Queue Health

> **Dashboard panels:** Immediate Queue Lag per Pod (panel 2109), Scheduled Queue Lag per Pod, DB Pool Refresh Failure Rate per Pod, Suspected Deadlocks per Pod (panel 2113), Task Scheduler Latency per Operation, Task Scheduler Throttled Rate per Operation
> **Metrics:** `shardinfo_immediate_queue_lag`, `shardinfo_scheduled_queue_lag`, `dd_current_suspected_deadlocks`, `task_latency_schedule`, `task_scheduler_throttled`
> **Component:** history

### Alert 34a — Immediate Queue Lag High

| Field | Value |
|---|---|
| Status | 📋 Planned |
| Severity | warning |
| Panel | Immediate Queue Lag per Pod (2109) |

**Condition:** p99 immediate queue lag exceeds 500K tasks on any `instance + task_category`. One pod's queue growing while others stay flat is an early stuck shard signal.

---

### Alert 34b — Immediate Queue Lag Critical

| Field | Value |
|---|---|
| Status | ✅ Implemented |
| UID | `temporal-alert-034b` |
| Severity | critical |
| Panel | 2109 |
| `for` | 15m |
| `noDataState` | NoData |

**Condition:** `histogram_quantile(0.99, sum by (instance, task_category, le) (rate(shardinfo_immediate_queue_lag_bucket{service_name="history"}[11m]))) > 3000000`

**Threshold:** p99 lag > 3,000,000 tasks

A shard on a history pod is stuck — tasks are queuing but not being processed. Workers may report workflows created but no tasks dispatched.

**Runbook:** [34b-immediate-queue-lag-critical.md](./runbooks/34b-immediate-queue-lag-critical.md)

---

### Alert 34c — Scheduled Queue Lag High

| Field | Value |
|---|---|
| Status | 📋 Planned |
| Severity | warning |
| Panel | Scheduled Queue Lag per Pod |

**Condition:** p99 scheduled queue lag exceeds 10 minutes on any `instance + task_category`.

---

### Alert 34d — Scheduled Queue Lag Critical

| Field | Value |
|---|---|
| Status | 📋 Planned |
| Severity | critical |
| Panel | Scheduled Queue Lag per Pod |

**Condition:** p99 scheduled queue lag exceeds 30 minutes on any `instance + task_category`.

---

### Alert 34e — DB Pool Refresh Failure Elevated

| Field | Value |
|---|---|
| Status | 📋 Planned |
| Severity | critical |
| Panel | DB Pool Refresh Failure Rate per Pod |

**Condition:** Any DB pool refresh failures detected. Earliest signal for DB-caused stuck shards — fires before queue lag builds. SQL backends only.

---

### Alert 34f — Shard Deadlock Detected

| Field | Value |
|---|---|
| Status | ✅ Implemented |
| UID | `temporal-alert-034f` |
| Severity | critical |
| Panel | 2113 |
| `for` | 1m |
| `noDataState` | OK |

**Condition:** `sum by (instance) (dd_current_suspected_deadlocks{service_name="history"}) > 0`

The deadlock detector has reported at least one unresolved suspected deadlock on a history pod. A shard's `rwLock` or `ioSemaphore` ping timed out — the lock is currently held and blocking all operations on the affected shard(s). `noDataState: OK` — the metric is event-driven and does not emit baseline zero.

**Runbook:** [34f-shard-deadlock-detected.md](./runbooks/34f-shard-deadlock-detected.md)

---

### Alert 34g — Task Scheduler Latency High

| Field | Value |
|---|---|
| Status | 📋 Planned |
| Severity | warning |
| Panel | Task Scheduler Latency per Operation |

**Condition:** p99 `task_latency_schedule` > 500ms sustained 5m. The host-level executor pool is starting to saturate. Most commonly caused by a namespace doing bulk operations (mass terminations, deletions) that consume all `history.transferProcessorSchedulerWorkerCount` goroutines (default 512).

> Not in Essential Set: user impact surfaces first through service error rate or SDK schedule-to-start latency; remediation requires specific operational knowledge of `transferProcessorSchedulerWorkerCount`.

---

### Alert 34h — Task Scheduler Latency Critical

| Field | Value |
|---|---|
| Status | 📋 Planned |
| Severity | critical |
| Panel | Task Scheduler Latency per Operation |

**Condition:** p99 `task_latency_schedule` > 2s sustained 5m. The executor pool is severely saturated; workflow progress is actively delayed across all namespaces sharing the pod.

---

### Alert 34i — Task Scheduler Throttled

| Field | Value |
|---|---|
| Status | 📋 Planned |
| Severity | warning |
| Panel | Task Scheduler Throttled Rate per Operation |

**Condition:** Any sustained non-zero `task_scheduler_throttled` rate. Tasks are being hard-rejected by the scheduler rather than queued, confirming the pool is at capacity. Use alongside 34g/34h: throttled rising with latency rising = structural saturation, not a burst.

---

### Alert 34j — Shard IO Semaphore Deadlock Approaching

| Field | Value |
|---|---|
| Status | ✅ Implemented |
| Severity | warning |
| UID | `temporal-alert-034j` |
| Panel | Shard IO Deadlock Check Latency (6), Shard IO Concurrency Dashboard (`temporal-shard-io-v1`) |
| `for` | 5m |

**Condition:** `histogram_quantile(0.99, sum(rate(dd_shard_io_semaphore_latency_bucket{service_name="history"}[5m])) by (instance, le)) > 20`

The deadlock detector's shard IO semaphore health ping p99 latency exceeds 20 seconds on any history pod. This metric is emitted only by the deadlock detector, not by normal write traffic — elevated values mean contention is severe enough to starve the background health check.

The deadlock detector timeout for this ping is **40 seconds** (10s DB operation timeout + 30s grace period, from `service/history/shard/context_impl.go`). If the ping cannot acquire the semaphore within 40s, the shard is declared a suspected deadlock and alert 34f fires — requiring an immediate pod restart. This alert fires at 20s to allow intervention before that threshold is reached.

`noDataState: OK` — the metric emits only under contention. Absence of data is the healthy state.

**Relationship to alert 34f:** 34j is the pre-fire warning; 34f is the fire. Seeing 34j trending toward 40s means 34f is imminent without remediation.

**Runbook:** [34j-shard-io-semaphore-deadlock-approaching.md](./runbooks/34j-shard-io-semaphore-deadlock-approaching.md)

---

## Section 10 — History Timer Task Info

> **Dashboard panels:** Timer Task Processing Latency, Timer Task Scheduling Latency (panel 325), Total Timer Tasks Errors
> **Metrics:** `timer_processing_latency`, `shardinfo_scheduled_queue_lag`, `timer_task_errors`
> **Component:** history

### Alert 35 — Timer Task Processing Latency High

| Field | Value |
|---|---|
| Status | 📋 Planned |
| Severity | warning |
| Panel | Timer Task Processing Latency |

**Condition:** p99 timer processing latency exceeds 300ms.

---

### Alert 36 — Timer Task Processing Latency Critical

| Field | Value |
|---|---|
| Status | 📋 Planned |
| Severity | critical |
| Panel | Timer Task Processing Latency |

**Condition:** p99 timer processing latency exceeds 2s.

---

### Alert 37 — Timer Task Scheduling Lag High

| Field | Value |
|---|---|
| Status | 📋 Planned |
| Severity | warning |
| Panel | Timer Task Scheduling Latency (325) |

**Condition:** `histogram_quantile(0.99, sum by (task_category, le) (rate(shardinfo_scheduled_queue_lag_bucket{task_category="timer",service_name="history"}[11m]))) > 700`

Early warning below alert 38's page threshold. Note this metric has a structural floor of several hundred seconds even on an idle cluster and saturates at 1000s, so the usable band is narrow — set the threshold from your own quiet-cluster reading, not from this number.

---

### Alert 38 — Timer Task Scheduling Lag Critical

| Field | Value |
|---|---|
| Status | ✅ Implemented |
| UID | `temporal-alert-038` |
| Severity | critical |
| Panel | 325 |
| `for` | 15m |
| `noDataState` | NoData |

**Condition:** `histogram_quantile(0.99, sum by (task_category, le) (rate(shardinfo_scheduled_queue_lag_bucket{task_category="timer",service_name="history"}[11m]))) > 900`

**Threshold:** p99 gap > 900s (15 min)

The timer queue's ack level is more than 15 minutes behind its read position. The ack level is held by the oldest timer task that has not completed, so a single stuck task raises this on its own — it does not by itself mean a large backlog. What it does mean is that no timer rows at or above that position are being deleted, for every namespace on the affected shards.

Two properties shape the threshold. The metric has a floor equal to the queue's poll interval — when a scheduled queue finds nothing due within `history.timerProcessorMaxPollInterval` it advances its read position to the end of that window, so an idle cluster reports roughly that interval (measured: ~255–300s at the 5-minute default, p99 reading 494.6s) — and it saturates at 1000s, the top histogram bucket. 900s sits between the two **at the default poll interval only**.

> **Raise this threshold if you raise `timerProcessorMaxPollInterval`.** At 15 minutes the idle floor is around 900s and this alert fires permanently while healthy. Between the floor and the 1000s ceiling the Seconds histogram offers one boundary (500s), so this alert establishes *that* the queue is behind, never *how far*.

**Runbook:** [38-timer-scheduling-lag-critical.md](./runbooks/38-timer-scheduling-lag-critical.md)

---

### Alert 39 — Timer Task Errors Elevated

| Field | Value |
|---|---|
| Status | 📋 Planned |
| Severity | warning |
| Panel | Total Timer Tasks Errors |

**Condition:** Sustained timer task error rate above zero.

---

## Section 11 — Workflow Stats

> **Dashboard panels:** Workflow Limit Exceeded, Blob Size Errors
> **Metrics:** `workflow_too_many_pending_*`, `blob_size_exceeded_count`
> **Component:** history

### Alert 40 — Workflow Execution Limit Exceeded

| Field | Value |
|---|---|
| Status | 📋 Planned |
| Severity | warning |
| Panel | Workflow Limit Exceeded |

**Condition:** Any workflow tasks failing due to pending activity, child workflow, or cancel request limits.

---

### Alert 41 — Blob Size Limit Exceeded

| Field | Value |
|---|---|
| Status | 📋 Planned |
| Severity | warning |
| Panel | Blob Size Errors |

**Condition:** Any requests failing due to blob size limits — indicates SDK payloads too large.

---

## Section 12 — Workflow History, State and Payload Sizes

> **Dashboard panels:** Workflow History Size, Workflow History Event Count, Mutable State Size
> **Metrics:** `workflow_completed_latency`, `history_size`, `history_count`, `mutable_state_size`
> **Component:** history

### Alert 42 — Workflow History Size Warning

| Field | Value |
|---|---|
| Status | 📋 Planned |
| Severity | warning |
| Panel | Workflow History Size |

**Condition:** p99 history size exceeds 4MB for any namespace.

---

### Alert 43 — Workflow History Size Critical

| Field | Value |
|---|---|
| Status | 📋 Planned |
| Severity | critical |
| Panel | Workflow History Size |

**Condition:** p99 history size exceeds 30MB for any namespace.

---

### Alert 44 — Workflow History Event Count Warning

| Field | Value |
|---|---|
| Status | 📋 Planned |
| Severity | warning |
| Panel | Workflow History Event Count |

**Condition:** p99 event count exceeds 4,096 for any namespace.

---

### Alert 45 — Workflow History Event Count Critical

| Field | Value |
|---|---|
| Status | 📋 Planned |
| Severity | critical |
| Panel | Workflow History Event Count |

**Condition:** p99 event count exceeds 30,720 for any namespace.

---

### Alert 46 — Mutable State Size Warning

| Field | Value |
|---|---|
| Status | 📋 Planned |
| Severity | warning |
| Panel | Mutable State Size |

**Condition:** p99 mutable state size exceeds 2MB for any namespace.

---

### Alert 47 — Mutable State Size Critical

| Field | Value |
|---|---|
| Status | 📋 Planned |
| Severity | critical |
| Panel | Mutable State Size |

**Condition:** p99 mutable state size exceeds 10MB for any namespace.

---

### Alert 75 — ReadHistoryBranch Latency High

| Field | Value |
|---|---|
| Status | 📋 Planned |
| Severity | warning |
| Panel | Persistence Latencies (71) |

**Condition:**
```promql
histogram_quantile(0.99, sum by (le) (
  rate(persistence_latency_bucket{operation="ReadHistoryBranch"}[5m])
)) > 5
```

**Threshold:** p99 > 5s

`ReadHistoryBranch` is called in the hot path of every workflow task dispatch — `RecordWorkflowTaskStarted` must read and bundle history events into the poll response before returning to the SDK worker. The context deadline on that call is **10 seconds** (1 second for sync-matched tasks). At 5s p99, dispatch is at risk; above ~8s, timeouts are near-certain under normal load variance.

Alert 12 covers `ReadHistoryBranch` as part of a broad multi-operation persistence rule at 1s — too low a threshold to be operation-specific and too generic to trigger dispatch-focused response. This alert is operation-specific and fires at the threshold where WFT dispatch degradation is imminent.

**Dispatch impact:** When `ReadHistoryBranch` exceeds the context deadline, `context.Canceled` is returned to the matching service, which falls into the default error case in the poll loop and retries indefinitely. Tasks appear stuck at `WorkflowTaskScheduled` with no forward progress until DB pressure eases or matching is restarted.

**Cross-reference:** Check alert 77 (Sticky Task Queue Eviction Rate High) — if sticky eviction is also elevated, slow workers are forcing full history reads on every dispatch, compounding DB load. Check alert 12 (Persistence Latency Critical) to see if pressure is broad across operations or isolated to reads.

---

## Section 13 — Matching Task Queue Info

> **Dashboard panels:** Approximate Backlog Age by Partition (Task Queue Partitions dashboard) for alert 88. Sync Throttle Count was removed from the overview dashboard (v2.9.0) — `sync_throttle_count` is classic-matcher only and not emitted on the default priority matcher (v1.31.0+).
> **Metrics:** `approximate_backlog_age_seconds`, `sync_throttle_count` (classic matcher only)
> **Component:** matching

### Alert 74 — Matching Partition Sync Throttle Active

| Field | Value |
|---|---|
| Status | Documented — **not in the Essential Set** (classic-matcher only) |
| UID | `temporal-alert-074` |
| Severity | critical |
| Panel | none (Sync Throttle Count removed in overview dashboard v2.9.0) |
| `for` | 1m |
| `noDataState` | NoData |

**Condition:** `sum by (namespace, task_type) (rate(sync_throttle_count{service_name="matching",namespace!="_unknown_"}[5m])) > 0`

**Why it's not in the Essential Set:** `sync_throttle_count` is emitted only by the classic `TaskMatcher`. On server v1.31.0+ the priority matcher is the default (`matching.useNewMatcher`, on by default since v1.31.0) and does not emit this metric, so the alert can never fire there. It is relevant only on pre-v1.31.0 clusters or where `matching.useNewMatcher=false` is set explicitly. Because it can't fire on a default modern cluster, it was removed from the provisioning YAML and has no dedicated runbook — it remains documented here for classic-matcher deployments.

The matching sync dispatch limit is being hit for a namespace and task type. There is no dashboard panel (removed in v2.9.0) — query `sum by (namespace, task_type) (rate(sync_throttle_count{service_name="matching"}[5m]))` directly in Prometheus to confirm which namespace/task type is affected. Triage: if alert 57 (All Pollers Disconnected) is also firing, fix worker provisioning first; if pollers are healthy, the bottleneck is partition count — increase `matching.numTaskqueueWritePartitions` and `matching.numTaskqueueReadPartitions` for the affected task queue (the per-partition dispatch limit is 1,000 tasks/s by default).

---

### Alert 88 — Task Queue Partition Backlog Not Draining

| Field | Value |
|---|---|
| Status | Documented — **not in the Essential Set** (opt-in metric + workload-specific threshold) |
| UID | `temporal-alert-088` |
| Severity | warning |
| Panel | Approximate Backlog Age by Partition ([Task Queue Partitions dashboard](../../../observability/dashboards/server/task-queue-partitions-readme.md)) |
| `for` | 10m |
| `noDataState` | OK |

**Condition:** `max by (namespace, taskqueue, task_type, partition) (approximate_backlog_age_seconds{service_name="matching", namespace="<your-namespace>", taskqueue="<your-task-queue>"}) > 300`

**Why it's not in the Essential Set:** two reasons. (1) The threshold is **workload-specific** — a low-latency queue wants a few seconds, a batch queue tolerates minutes; there is no universal number. (2) `approximate_backlog_age_seconds` only emits when `metrics.breakdownByPartition` and `metrics.breakdownByTaskQueue` are enabled, which is opt-in per task queue (for cardinality). So it can't be a cluster-wide alert — scope it to the specific queue(s) you have instrumented and tune the threshold to each.

A partition's oldest backlog task has stayed older than the threshold for the whole `for` window and isn't draining. The most common cause is a `Write > Read` misconfiguration — a partition beyond the read count that receives tasks but has no worker polling it — but it fires for any non-draining backlog. **Triage:** compare `matching.numTaskqueueReadPartitions` vs `matching.numTaskqueueWritePartitions` for the queue (including per-namespace / per-task-queue overrides); if write is higher than read, raise read to ≥ write. Otherwise it's a drain problem — add worker capacity (pollers / activity slots), or clear a rate limit on the drain path. See the [Changing Task Queue Partitions playbook](../../../playbooks/change-task-queue-partitions.md#detecting-and-fixing-an-existing-write--read-misconfiguration). This catches the stall while the partition is still loaded; once an idle partition unloads (`matching.maxTaskQueueIdleTime`, 5 min) its series goes absent, which is why `noDataState` is `OK` — so a quiet queue does not page.

> **Alerts not planned for this section:** Async Match Latency high/critical — schedule-to-start alerts (48/49 in Section 14) already cover the end-user impact. Task Write Throttle Count — typically indicates worker shortage rather than partition count, redundant with Section 14. Sync Match Latency — most useful as a comparative signal alongside async match, not as a standalone alert.

---

## Section 14 — SDK Workers Info

> **Dashboard panels:** Schedule to Start Latencies, Approximate Task Backlog, Tasks Persisted to DB, Activity Timeout panels, Workflow Task StartToClose Timeouts
> **Metrics:** `schedule_to_start_latency`, `approximate_backlog_count`, `task_requests`, `*_timeout`
> **Component:** matching / history

### Alert 48 — Schedule to Start Latency High

| Field | Value |
|---|---|
| Status | 📋 Planned |
| Severity | warning |
| Panel | Schedule to Start Latencies |

**Condition:** p99 schedule-to-start latency exceeds 200ms — primary signal for insufficient workers.

---

### Alert 49 — Schedule to Start Latency Critical

| Field | Value |
|---|---|
| Status | 📋 Planned |
| Severity | critical |
| Panel | Schedule to Start Latencies |

**Condition:** p99 schedule-to-start latency exceeds 1s.

---

### Alert 50 — Task Backlog Growing

| Field | Value |
|---|---|
| Status | 📋 Planned |
| Severity | warning |
| Panel | Approximate Task Backlog |

**Condition:** Task backlog exceeds 1,000 tasks for any namespace + task type.

**Needs the task queue metric labels.** The backlog is reported only where `metrics.breakdownByTaskQueue` and `metrics.breakdownByPartition` are both on, and the [production baseline](../../../playbooks/production-baseline-dynamic-config.md#44-metric-labels) turns both off. Where they are off, this alert can never fire. After changing either one, the backlog reads wrong until every matching pod has restarted.

---

### Alert 51 — Task Backlog Critical

| Field | Value |
|---|---|
| Status | 📋 Planned |
| Severity | critical |
| Panel | Approximate Task Backlog |

**Condition:** Task backlog exceeds 2,000 tasks.

**Needs the task queue metric labels.** The backlog is reported only where `metrics.breakdownByTaskQueue` and `metrics.breakdownByPartition` are both on, and the [production baseline](../../../playbooks/production-baseline-dynamic-config.md#44-metric-labels) turns both off. Where they are off, this alert can never fire. After changing either one, the backlog reads wrong until every matching pod has restarted.

---

### Alert 52 — Tasks Persisted Rate High

| Field | Value |
|---|---|
| Status | 📋 Planned |
| Severity | warning |
| Panel | Tasks Persisted to DB |

**Condition:** `CreateTasks` rate exceeds 1,000 req/s — sustained increase indicates workers not keeping up.

---

### Alert 53 — Activity ScheduleToStart Timeout

| Field | Value |
|---|---|
| Status | 📋 Planned |
| Severity | warning |
| Panel | Activity ScheduleToStart Timeout |

**Condition:** Any sustained activity schedule-to-start timeouts — workers not polling fast enough.

---

### Alert 54 — Activity StartToClose Timeout

| Field | Value |
|---|---|
| Status | 📋 Planned |
| Severity | warning |
| Panel | Activity StartToClose Timeout (Final Attempt) |

**Condition:** Any sustained activity start-to-close timeouts.

---

### Alert 55 — Activity Heartbeat Timeouts

| Field | Value |
|---|---|
| Status | Documented — **not in the Essential Set** (needs server v1.29.0 or later) |
| UID | `temporal-alert-055` |
| Severity | warning |
| Panel | Activity Heartbeat Timeout (Every Attempt) (3101) |
| `for` | 10m |
| `noDataState` | OK |

**Condition:**
```promql
sum by (namespace) (rate(activity_task_timeout{timeout_type="Heartbeat"}[5m])) > 0
```

**What firing means.** Activity attempts in the namespace have timed out on their heartbeat timeout for at least 10 minutes, with no gap of 5 minutes or more between heartbeat timeouts. The count includes every timed-out attempt, also the ones the server retries, so it fires while workflows still look healthy. A single SDK worker crash makes a short burst, one heartbeat timeout per activity it was running, and usually does not keep the alert firing; heartbeat timeouts that go on for 10 minutes mean heartbeats keep arriving late. Built on `activity_task_timeout` rather than `heartbeat_timeout`, because `heartbeat_timeout` counts only timeouts that end the activity and stays at zero while every timeout is retried (measured: 5,493 retried heartbeat timeouts in 12 minutes, `heartbeat_timeout` at 0).

**What it does not tell you.** Where the heartbeats were delayed, which the [Activity Heartbeat Timeouts playbook](../../../playbooks/activity-heartbeat-timeouts.md) finds in its section 5. It sums over all activity types in the namespace, and activities with no heartbeat timeout are never counted.

**Why it's not in the Essential Set:** servers older than v1.29.0 do not emit the metric, and the alert applies only to namespaces whose activities heartbeat.

---

### Alert 56 — Workflow Task Timeout (Sticky)

| Field | Value |
|---|---|
| Status | 📋 Planned |
| Severity | warning |
| Panel | Workflow Task StartToClose Timeouts |

**Condition:** Any sustained workflow task timeouts on sticky task queues.

---

### Alert 76 — Workflow Task ScheduleToStart Timeout

| Field | Value |
|---|---|
| Status | 📋 Planned |
| Severity | warning |
| Panel | Schedule to Start Latencies |

**Condition:**
```promql
sum by (namespace, task_type) (
  rate(schedule_to_start_timeout{task_type="workflow"}[5m])
) > 0
```

Any sustained `schedule_to_start_timeout` on workflow tasks. This fires when a task expires in the matching service before any worker polled for it — the task was successfully scheduled and delivered to matching, but no poller arrived within the `ScheduleToStartTimeout` window.

This is a lagging indicator: by the time it fires, tasks have already been waiting longer than the configured timeout and have been rescheduled. It confirms user-visible impact — workflows that appeared stuck have already missed at least one dispatch opportunity.

**Triage path:** Cross-check alert 75 (ReadHistoryBranch Latency High) and alert 77 (Sticky Eviction Rate High). If 75 is also firing, the cause is DB pressure stalling `RecordWorkflowTaskStarted` in the matching poll loop — tasks are in matching but cannot be delivered. If 57 (All Pollers Disconnected) is firing, workers are absent. If neither, investigate worker throughput and task queue partitioning.

---

### Alert 77 — Sticky Task Queue Not Being Used

| Field | Value |
|---|---|
| Status | 📋 Planned |
| Severity | warning |
| Panel | Workflow Task Sticky Completion Rate |

**Condition:**
```promql
rate(complete_workflow_task_sticky_disabled_count[5m])
/
(
  rate(complete_workflow_task_sticky_disabled_count[5m])
  + rate(complete_workflow_task_sticky_enabled_count[5m])
) > 0.5
```

More than 50% of workflow task completions have `StickyAttributes` absent — workers are not setting or maintaining a sticky task queue. These metrics are emitted in `RespondWorkflowTaskCompleted` based on whether the SDK worker included `StickyAttributes` in its response: `sticky_enabled` means the worker registered a sticky queue for the next WFT; `sticky_disabled` means it did not.

**Important:** this is not a direct server-side eviction counter. The actual sticky→non-sticky fallback — where matching returns `StickyWorkerUnavailable` because the worker hasn't polled within the 10-second window and history retries on the normal queue — has no dedicated metric. `complete_workflow_task_sticky_disabled_count` rising is an indirect signal that sticky is not in use, which has the same DB impact: each WFT dispatched on the normal queue triggers a full `ReadHistoryBranch` read (all events from the start of the workflow) rather than the partial read a sticky dispatch would produce (events since the last completed WFT only).

**DB impact:** For long-running workflows, the difference between sticky (partial read, typically tens of events) and non-sticky (full read, potentially thousands of events) is orders of magnitude in DB rows read per dispatch. Sustained non-sticky dispatch at scale drives `ReadHistoryBranch` latency up, which can push `RecordWorkflowTaskStarted` past its 10s deadline and cause tasks to get stuck at `WorkflowTaskScheduled`.

**This is a leading indicator for alert 75.** Causes include: SDK not configured for sticky execution, workers too slow to poll within the 10-second window, or recent worker restarts that cleared sticky state. Fixing worker throughput or ensuring sticky is enabled in the SDK resolves the DB pressure.

---

## Section 15 — Pollers

> **Dashboard panel:** Total Concurrent Pollers (panel 162)
> **Metric:** `service_pending_requests`
> **Component:** frontend

### Alert 57 — All Pollers Disconnected

| Field | Value |
|---|---|
| Status | ✅ Implemented |
| UID | `temporal-alert-057` |
| Severity | critical |
| Panel | 162 |
| `for` | 1m |
| `noDataState` | NoData |

**Condition:** `sum by (namespace) (service_pending_requests{service_name="frontend",namespace!="_unknown_",operation=~"PollWorkflowTaskQueue|PollActivityTaskQueue"}) < 1`

No workers are actively polling for workflow or activity tasks in a namespace. Workflows stall at every task boundary. Queued tasks are persisted to the database by the matching service, adding DB pressure while pollers are absent.

**Runbook:** [57-all-pollers-disconnected.md](./runbooks/57-all-pollers-disconnected.md)

---

### Alert 58 — Pollers Approaching Concurrent Limit

| Field | Value |
|---|---|
| Status | 📋 Planned |
| Severity | warning |
| Panel | Total Concurrent Pollers (162) |

**Condition:** Concurrent pollers approaching `frontend.namespaceCount` limit (default 1,200/instance) — will trigger `ConcurrentLimit` throttling.

---

## Section 16 — Visibility

> **Dashboard panels:** Visibility Availability, Visibility Latencies per Operation, Visibility Task End-to-End Latencies, Visibility Write Error Rate per Store (panel 2118), Visibility Write Latency per Store (panel 2119)
> **Metrics:** `visibility_persistence_requests`, `visibility_persistence_latency`, `visibility_persistence_errors`
> **Component:** history

### Alert 59 — Visibility Availability Degraded

| Field | Value |
|---|---|
| Status | 📋 Planned |
| Severity | warning |
| Panel | Visibility Availability |

**Condition:** Visibility success rate drops below 99%.

---

### Alert 60 — Visibility Availability Critical

| Field | Value |
|---|---|
| Status | 📋 Planned |
| Severity | critical |
| Panel | Visibility Availability |

**Condition:** Visibility success rate drops below 95%.

---

### Alert 61 — Visibility Latency High

| Field | Value |
|---|---|
| Status | 📋 Planned |
| Severity | warning |
| Panel | Visibility Latencies per Operation |

**Condition:** p99 visibility latency exceeds 3s.

---

### Alert 62 — Visibility Latency Critical

| Field | Value |
|---|---|
| Status | 📋 Planned |
| Severity | critical |
| Panel | Visibility Latencies per Operation |

**Condition:** p99 visibility latency exceeds 5s.

---

### Alert 63 — Visibility End-to-End Latency High

| Field | Value |
|---|---|
| Status | 📋 Planned |
| Severity | warning |
| Panel | Visibility Task End-to-End Latencies |

**Condition:** End-to-end visibility task latency exceeds 3s — workflow state changes taking too long to appear in search.

---

### Alert 59a — Visibility Store Write Errors (Warning)

| Field | Value |
|---|---|
| Status | ✅ Implemented |
| UID | `temporal-alert-059a` |
| Severity | warning |
| Panel | 2118 |
| `for` | 2m |
| `noDataState` | OK |

**Condition:** `sum(rate(visibility_persistence_errors{service_name="history"}[5m])) by (visibility_index_name) > 0.1`

**Threshold:** > 0.1 errors/s

A visibility store is returning write errors at a low rate. Workflows are unaffected and keep running. Each failing visibility task is retried, and after `history.TaskDLQUnexpectedErrorAttempts` failed attempts (default 70, about an hour) it goes to the history task DLQ, where Alert 83 fires. Applies to any visibility store, with one store or two (dual visibility). `noDataState: OK`: the metric is only emitted when errors occur, so no data is healthy.

**Runbook:** [59a-visibility-store-write-errors.md](./runbooks/59a-visibility-store-write-errors.md)

---

### Alert 59b — Visibility Store Write Errors (Critical)

| Field | Value |
|---|---|
| Status | ✅ Implemented |
| UID | `temporal-alert-059b` |
| Severity | critical |
| Panel | 2118 |
| `for` | 1m |
| `noDataState` | OK |

**Condition:** `sum(rate(visibility_persistence_errors{service_name="history"}[5m])) by (visibility_index_name) > 1`

**Threshold:** > 1 error/s

Visibility store write error rate has exceeded 1 req/s — the store is effectively unavailable for writes. If `visibility_index_name = temporal_visibility` (primary), workflow list/describe/count operations will fail immediately. If secondary, workflow list still works but data is diverging.

**Runbook:** [59a-visibility-store-write-errors.md](./runbooks/59a-visibility-store-write-errors.md)

---

### Alert 59c — Visibility Store Write Latency High

| Field | Value |
|---|---|
| Status | ✅ Implemented |
| UID | `temporal-alert-059c` |
| Severity | warning |
| Panel | 2119 |
| `for` | 5m |
| `noDataState` | OK |

**Condition:** `histogram_quantile(0.99, sum(rate(visibility_persistence_latency_bucket{service_name="history"}[5m])) by (visibility_index_name, le)) > 3`

**Threshold:** p99 > 3s

p99 write latency to a visibility store has exceeded 3s. May indicate recovery from an outage (draining backlog), disk/IO pressure, or approaching connection pool exhaustion. Latency divergence between the two stores indicates one is under pressure while the other is healthy.

**Runbook:** [59a-visibility-store-write-errors.md](./runbooks/59a-visibility-store-write-errors.md)

---

## Section 18 — Cluster Replication

> **Dashboard panels:** Stream Health, Replication Latencies, Replication DLQ Non-Empty and Enqueue Failures, Replication Task Throughput, Replication Streams Received from Each Remote Cluster
> **Metrics:** `replication_stream_stuck`, `replication_latency`, `replication_dlq_non_empty`, `replication_dlq_enqueue_failures`, `replication_tasks_send`
> **Component:** history
> **Note:** Replication alerts are only meaningful on multi-cluster active-standby deployments.

### Alert 64 — Replication Stream Stuck

| Field | Value |
|---|---|
| Status | 📋 Planned |
| Severity | critical |
| Panel | Stream Health |

**Condition:** `replication_stream_stuck` is non-zero sustained — replication has completely stalled.

---

### Alert 65 — Replication Stream Errors

| Field | Value |
|---|---|
| Status | 📋 Planned |
| Severity | warning |
| Panel | Stream Health |

**Condition:** Sustained replication stream errors above zero.

---

### Alert 66 — Replication Stream Panic

| Field | Value |
|---|---|
| Status | 📋 Planned |
| Severity | critical |
| Panel | Stream Health |

**Condition:** Any replication stream panics.

---

### Alert 67 — Replication Latency High

| Field | Value |
|---|---|
| Status | 📋 Planned |
| Severity | warning |
| Panel | Replication Latencies |

**Condition:** p99 end-to-end replication latency exceeds 2s.

---

### Alert 68 — Replication Latency Critical

| Field | Value |
|---|---|
| Status | 📋 Planned |
| Severity | critical |
| Panel | Replication Latencies |

**Condition:** p99 end-to-end replication latency exceeds 4s.

---

### Alert 69 — Replication DLQ Non-Empty

| Field | Value |
|---|---|
| Status | 📋 Planned |
| Severity | critical |
| Panel | Replication DLQ Non-Empty and Enqueue Failures (2005) |

**Condition:** `sum(increase(replication_dlq_non_empty[11m])) > 0` — a replication task has failed all its apply attempts (`history.ReplicationTaskProcessorErrorRetryMaxAttempts`, default 80) and is parked in the replication DLQ. **Not** Cassandra only; applies to every persistence backend.

> **Respecify before building.** The condition recorded here until 2026-10-01 was "`replication_dlq_non_empty` is non-zero", which cannot work: the metric is a counter incremented once per periodic check that finds a non-empty DLQ, so a raw non-zero test fires forever after the first ever occurrence and never clears. It has to be an `increase` or `rate` over a window of at least 11 minutes, because the check runs on a 5-minute interval with full jitter. Decide the `for` duration against that cadence too — anything under ~15m risks firing on a single observation.

---

### Alert 70 — Replication DLQ Enqueue Failures

| Field | Value |
|---|---|
| Status | 📋 Planned |
| Severity | critical |
| Panel | Replication DLQ Non-Empty and Enqueue Failures (2005) |

**Condition:** `sum(rate(replication_dlq_enqueue_failed[5m])) > 0` — a replication task failed all its apply attempts **and** could not be written to the replication DLQ, so it is not preserved for inspection at all. More severe than alert 69. **Not** Cassandra only.

> **Respecify before building.** This alert was recorded against `replication_dlq_failed`, which has never existed in server source — it could never have fired. The real metric is `replication_dlq_enqueue_failed`. Note the DLQ write is retried indefinitely, so the rate climbs steeply while the condition lasts; a short `for` is appropriate here, unlike alert 69.

---

### Alert 71 — Replication Tasks Failing

| Field | Value |
|---|---|
| Status | 📋 Planned |
| Severity | warning |
| Panel | Replication Task Throughput |

**Condition:** Sustained replication task failure rate above zero.

### Alert 93 — Replication Stream Status Messages Stopped

| Field | Value |
|---|---|
| Status | Documented — **not in the Essential Set** (applies only to clusters with a remote cluster connected) |
| UID | `temporal-alert-093` |
| Severity | warning |
| Panel | Replication Streams Received from Each Remote Cluster (3202) |
| `for` | 10m |
| `noDataState` | OK |

**Condition:**
```promql
sum by (to_cluster) (rate(replication_tasks_send{operation="SyncWatermark"}[5m])) < 0.01
```

**What firing means.** Every replication stream a cluster receives sends a status message back about every second, whether or not anything is replicated, so the rate for a connected remote cluster is never zero. Zero for 10 minutes means this cluster is not receiving from that remote cluster, most often because it is down or unreachable. While that lasts this cluster cannot deliver to it either, so it keeps every replication task the remote cluster has not acknowledged and its replication task table grows. The `to_cluster` label is the remote cluster's initial failover version, not its name. Measured on a two-cluster test bed (v1.31.0): the rate was one per shard per second while connected and read zero once the remote cluster was stopped, and the active cluster's replication task rows grew for as long as it was down.

**What it does not tell you.** A single shard's stream stopping does not bring the sum to zero (alert 64 covers a stuck stream). If a history service instance restarts while the remote cluster is unreachable, its series is not recreated and the alert can go quiet although the stream is still down.

**Why it's not in the Essential Set:** only multi-cluster deployments have the series; a single cluster never fires it.

---

## Section 19 — Authorization

> **Dashboard panels:** Authorization System Failures, Unauthorized Requests
> **Metrics:** `authorization_failure`, `unauthorized_request`
> **Component:** frontend

### Alert 72 — Authorization System Failure

| Field | Value |
|---|---|
| Status | 📋 Planned |
| Severity | critical |
| Panel | Authorization System Failures |

**Condition:** Any auth system failures — auth plugin broken; all requests may start failing if auth is enforced.

---

### Alert 73 — Unauthorized Request Spike

| Field | Value |
|---|---|
| Status | 📋 Planned |
| Severity | warning |
| Panel | Unauthorized Requests |

**Condition:** Sustained spike in unauthorized requests — may indicate misconfigured permissions or credential issues.

---

## Section 20 — Namespace Failover: Graceful Handover

> **File:** [`temporal-failover-alerts.yaml`](./temporal-failover-alerts.yaml) — drop this in addition to `temporal-server-alerts.yaml` if you run multi-cluster replication. Single-cluster deployments can skip it entirely.
> **Dashboard:** [Temporal DR — Graceful Handover](../../dashboards/server/namespace-failover-graceful-handover.json) (`namespace-failover-graceful-handover.json`)
> **Playbook:** [namespace-failover-graceful-handover.md](../../../playbooks/namespace-failover-graceful-handover.md)
> **Metrics:** `replication_stream_stuck`, `replication_dlq_enqueue_failed`, `replication_tasks_recv_backlog`, `handover_ready_shard_count`, `client_redirection_errors`, `task_errors_version_mismatch`, `workflow_task_schedule_to_start_latency`
> **Component:** history, frontend
> **Note:** Only meaningful on multi-cluster deployments. All alerts scope to a specific `$standby_cluster` and `$active_cluster` label pair.

### Alert FAILOVER-PRE-01 — Replication Stream Stuck (Pre-Handover)

| Field | Value |
|---|---|
| Status | ✅ Implemented |
| UID | `temporal-alert-failover-pre-01` |
| Severity | critical |
| `for` | 2m |
| `noDataState` | NoData |

**Condition:** `sum(rate(replication_stream_stuck{}[5m])) > 0`

**Dashboard panel:** [Stream Stuck](../../../observability/dashboards/server/namespace-failover-graceful-handover-readme.md#panel-stream-stuck-stat) (Row 1 — Pre-Flight)

**Playbook:** [section 1.2 — Is the replication stream between clusters healthy?](../../../playbooks/namespace-failover-graceful-handover.md#12-is-the-replication-stream-between-clusters-healthy)

---

### Alert FAILOVER-PRE-02 — Replication DLQ Enqueue Failing

| Field | Value |
|---|---|
| Status | ✅ Implemented |
| UID | `temporal-alert-failover-pre-02` |
| Severity | critical |
| `for` | 2m |
| `noDataState` | NoData |

**Condition:** `sum(rate(replication_dlq_enqueue_failed{}[5m])) > 0`

**Dashboard panel:** [DLQ Enqueue Failed](../../../observability/dashboards/server/namespace-failover-graceful-handover-readme.md#panel-dlq-enqueue-failed-stat) (Row 1 — Pre-Flight)

**Playbook:** [section 1.2 — Is the replication stream between clusters healthy?](../../../playbooks/namespace-failover-graceful-handover.md#12-is-the-replication-stream-between-clusters-healthy)

---

### Alert FAILOVER-PRE-03 — Replication Stream Reconnect Rate Elevated

| Field | Value |
|---|---|
| Status | ✅ Implemented |
| UID | `temporal-alert-failover-pre-03` |
| Severity | warning |
| `for` | 2m |
| `noDataState` | OK |

**Condition:** `sum(rate(replication_stream_error{}[5m])) > 0`

**Advisory, not a blocker.** A steady non-zero `replication_stream_error` rate is expected: it is the cross-cluster connection being recycled by `frontend.keepAliveMaxConnectionAge` (default 5m), which tears down and re-establishes the replication stream every few minutes. The stream resumes from its watermark within ~2s and no data is lost. This alert only flags that the reconnect rate is elevated.

**The hard "stream is broken" blocker is [FAILOVER-PRE-01](#alert-failover-pre-01--replication-stream-stuck-pre-handover)** (`replication_stream_stuck` = acknowledged position not advancing). Treat PRE-03 as actionable only if PRE-01 is also firing or replication lag/latency is rising. Operators may raise the threshold above their measured recycle baseline to make it actionable.

`noDataState: OK` — absence of this metric is healthy (no errors).

**Dashboard panel:** [Stream Errors — gRPC](../../../observability/dashboards/server/namespace-failover-graceful-handover-readme.md#panel-stream-errors--grpc-stat) (Row 1 — Pre-Flight)

**Playbook:** [section 1.2 — Is the replication stream between clusters healthy?](../../../playbooks/namespace-failover-graceful-handover.md#12-is-the-replication-stream-between-clusters-healthy)

---

### Alert FAILOVER-PRE-05 — Receiver Backlog Near Limit

| Field | Value |
|---|---|
| Status | ✅ Implemented |
| UID | `temporal-alert-failover-pre-05` |
| Severity | warning |
| `for` | 2m |
| `noDataState` | OK |

**Condition:** `max(histogram_quantile(0.99, rate(replication_tasks_recv_backlog_bucket{}[5m]))) >= 400`

**Dashboard panel:** [Receiver Backlog Depth](../../../observability/dashboards/server/namespace-failover-graceful-handover-readme.md#panel-receiver-backlog-depth-stat) (Row 1 — Pre-Flight)

**Playbook:** [section 1.5 — Is the standby keeping up with incoming replication tasks?](../../../playbooks/namespace-failover-graceful-handover.md#15-is-the-standby-keeping-up-with-incoming-replication-tasks)

---

### Alert FAILOVER-PRE-04 — Receiver Backlog At Flow Control Limit

| Field | Value |
|---|---|
| Status | ✅ Implemented |
| UID | `temporal-alert-failover-pre-04` |
| Severity | critical |
| `for` | 1m |
| `noDataState` | NoData |

**Condition:** `max(histogram_quantile(0.99, rate(replication_tasks_recv_backlog_bucket{}[5m]))) >= 500`

**Dashboard panel:** [Receiver Backlog Depth](../../../observability/dashboards/server/namespace-failover-graceful-handover-readme.md#panel-receiver-backlog-depth-stat) (Row 1 — Pre-Flight)

**Playbook:** [section 1.5 — Is the standby keeping up with incoming replication tasks?](../../../playbooks/namespace-failover-graceful-handover.md#15-is-the-standby-keeping-up-with-incoming-replication-tasks)

---

### Alert FAILOVER-PRE-06 — Standby Task Discards Detected

| Field | Value |
|---|---|
| Status | ✅ Implemented |
| UID | `temporal-alert-failover-pre-06` |
| Severity | warning |
| `for` | 2m |
| `noDataState` | OK |

**Condition:** `sum(rate(task_errors_discarded{}[5m])) > 0`

**Dashboard panel:** [Standby Task Discards](../../../observability/dashboards/server/namespace-failover-graceful-handover-readme.md#panel-standby-task-discards-stat) (Row 1 — Pre-Flight)

**Playbook:** [section 1.6 — Are there workflow executions on the standby that will be stuck after the flip?](../../../playbooks/namespace-failover-graceful-handover.md#16-are-there-workflow-executions-on-the-standby-that-will-be-stuck-after-the-flip)

---

### Alert FAILOVER-PRE-07 — Replication Latency Too High for Safe Handover

| Field | Value |
|---|---|
| Status | ✅ Implemented |
| UID | `temporal-alert-failover-pre-07` |
| Severity | critical |
| `for` | 2m |
| `noDataState` | OK |

**Condition:** `histogram_quantile(0.99, sum(rate(replication_latency_bucket{}[5m])) by (le)) > 20`

**Dashboard panel:** [Replication Latency p99](../../../observability/dashboards/server/namespace-failover-graceful-handover-readme.md#panel-replication-latency-p99-time-series) (Row 1 — Pre-Flight)

**Playbook:** [section 1.3 — Is replication lag low enough to proceed?](../../../playbooks/namespace-failover-graceful-handover.md#13-is-replication-lag-low-enough-to-proceed)

---

### Alert FAILOVER-HANDOVER-01 — HANDOVER Drain Stalled

| Field | Value |
|---|---|
| Status | ✅ Implemented |
| UID | `temporal-alert-failover-handover-01` |
| Severity | critical |
| `for` | 20s |
| `noDataState` | NoData |

**Condition:** `increase(handover_ready_shard_count{}[30s]) == 0 and handover_ready_shard_count{} > 0 and handover_ready_shard_count{} < <total_shards>`

**Dashboard panel:** [HANDOVER Drain Progress %](../../../observability/dashboards/server/namespace-failover-graceful-handover-readme.md#panel-handover-drain-progress--gauge) (Row 2b — HANDOVER Drain)

**Playbook:** [section 2b — Namespace is in HANDOVER — monitor the drain window (Steps 4–5)](../../../playbooks/namespace-failover-graceful-handover.md#2b-namespace-is-in-handover--monitor-the-drain-window-steps-45)

---

### Alert FAILOVER-HANDOVER-02 — Automatic Handover Rollback

| Field | Value |
|---|---|
| Status | 📋 Planned |
| Severity | warning |

**Condition:** `changes(handover_ready_shard_count{}[2m]) > 0 and handover_ready_shard_count{} == 0`

**Dashboard panel:** [HANDOVER Drain Progress %](../../../observability/dashboards/server/namespace-failover-graceful-handover-readme.md#panel-handover-drain-progress--gauge) (Row 2b — HANDOVER Drain)

**Playbook:** [section 2b — Namespace is in HANDOVER — monitor the drain window (Steps 4–5)](../../../playbooks/namespace-failover-graceful-handover.md#2b-namespace-is-in-handover--monitor-the-drain-window-steps-45)

---

### Alert FAILOVER-POST-01 — Forwarding FailedPrecondition Errors

| Field | Value |
|---|---|
| Status | ✅ Implemented |
| UID | `temporal-alert-failover-post-01` |
| Severity | warning |
| `for` | 2m |
| `noDataState` | NoData |

**Condition:** `sum(rate(client_redirection_errors{error_type="FailedPrecondition"}[5m])) > 0`

**Dashboard panel:** [Forwarding Error Rate by Type](../../../observability/dashboards/server/namespace-failover-graceful-handover-readme.md#panel-forwarding-error-rate-by-type-time-series) (Row 4 — Post-Handover Health)

**Playbook:** [section 4 — Monitor the new active cluster after the handover](../../../playbooks/namespace-failover-graceful-handover.md#4-monitor-the-new-active-cluster-after-the-handover)

---

### Alert FAILOVER-POST-02 — WFT Schedule-to-Start Elevated Post-Flip

| Field | Value |
|---|---|
| Status | 📋 Planned |
| Severity | warning |

**Condition:** `histogram_quantile(0.99, sum(rate(workflow_task_schedule_to_start_latency_bucket{}[5m])) by (le)) > 5` sustained for 3 minutes post-flip

**Dashboard panel:** [WFT Schedule-to-Start (New Active)](../../../observability/dashboards/server/namespace-failover-graceful-handover-readme.md#panel-wft-schedule-to-start-new-active-time-series) (Row 4 — Post-Handover Health)

**Playbook:** [section 4 — Monitor the new active cluster after the handover](../../../playbooks/namespace-failover-graceful-handover.md#4-monitor-the-new-active-cluster-after-the-handover)

---

### Alert FAILOVER-POST-03 — Version Mismatch Not Decaying

| Field | Value |
|---|---|
| Status | 📋 Planned |
| Severity | warning |

**Condition:** `sum(rate(task_errors_version_mismatch{}[5m])) > 0` sustained > 5 minutes post-flip

**Dashboard panel:** [Version Mismatch Decay](../../../observability/dashboards/server/namespace-failover-graceful-handover-readme.md#panel-version-mismatch-decay-time-series) (Row 4 — Post-Handover Health)

**Playbook:** [section 4 — Monitor the new active cluster after the handover](../../../playbooks/namespace-failover-graceful-handover.md#4-monitor-the-new-active-cluster-after-the-handover)

---

### Alert 83 — Visibility Tasks Dead-Lettered

| | |
|---|---|
| Severity | Critical |
| Component | history |
| Status | ✅ Essential Set |
| Metric | `task_terminal_failures` |
| Dashboard | [Visibility Tasks Dead-Lettered by Task Type](../../dashboards/server/temporal-server-readme.md) (panel 2128) |
| Runbook | [83-visibility-tasks-dead-lettered.md](./runbooks/83-visibility-tasks-dead-lettered.md) |
| Playbook | [Dual Visibility](../../../playbooks/dual-visibility.md) |

```promql
sum(rate(task_terminal_failures{operation=~"VisibilityTask.*"}[5m])) by (operation)
```

> **Why `task_terminal_failures` and not `dlq_writes`.** `dlq_writes` only carries the
> `operation` label from server **v1.32.0**; on older servers an operation-filtered query on it
> returns nothing, so this alert would never fire. `task_terminal_failures` carries `operation`
> on every version. It records the moment a task is marked terminally failed — the same moment.
> With `history.TaskDLQEnabled` off this alert goes blind rather than quiet: a corrupt or
> otherwise non-retryable task is dropped and marked complete, counted by
> `task_errors_corruption` instead, and a task failing with unexpected but retryable errors is
> never dead-lettered at all — it retries with no limit. Neither path records
> `task_terminal_failures`, so silence here does not mean nothing is being abandoned.
Fires above **0 sustained for 5m**, per operation.

A visibility task has exhausted its retries and been written to the DLQ. That is data loss in the
visibility store — the workflow itself is unaffected, but searches and list results will not show
it. Any rate above zero is worth acting on, which is why the threshold is `> 0`.

---

### Alert 84 — Visibility Store Not Acknowledging Writes

| | |
|---|---|
| Severity | Warning |
| Component | history |
| Status | ✅ Essential Set |
| Metric | `visibility_persistence_error_with_type` |
| Dashboard | [Visibility Errors by Type per Store](../../dashboards/server/temporal-server-readme.md) (panel 2125) |
| Runbook | [84-visibility-store-not-acknowledging-writes.md](./runbooks/84-visibility-store-not-acknowledging-writes.md) |
| Playbook | [Dual Visibility](../../../playbooks/dual-visibility.md) |

```promql
sum(rate(visibility_persistence_error_with_type{service_name="history",error_type="persistence_TimeoutError"}[5m])) by (visibility_index_name)
```
Fires above **0.1/s sustained for 5m**, per store.

Writes are being sent and not confirmed. A timeout is not a failure the store reports — it is the
absence of an answer — so this catches the case the plain error alerts miss.

---

### Alert 85 — Visibility Read Errors

| | |
|---|---|
| Severity | Critical |
| Component | frontend |
| Status | ✅ Essential Set |
| Metric | `visibility_persistence_errors` |
| Dashboard | [Visibility Read Error Rate per Store](../../dashboards/server/temporal-server-readme.md) (panel 2123) |
| Runbook | [85-visibility-read-errors.md](./runbooks/85-visibility-read-errors.md) |
| Playbook | [Dual Visibility](../../../playbooks/dual-visibility.md) |

```promql
sum(rate(visibility_persistence_errors{operation=~"ListWorkflowExecutions|CountWorkflowExecutions|GetWorkflowExecution|ListChasmExecutions|CountChasmExecutions"}[5m])) by (visibility_index_name, service_name)
```
Fires above **0.1/s sustained for 2m**, per store and service.

List and count queries are failing. This is user-visible immediately — the UI and every
`ListWorkflowExecutions` caller see the error.

---

### Alert 86 — History Database Calls Rejected

| | |
|---|---|
| Severity | Warning |
| Component | history |
| Status | ✅ Essential Set |
| Metric | `persistence_errors_resource_exhausted` |
| Dashboard | [History Rejected Database Calls Total by Scope](../../dashboards/server/temporal-server-readme.md) (v2.16.0+) — runs this alert's expression; its per-namespace twin **Rejected Database Calls by Operation and Scope** breaks it down by operation |
| Runbook | [86-history-database-calls-rejected.md](./runbooks/86-history-database-calls-rejected.md) |
| Playbook | [History Persistence QPS Limits — Rejected Database Calls Playbook](../../../playbooks/history-persistence-qps-limits.md) |

```promql
sum(rate(persistence_errors_resource_exhausted{service_name="history"}[5m])) by (resource_exhausted_scope, resource_exhausted_cause)
```
Fires above **10/s sustained for 10m**, per scope and cause.

Database calls from the history service are being rejected before they reach the store.

The `resource_exhausted_cause` label decides what kind of problem it is. `PersistenceLimit` is Temporal's own rate limiter — the database is not failing, Temporal is declining to send the queries. On Cassandra two other causes can reach this metric, `SystemOverloaded` and `PersistenceStorageLimit`, and both mean the store itself pushed back; those belong to alert 30, not here. On a SQL store `PersistenceLimit` is the only cause possible.

**Why group by cause:** grouping by scope alone summed unrelated causes together, so on Cassandra a mix could cross the threshold when neither cause did on its own — and fire under a title blaming the rate limiter. Each cause now alerts separately.

The `resource_exhausted_scope` label says which limit: `System` is the per-pod limit, `Namespace` is the per-namespace or per-shard one.

**Why this rather than the service-level metric:** `service_errors_resource_exhausted` (alerts elsewhere, and the **Resource Exhausted with Cause** panel) counts requests that *failed*. Most rejections never fail a request — the call is turned away, the task retries, the request eventually succeeds. Measured on a test cluster: 90/s failed requests against 785/s rejected calls. Alerting on the service-level metric under-reports by roughly an order of magnitude.

**Threshold rationale:** a brief burst that drains on its own is the limiter working as intended, so `> 0` would be noisy. 10/s sustained for 10 minutes skips those and catches a limit that is genuinely too low or a workload that is genuinely too heavy.

Diagnosis and remediation are in the playbook, not duplicated here.

---

### Alert 87 — History Write-Reject Loop

| | |
|---|---|
| Severity | Critical |
| Component | history |
| Status | ✅ Essential Set |
| Metric | `workflow_context_cleared`, `cache_miss{cache_type="mutablestate"}`, gated on `persistence_errors_resource_exhausted` |
| Dashboard | [Write-Reject Loop Indicator (cleared / cache miss)](../../dashboards/server/temporal-server-readme.md) (v2.16.0+) — plots the ratio alone, so the panel can read high while this alert stays quiet |
| Runbook | [87-history-write-reject-loop.md](./runbooks/87-history-write-reject-loop.md) |
| Playbook | [History Task Processing — Tuning and Troubleshooting Playbook](../../../playbooks/history-task-processing-tuning.md) |

```promql
((sum(rate(workflow_context_cleared[5m])) > 0) / (sum(rate(cache_miss{cache_type="mutablestate"}[5m])) > 0)) and (sum(rate(persistence_errors_resource_exhausted{service_name="history",resource_exhausted_cause="PersistenceLimit"}[5m])) > 10)
```
Fires above a ratio of **5 sustained for 10m**, while `PersistenceLimit` rejections exceed **10/s**.

The persistence limiter refuses a task's write; the pod cannot know how far the write got, so it discards the cached mutable state; the retry must read that state back before it can try the write again; the reads spend the budget the writes need. The loop feeds itself.

**Why two conditions.** The ratio alone is not specific enough. `Clear()` is called on several paths that have nothing to do with rate limiting — conflict resolution and the NDC replication paths among them — so a replication-heavy cluster can show an elevated ratio with no loop at all. Requiring `PersistenceLimit` rejections at the same time makes the alert mean what its title says. Alert 86 fires on the rejections alone; 87 says they have become self-sustaining.

**Why the `> 0` guards.** On an idle cluster both rates are `0` and the bare ratio evaluates to `NaN`. Grafana's threshold step treats `NaN` as breaching, so the unguarded expression fires continuously on a cluster doing nothing — **verified on the test cluster: the bare ratio returned `NaN`, the guarded expression returned an empty vector.** The guards drop the series before the threshold sees it, and `noDataState: OK` keeps the rule silent.

**Threshold rationale:** measured on a test cluster driven into the loop deliberately — the ratio climbed 5.1 → 6.7 → 9.3 → 10.9, peaking at 18.2, against a healthy reading below 1.

**Why this is critical and 86 is warning:** rejections are a normal, self-correcting event. A sustained loop is not — it does not drain on its own, and the usual reflex (raise the persistence limit) makes it worse.

Diagnosis and remediation are in the playbook, not duplicated here.

---

## Implementation Summary

Counted from the entries in this file.

| Status | Count |
|---|---|
| ✅ Implemented | 43 |
| 📋 Planned | 83 |
| **Total** | **126** |

| Severity | Implemented | Planned | Total |
|---|---|---|---|
| 🔴 Critical | 30 | 31 | 61 |
| ⚠️ Warning | 13 | 52 | 65 |
| **Total** | **43** | **83** | **126** |

Of the 43 implemented entries, **34 ship in `temporal-server-alerts.yaml`** and **9 in
`temporal-failover-alerts.yaml`** — one entry per rule in both files, with no rule undocumented and
no entry claiming a rule that does not exist.

> **Numbering note.** Alerts **83, 84 and 85** are the shipped visibility alerts. Three documented
> but unshipped entries previously carried those numbers and were renumbered to **88** (Task Queue
> Partition Backlog Not Draining), **89** (Hot Shard: Uneven Per-Shard Load) and **90** (History
> Scavenger Errors). Two of them also carried colliding UIDs, which would have clashed on
> provisioning.
