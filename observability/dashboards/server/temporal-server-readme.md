# Temporal Server Grafana Dashboard

A comprehensive Grafana dashboard for monitoring a self-hosted [Temporal](https://temporal.io) Server cluster using Prometheus metrics.

> **Compatibility:** Temporal Server v1.20+ · Grafana 9.0+ · Prometheus

> **Current version:** v2.41.0 — see [CHANGELOG](./temporal-server-changelog.md)

---

## Table of Contents

- [Overview](#overview)
- [Setup](#setup)
- [Template Variables](#template-variables)
- [Threshold Reference Lines](#threshold-reference-lines)
- [Groups and Panels](#groups-and-panels)
  - [Cluster Throughput](#1-cluster-throughput)
  - [Shard and Workflow Lock Latencies](#2-shard-and-workflow-lock-latencies)
  - [Persistence Requests, Latencies and Errors](#3-persistence-requests-latencies-and-errors)
  - [Service Latencies](#4-service-latencies)
  - [Service Requests and Errors](#5-service-requests-and-errors)
  - [Throttling and Limits](#6-throttling-and-limits)
  - [Busy Workflow Throttling](#7-busy-workflow-throttling)
  - [Shard Movement](#8-shard-movement)
  - [Shard Queue Health](#9-shard-queue-health)
  - [History Timer Task Info](#10-history-timer-task-info)
  - [Workflow Stats](#11-workflow-stats)
  - [Workflow History, State and Payload Sizes](#12-workflow-history-state-and-payload-sizes)
  - [Matching Task Queue Info](#13-matching-task-queue-info)
  - [SDK Workers Info](#14-sdk-workers-info)
  - [Pollers](#15-pollers)
  - [Visibility](#16-visibility)
  - [Worker Registry (In-memory)](#17-worker-registry-in-memory)
  - [Cluster Replication](#18-cluster-replication)
  - [Authorization](#19-authorization)
  - [History Task DLQ / Terminal Failures](#20-history-task-dlq--terminal-failures)
  - [Archival Health](#21-archival-health)
  - [History Scavenger](#22-history-scavenger)
  - [History Task Cleanup](#23-history-task-cleanup)
  - [Resting Load (Idle Baseline)](#24-resting-load-idle-baseline)
  - [Namespace Deletion](#25-namespace-deletion)
  - [Schedules](#26-schedules)
  - [Dynamic Config](#27-dynamic-config)
- [Related Resources](#related-resources)

---

## Overview

This dashboard provides end-to-end observability for a self-hosted Temporal Server cluster. It is built entirely on Prometheus metrics emitted by Temporal Server and is designed to help operators:

- Monitor cluster health and throughput
- Diagnose performance bottlenecks
- Understand workload behavior across namespaces
- Alert on limit exceeded events, throttling, and errors

> **Multi-cluster deployments:** This dashboard focuses on the health of a single cluster. If you are running Temporal in a multi-cluster configuration with active replication, use this dashboard alongside the [Temporal Standby Cluster — Replication Health](#related-resources) dashboard, which provides dedicated standby-side and replication fidelity monitoring.

---

## Setup

1. Ensure your Temporal Server is configured to expose Prometheus metrics:

```yaml
metrics:
  prometheus:
    timerType: "histogram"
    listenAddress: "0.0.0.0:8000"
```

2. Optionally add static tags to all emitted metrics:

```yaml
metrics:
  tags:
    environment: production
    cluster: my-temporal-cluster
  prometheus:
    timerType: "histogram"
    listenAddress: "0.0.0.0:8000"
```

3. Import `temporal-server.json` into Grafana via **Dashboards → Import**.
4. Select your Prometheus datasource when prompted.

---

## Template Variables

| Variable | Description | Default |
|---|---|---|
| **Datasource** | Prometheus datasource to use | — |
| **Namespace** | Filters most panels to a specific Temporal namespace | — |
| **Percentile** | Histogram quantile for latency and size panels | `0.99` |

All panels that show rates use `$__rate_interval` for Prometheus rate calculations, except **Immediate Queue Lag per Pod**, **Scheduled Queue Lag per Pod** and **Timer Task Scheduling Latency** which use a hardcoded `[11m]` window — see [Shard Queue Health](#9-shard-queue-health) for the reason. All latency and size panels respect the selected percentile variable.

---

## Groups and Panels

---

### 1. Cluster Throughput

Tracks the overall throughput of the Temporal cluster in terms of workflow actions, frontend RPS, and state transitions. Use this group to get a high-level picture of how much work the cluster is doing.

| Panel | Description |
|---|---|
| **Actions per Namespace** | Rate of `action` metric broken down by namespace. An "action" represents a DB write resulting from operations such as starting a workflow, sending a signal, or processing an update. Useful as a proxy for write load per namespace. |
| **Total Actions** | Total rate of actions across all namespaces combined. Useful for a cluster-wide throughput view regardless of namespace filter. |
| **RPS per Namespace** | Rate of frontend service requests broken down by namespace. Useful for understanding which namespaces are driving the most API traffic. |
| **Total RPS** | Total rate of all requests to the frontend service across all namespaces. Useful as a top-level cluster load indicator. |
| **Server State Transitions** | Rate of state transitions per second for the selected namespace. A state transition occurs each time a workflow execution is created or updated. This is the most direct measure of cluster throughput in terms of execution progress. |

---

### 2. Shard and Workflow Lock Latencies

Tracks latency for acquiring history shards and workflow execution locks. These latencies are important operational signals that can indicate cluster sizing issues or database pressure.

| Panel | Description |
|---|---|
| **Shard Lock Latency** | Latency for acquiring the shard lock (`ShardInfo` semaphore) on the History service. High values often indicate the cluster is undersized relative to the workload — either too few history hosts or too few shards. This latency directly contributes to end-to-end API latency. |
| **Shard State Lock Latency** | Time to acquire the shard's state lock (`lock_latency{operation="ShardInfo"}`) on the History service — the read/write lock on the shard's in-memory state, taken to hand out task IDs, check shard ownership, read and update queue progress, and briefly around every workflow create, update and delete. This is a different lock from the one on **Shard Lock Latency**, which is the wait for the shard's IO slot (`history.shardIOConcurrency`). Shard-level: does not honour `$namespace`. No threshold lines yet. |
| **Workflow Lock Latency** | Latency for the `HistoryCacheGetOrCreate` operation, representing the time to acquire the per-workflow execution lock. Updates to a single execution are serialized under this lock. High values can indicate a specific workflow type generating very high update rates (common in fan-out patterns) or elevated persistence latencies causing lock contention. |
| **Workflow Lock Hold Duration** | How long a workflow's lock was held, from being acquired to being released (`history_workflow_execution_cache_lock_hold_duration`, operation `HistoryCacheGetOrCreate`). Includes the database reads and writes done while holding it. Read it with **Workflow Lock Latency**: high wait with normal hold means many requests on the same workflow at once; high wait with high hold means each request is slow while it holds the lock, usually because of the database. Does not honour `$namespace`. No threshold lines yet. |

---

### 3. Persistence Requests, Latencies and Errors

Tracks all interactions with the primary Temporal persistence database. Database performance has a direct and significant effect on overall cluster performance and end-to-end workflow latencies.

| Panel | Description |
|---|---|
| **Persistence Requests per Namespace and Operation** | Rate of persistence requests for the selected namespace broken down by operation (e.g. `GetWorkflowExecution`, `UpdateWorkflowExecution`, `AppendHistoryNodes`). Useful for understanding which database operations are most frequent for a specific namespace. |
| **Persistence Requests Total** | Total rate of persistence requests across the entire cluster regardless of namespace. Useful for a cluster-wide view of overall database load. |
| **Persistence Requests Total per Operation** | Total rate of persistence requests across the entire cluster broken down by operation. Useful for identifying which operation types are driving the most database load cluster-wide. |
| **Persistence Latencies** | Persistence latency broken down by operation at the selected percentile. High persistence latency is one of the most common root causes of elevated end-to-end Temporal API latencies. |
| **Persistence Errors by Namespace and Operation** | Rate of persistence errors for the selected namespace broken down by operation and error type. Any sustained error rate here is a serious signal — persistence errors can cause workflow task failures, retries, and increased cluster load. |
| **SQL DB Connection Pool** | Current state of the SQL database connection pool: configured maximum, open, idle, and in-use connections. A pool consistently at its maximum indicates DB saturation. **Only applicable for SQL backends (MySQL, PostgreSQL). Not emitted for Cassandra.** |
| **Persistence Errors Total by Operation** | Total rate of persistence errors across the entire cluster broken down by operation and error type. Useful for identifying cluster-wide error patterns regardless of namespace filter. |
| **Persistence Availability** | Percentage of persistence requests that succeeded (no errors), shown as a gauge. Thresholds: 99% green, 95% orange. Any value below 99% should be investigated. |
| **Per-Shard Persistence RPS Distribution (Hot-Shard Detector)** | Distribution of per-shard persistence request rate across the history fleet, as **p50 (typical shard) / p99 (many shards hot) / max (hottest single shard)** lines from the `persistence_shard_rps` histogram. Read the gap: when **`max` sits far above `p50`**, at least one shard is hot; when **`p99` is also far above `p50`**, MANY shards are hot (broad concentration / too few shards). Detects **that** a hot shard exists, not **which** one. See the hot-shard notes below. |
| **Hottest Shard RPS** | The single busiest shard's persistence request rate (`max` of `persistence_shard_rps`) as a stat, in req/s. Answers "how hot is the hottest shard?" directly — compare it against a typical shard (p50) on the distribution panel. `max` is coarse (rounds up to the histogram bucket boundary), so read it as a ballpark. Orange (200) / red (500) thresholds are illustrative — set them relative to a busy-but-healthy shard on your cluster. |
| **Rejected Database Calls by Operation and Scope** | Database calls the rate limiter turned away before they reached the database. With Cassandra persistence it also counts calls the database itself refused, as overloaded or past its disk-usage limit; the `resource_exhausted_cause` label tells them apart (`PersistenceLimit` is the rate limiter). **Not the same as Resource Exhausted with Cause**, which counts requests that *failed* — most rejections never fail a request, so this panel is normally much larger. Measured at one moment: 90/s there vs **785/s** here. The `resource_exhausted_scope` breakdown is the only thing on the dashboard that separates a per-pod limit (`System`) from a per-namespace or per-shard one (`Namespace`). **Filtered by `$namespace`** — use it to find which namespace and which operation is being throttled, and use **History Rejected Database Calls Total by Scope** for the scope and cause read. |
| **History Rejected Database Calls Total by Scope** | The same metric for the history service across **all** namespaces — it ignores the `$namespace` variable. **Use this one to read scope and cause.** A history pod's own internal work (queue loading, checkpointing, shard updates) is tagged `namespace="system"`, not your namespace, and it is the traffic that meets *only* the per-pod check — so selecting a namespace silently drops the `System`-scope rejections that matter most. Measured during heavy throttling: with `default` selected the per-namespace panel showed System scope at **271.9/s** against a true **472.2/s** — **42 per cent hidden**; a second run read **313.5/s against 589.4/s**. `Namespace`-scope rejections are unaffected, since those do belong to the selected namespace. The expression is identical to what **alert 86 (History Database Calls Rejected)** evaluates, so panel and alert always agree. |
| **Rejected Database Calls by Namespace** | The same rejections broken down by **namespace** and by which limit refused them. The companion to **Task Scheduler Throttling by Namespace** — that panel shows work the scheduler declined to *dispatch*, this one shows calls that were dispatched and then *refused* by a persistence limit. It exists because neither of the other rejection panels answers "which namespace": **History Rejected Database Calls Total by Scope** is cluster-wide, and **Rejected Database Calls by Operation and Scope** is filtered to the single selected `$namespace`, so during an incident you would be flipping through namespaces one at a time. `resource_exhausted_scope` says which limit refused the call — `System` is the per-pod limit, `Namespace` the per-namespace or per-shard one — which tells you which setting to change. Namespace-scope rejections climbing on a cold cache after a history pod restart are how the write-reject loop forms; cross-check **Write-Reject Loop Indicator**. Cluster-wide: ignores `$namespace` by design. Empty is normal. |
| **Database Calls That Reached the Database** | Attempts minus rejections — real load arriving at the store. **Persistence Requests Total** counts rejected attempts too (the metrics client wraps outside the limiter), so it overstates database load during throttling. A large gap between the two means the limiter is turning a lot away. |
| **Write-Reject Loop Indicator (cleared / cache miss)** | Separates two causes of a `GetWorkflowExecution` spike. A rejected write empties that workflow's cached state, so the retry re-reads it and throttling becomes a self-feeding read storm; ordinary cache pressure looks the same on other panels. Measured ratios: **0.5 healthy, 0.9 cache too small, 1.3 partly throttled, 9.2 in the loop**. Not namespace-filtered — neither metric carries a `namespace` label. |
| **Adaptive Rate Limit Multiplier** | How far each history pod has cut its own persistence rate below the configured limit, when `history.persistenceDynamicRateLimitingParams` is enabled. `1.0` = no reduction; it can only go below the configured rate, never above, and never below `rateMultiMin` (default `0.8`, so at most a 20 per cent cut out of the box). **Empty is normal, and empty does not mean the setting is off** — the gauge is recorded only when the multiplier actually moves (the backoff branch and the recovery branch), so an enabled limiter on a healthy database emits nothing. A series appearing proves backoff has acted. Watch this rather than the log: `Health threshold exceeded, reducing rate limit.` is logged at INFO and is invisible on a cluster running at `warn`. Sitting at the floor means backoff is doing all it can — measured on a test cluster that was still not enough to protect a database behind a limit set ten times too high, so treat a pinned floor as a sign the base limit is wrong rather than as protection working. |

**Hot-shard detection notes.** `persistence_shard_rps` is a histogram of per-shard persistence RPS, computed per shard but recorded **without a `shard_id` (or `namespace`) label** — Temporal deliberately does not tag metrics by shard (cardinality), so no metric names an individual shard. Only shards that had traffic in the 30s window appear in it. It is default-on (`system.persistenceHealthSignalMetricsEnabled`, default `true`), emitted every 30s per history host, and backend-agnostic (Cassandra and SQL alike). The two panels are cluster-wide and ignore the `$namespace` variable.

> **Why these panels use `max`, not p999 — and their limits.** A **single** hot shard sits at percentile `(N−1)/N` among `N` active shards. On a large fleet that is *above* the 99.9th percentile (e.g. 1 hot shard among 2048 active = the 99.95th percentile), so **`p999` lands on a normal shard and misses it** — which is exactly the common "one hot workflow id → one hot shard" case. **`max` catches a single hot shard regardless of fleet size**, so the hottest-shard line and the Hottest Shard RPS stat use `max`. Trade-off: `max` is **coarse** — it returns the histogram *bucket boundary* the hottest shard falls in (e.g. a shard at 219 rps reads as ~500), so treat the magnitude as approximate. Both panels also need **enough active shards** to be meaningful: on a tiny cluster (few shards) or a lightly-loaded one (few shards carrying traffic) the histogram has too few observations and the quantiles are noisy — the detector is built for a busy fleet of hundreds-plus active shards. `p99` remains the signal for the *many-shards-hot* case (it catches the top 1%).

To find **which** shard is hot, enable `history.emitShardLagLog` and read the `"Shard queue lag exceeds warn threshold."` WARN log (it carries the `shard-id`), or derive it from a known hot workflow id with `tdbg history-host get-shardid`. The usual root cause is a workflow id that hashes to one shard at high frequency; the fix is app-side or more shards, not `history.shardIOConcurrency`. See the **[Hot Shard playbook](../../../playbooks/hot-shard-detection-remediation.md)**.

---

### 4. Service Latencies

Service Latencies target latencies for different operations, by service type. Use this group to identify slow operations across the Frontend, History, and Matching services at the selected percentile.

| Panel | Description |
|---|---|
| **Frontend Service Latency** | RPC service latency for the Frontend service broken down by operation at the selected percentile. Frontend latency is directly experienced by SDK clients and is a key SLO signal. High values are often correlated with persistence latency or throttling. |
| **History Service Latency** | RPC service latency for the History service broken down by operation at the selected percentile. History service handles all workflow execution state mutations. Elevated latency here typically points to persistence pressure or shard contention. |
| **Heartbeat Call Latency (Frontend and History)** | How long an activity heartbeat call takes at the frontend and at History, at the selected percentile (`service_latency`, operation `RecordActivityTaskHeartbeat`). History's time is the workflow lock wait plus the database write; a heartbeat is recorded only once History has the lock, so everything before that counts against the activity's heartbeat margin. **Both lines high and close together**: the time is spent in History (lock wait or database; see **Workflow Lock Latency**). **Frontend high, History low**: the time is spent before History (rate limiting, routing). **Both low while heartbeat timeouts happen**: the server is not the cause; look at the worker (the SDK dashboards show the same calls from the worker's side). All server versions. |
| **Service Latency No-User Latency** | Frontend service latency excluding user processing time, broken down by operation at the selected percentile. Isolates server-side latency from SDK/user-side processing time. Useful for distinguishing cluster-side slowness from worker-side slowness. |
| **Service Latency User Latency** | Frontend service latency attributable to user processing time, broken down by operation at the selected percentile. High values relative to no-user latency indicate that SDK worker processing time is the dominant contributor to end-to-end latency. |
| **Matching Service Latency** | RPC service latency for the Matching service broken down by operation at the selected percentile. Matching service is responsible for dispatching tasks to SDK worker pollers. High latency here can directly increase schedule-to-start latencies for activities and workflow tasks. |

---


> **Matching Service Latency excludes long polls.** `PollWorkflowTaskQueue`, `PollActivityTaskQueue`, `PollNexusTaskQueue` and `GetTaskQueueUserData` are excluded because they block by design — `GetTaskQueueUserData` for up to 4m50s — and would pin the y-axis, hiding `AddWorkflowTask` and `AddActivityTask`.

### 5. Service Requests and Errors

Tracks service request rates, error rates, and connection health for the Temporal Frontend service.

| Panel | Description |
|---|---|
| **Service Requests by Namespace** | Rate of frontend service requests for the selected namespace. |
| **Service Requests by Namespace and Operation** | Rate of frontend service requests broken down across all namespaces and operations. Useful for identifying which namespaces and API operations are responsible for the most traffic. |
| **Service Errors by Namespace** | Rate of service errors on the Frontend service for the selected namespace. These are not resource exhaustion or business logic errors — they typically indicate infrastructure issues. |
| **Service Errors by Namespace and Operation** | Rate of frontend service errors broken down across all namespaces and operations. Useful for pinpointing which specific namespace and operation combinations are generating errors. |
| **Active gRPC Connections** | Current number of active gRPC TCP connections on the Frontend service. An unexpected increase can indicate SDK clients not releasing connections properly. |
| **gRPC Connection Churn** | Rate of gRPC TCP connections being accepted and closed. High churn may indicate SDK misconfiguration or clients repeatedly reconnecting. Accepted and closed rates should track closely under normal conditions. |
| **Service Panics** | Rate of panics across all Temporal services. **Any value above zero is a critical signal** and should be investigated immediately — it indicates an unrecoverable error in a service goroutine. |
| **Server Errors by Type** | Rate of frontend service errors broken down by error type (e.g. `invalid_argument`, `not_found`, `resource_exhausted`). Useful for distinguishing client-side errors from server-side issues. |

---

### 6. Throttling and Limits

Tracks API throttling events and the current configured RPS limits. Use this group to understand whether the cluster is rejecting requests due to rate limits and how close actual traffic is to those limits.

| Panel | Description |
|---|---|
| **Resource Exhausted with Cause** | Requests that **failed** with a resource exhausted error, by **service**, operation, cause and scope. **`service_name` is the label that decides what the error means** — an `RpsLimit` on `PollWorkflowTaskQueue` from **frontend** means polls (priority 4 of 0–5 there, so they are refused before higher-priority calls) hit `frontend.rps` / `frontend.namespaceRPS` (2400 each); the same error from **matching** means polls and `AddWorkflowTask`/`AddActivityTask` — which are the history service pushing tasks in — shared one priority-1 bucket against `matching.rps` (**1200 per host**; `matching.namespaceRPS` defaults to `0`, which falls back to that same number). `ConcurrentLimit` is a limit on how many calls run at the same time, not on a rate. From **frontend**, on a long poll it means too many polls held open per namespace per frontend host, per API (`frontend.namespaceCount`, 1200); on `StartBatchOperation` it means a batch operation was refused because the namespace already runs `frontend.MaxConcurrentBatchOperationPerNamespace` batch operations (1 by default). From **history**, on update calls it means too many in-flight updates on one workflow (`history.maxInFlightUpdates`, 10). Note this counts requests that *failed*; most persistence rejections never fail a request, so compare with **Rejected Database Calls by Operation and Scope**. |
| **Activity Heartbeat Calls** | Activity heartbeat calls per second that reached History (`service_requests`, operation `RecordActivityTaskHeartbeat`). Each accepted call is one workflow write to the database; the activity timeout check adds about one more write per heartbeat with the SDKs' usual batching window (80% of the heartbeat timeout). Read it next to **Heartbeat Calls Refused by Cause**. On server v1.32.0 and later, `activity_heartbeat_count` is the dedicated metric; it also counts activity failures that carry heartbeat details. All server versions. |
| **Heartbeat Calls Refused by Cause** | Activity heartbeat calls refused with `RESOURCE_EXHAUSTED`, by service and cause. **`history - RpsLimit`**: the history service's requests-per-second limits (`history.rps`). **`history - BusyWorkflow`**: the heartbeat call waited for the workflow's lock until half a second before its deadline. That is rare, because the workflow's own history tasks wait only half a second and are refused long before (measured once in about 4,900 calls under heavy lock contention); see **Busy Workflow Throttling**. **`history - PersistenceLimit`**: the history service's persistence QPS limits refused the heartbeat's database write. **`frontend - RpsLimit`**: the namespace's rate limit in the frontend service, or a `history - RpsLimit` refusal passed on. Any other `frontend` line with the same cause as a `history` line shows the same refusals, passed on by the frontend service. The Go SDK retries a refused heartbeat until the batching window ends or 10 seconds pass, whichever comes first (half the window or 10 seconds up to Go SDK v1.50.0), then cancels the activity itself; the Java SDK retries once a second. Empty is normal. All server versions. |
| **Actual RPS vs Host RPS Limit** | Actual frontend request rate per instance overlaid with the configured host-level RPS limit (`host_rps_limit`). When traffic approaches the limit line, expect `RpsLimit` throttle errors. Adjust `frontend.rps` dynamic config if needed. |
| **Actual RPS vs Namespace Host RPS Limit** | Actual frontend request rate per namespace overlaid with the configured namespace-level host RPS limit (`namespace_host_rps_limit`). Useful for identifying which namespaces are approaching their per-namespace limits. Adjust `frontend.namespaceRPS` dynamic config if needed. |

---

### 7. Busy Workflow Throttling

Tracks throttling events specific to the `BusyWorkflow` cause. This occurs when the cluster cannot process updates for a specific workflow execution fast enough, which is common in fan-out use cases or when DB latency is elevated.

> **Note:** Some dynamic configs such as `EnableWorkflowIdReuseStartTimeValidation` can also introduce `BusyWorkflow` throttling for operations like `Start`/`SignalWithStart`.

| Panel | Description |
|---|---|
| **Transfer Active Task Errors Discarded** | Rate of active transfer task errors that were discarded. Indicates the cluster gave up retrying a task after repeated failures. |
| **Transfer Tasks Throttled by a Busy Workflow** | Transfer tasks (for example dispatching an activity or a workflow task) that could not get their workflow's lock within 500ms and were retried later: `task_errors_throttled` with cause `BusyWorkflow` (as of v2.8.1; earlier versions queried the never-emitted `task_errors_workflow_busy` counter, and v2.8.0 used the wrong cause value, both read flat). Renamed from **Transfer Active Task Errors Workflow Busy** in v2.36.0. Transfer tasks only; the timer side is **Timer Tasks Throttled by a Busy Workflow**, next to it. A sustained rate typically indicates a workflow receiving very high update rates, or elevated database latency holding workflow locks longer. A busy workflow slows that workflow down; it does not fail calls. |
| **Timer Tasks Throttled by a Busy Workflow** | Timer tasks that could not get their workflow's lock within 500ms and were retried later (`task_errors_throttled`, cause `BusyWorkflow`), by timer type. **Many heartbeating activities on one workflow with a slow database show here first**: measured on a test cluster, 5,668 activity timeout timer tasks refused in about 8 minutes against 1 refused heartbeat call, with the workflow running 2.5–4.4× slower and no failed calls. A delayed timer task only makes a timeout later, never earlier. Empty is normal. All server versions. |
| **Transfer Active Task Errors Throttled** | Rate of throttled active transfer task errors broken down by namespace and resource exhausted cause. Useful for identifying which namespaces are experiencing the most busy workflow throttling. |

---

### 8. Shard Movement

Tracks history service shard creation, removal, and closing. Shard movement most commonly occurs during cluster restarts and history host scaling events, but can also be triggered by elevated DB latency. Affected executions may experience temporarily elevated latencies during shard movement.

| Panel | Description |
|---|---|
| **Shards Created** | Rate of shard items being created on the History service. A spike typically correlates with a cluster restart or a new history host coming online. |
| **Shards Removed** | Rate of shard items being removed. Combined with Shards Created, gives a picture of shard rebalancing activity. |
| **Shards Closed** | Rate of shard items being closed. Shards are closed when a history host loses ownership, typically during a restart or scale-down event. |
| **Service Restarts** | Rate of service restarts across all Temporal services broken down by service name. Frequent restarts of the History service in particular can cause repeated shard movement and elevated latencies. |
| **Owned Shards (Total)** | Sum of shards currently owned across all history pods (`numshards_gauge`). Should equal the cluster's configured total shard count at all times. Unlike the other three panels in this group, which only show *rate* of churn, this shows the actual coverage — a sustained deficit here means at least one shard has no owner at all, which churn-rate panels can miss if the stuck shard stopped churning (e.g. because repeated acquisition attempts fail identically instead of cycling). A common cause is a Cassandra `range_id` divergence between the shard row's `range_id` column and the value embedded in its serialized blob, which makes the shard permanently unacquirable without a manual Cassandra repair. |

---

### 9. Shard Queue Health

Tracks task queue lag per history pod and task category to detect stuck shards. A stuck shard shows as one `instance + task_category` line rising monotonically across multiple 5-minute ticks without recovering, while all other pods' lines oscillate and recover normally.

Also tracks SQL connection pool refresh failures — the earliest signal for a DB-caused stuck shard — and the deadlock detector for Go-level lock/semaphore deadlocks. `dd_current_suspected_deadlocks` does **not** fire for DB-caused stuck shards; the pool refresh failure rate does.

> **No `shard_id` tag**: neither queue lag metric carries a shard ID. The `instance` label identifies the owning pod. Once a panel fires, use `tdbg history-host describe --host-address <pod>` to enumerate that pod's shards, then `tdbg shard describe --shard-id <ID>` to find the one with frozen ack levels.

| Panel | Description |
|---|---|
| **Immediate Queue Lag per Pod** | Task ID delta between the high watermark and the minimum pending immediate task per history pod and task category (`shardinfo_immediate_queue_lag`). Emitted every 5 minutes per shard via `emitShardInfoMetricsLogs()`. Uses a fixed `[11m]` rate window instead of `$__rate_interval` — the metric's 5-minute emission cycle means a shorter window never captures 2 consecutive data points, causing `histogram_quantile` to return NaN. A line rising monotonically across multiple ticks indicates a stuck shard on that pod. **Saturates at 100,000** — a Dimensionless histogram whose top bucket is 100,000, so a line sitting there means *at least* that many task ids behind, possibly far more. Thresholds are orange **10,000** and red **50,000**, both chosen to fire well below that ceiling; healthy is single digits. It measures a task-id **distance**, not a count of rows or pending tasks — no metric exists for either. |
| **Scheduled Queue Lag per Pod** | Time delta between the high watermark fire time and the oldest pending scheduled task fire time per history pod and task category (`shardinfo_scheduled_queue_lag`). Also uses a fixed `[11m]` rate window for the same reason as Immediate Queue Lag. Two limits bound it: a **floor** equal to the queue's poll interval (an idle cluster reports roughly `history.timerProcessorMaxPollInterval`, default 5 min — measured 494.6s p99 on an empty cluster) and **saturation at 1000s** (16.7 min), the top bucket of a Seconds histogram. Between the two there is one bucket boundary at 500s, so this panel establishes *that* a queue is behind and never *how far*. Thresholds orange **10 min**, red **15 min**, the latter aligned with alert 38. |
| **DB Pool Refresh Failure Rate per Pod** | Rate of failed SQL connection pool refresh attempts per history pod (`persistence_session_refresh_failures`). The metric carries a `failure` tag with two values: `failure="error"` (actual `connect()` failure — logged as "unable to refresh database connection pool") and `failure="throttle"` (rate-limited attempt — logged as "did not refresh because the last refresh was too close", governed by a 1-second minimum interval). Both are captured by this panel. During a real DB outage, `failure="throttle"` events typically dominate by orders of magnitude because many concurrent goroutines hit the rate limiter between each actual connection attempt. Any non-zero value warrants investigation. SQL backends only (PostgreSQL, MySQL) — not emitted for Cassandra. |
| **DB Pool Refresh Failure Ratio per Pod** | Ratio of failed to total SQL connection pool refresh attempts per pod (`persistence_session_refresh_failures` / `persistence_session_refresh_attempts`). Orange > 10%, red > 50%. More stable than raw rate for alerting across clusters of different sizes. SQL backends only. |
| **Suspected Deadlocks (current) per Pod** | Current number of unresolved suspected deadlocks per history pod (`dd_current_suspected_deadlocks`). Increments when the deadlock detector's shard lock or io-semaphore ping times out; decrements when the lock is eventually released. Any value above zero means a shard lock is currently held — pod restart required. **This metric is event-driven: it only appears when a deadlock is detected. Absence of data is healthy and expected.** |
| **Deadlock Event Rate per Pod** | Rate of suspected deadlock detection events per history pod (`dd_suspected_deadlocks`). Complements the current gauge — shows the cumulative rate of detection events even after `dd_current_suspected_deadlocks` has decremented back to zero. Any non-zero rate warrants checking pod logs for the goroutine dump (emitted automatically when `system.deadlock.DumpGoroutines=true`, which is the default). |
| **Task Scheduler Latency per Operation** | In-memory schedule-to-start latency: time between a history task being loaded into memory and acquiring an executor worker (`task_latency_schedule`), broken down by operation at the selected percentile. Rises when the `history.transferProcessorSchedulerWorkerCount` goroutine pool (default 512) is fully saturated. A sustained rise on `Transfer.*` operations while other namespaces slow down indicates a bulk-processing workload (e.g. mass workflow terminations or deletions) starving the shared pool. **This config is hot-reloadable — no restart required.** Temporarily reduce it via dynamic config to throttle the saturating namespace; restore afterward. Orange > 500ms, red > 2s. |
| **Task Scheduler Throttled Rate per Operation** | Rate of tasks explicitly turned away by the host-level task scheduler (`task_scheduler_throttled`), broken down by operation. Complements Task Scheduler Latency — throttled tasks are rejected rather than queued, so any sustained non-zero rate confirms the scheduler is at capacity. Use alongside the latency panel to distinguish saturation (latency rises) from hard rejection (throttled counter rises). |
| **History Task Throughput** | History tasks completed per second, cluster-wide and per namespace. **The divisor for calls-per-task** — divide the rate on **Database Calls That Reached the Database** by this to get how many database calls one task costs (measured **3.69** on a test workload). Also **how to confirm a task scheduler limit took effect**: with `history.taskSchedulerGlobalNamespaceMaxQPS` at 60 the per-namespace line settled at **59.7-60.0** cluster-wide. Note **Total Timer Tasks Processed** uses the same metric filtered to timer tasks only, so it cannot be used for either. |
| **Task Scheduler Throttling by Namespace** | `task_scheduler_throttled` grouped by namespace rather than operation — which namespace is being paced. **Above zero is the intended state** once the scheduler limits are set: tasks waiting before they start instead of being refused mid-task at the database. Counts in shadow mode too, where it reports what *would* have been held back, which is how the limits are sized before they bite. |
| **Task Load Latency by Task Type** | How long tasks waited before being loaded, by task type. **Each series name starts with its queue** — `TransferActive*`/`TransferStandby*`, `TimerActive*`/`TimerStandby*`, `VisibilityTask*`, `OutboundActive.*`/`OutboundStandby.*`, `ArchivalTask*` — so read the queue off the legend first. **Read it differently per queue kind:** for immediate queues (transfer, visibility, outbound) it is creation-to-load; for scheduled queues (timer, archival) it is how **late** the load was against the fire time, **floored at zero** by the read-ahead window — the timer's own duration is never included, so a healthy timer queue reads near zero. (The metric's description in server source, "from task generation to loading", is accurate only for immediate queues.) **Rising here with no database rejections means a poll rate cap is set too low.** **Also the best available signal for whether a timer backlog is growing or shrinking** — read at p95, since a timer loaded after its fire time reports exactly how overdue it is. It is a latency not a size, and it only records when a task is *loaded*, so a queue that has stopped loading goes quiet rather than high. |
| **Task Loading Rate by Queue** | The `Get*Tasks` calls, by queue — the cost of *loading* work, which competes with the reads and writes that *executing* it needs. Compare against two things: the **idle floor** — with no work only the timer and archival queues read, twice per shard every five minutes each, so `shards × 4 ÷ 300` with archival enabled, about **27/s** on a 2048-shard cluster — and the **re-read case**, where a rate far above that floor while tasks are not completing means work is not finishing rather than loading running too fast. |
| **Immediate Queue Backlog Age by Category** | Age of the oldest task at or above the last checkpointed position, per immediate category (`shardinfo_immediate_queue_backlog_age`). The time-based companion to **Immediate Queue Lag per Pod**, and the panel to use for *is the backlog growing or shrinking*. **Immediate categories only** — transfer, visibility, outbound. There is no scheduled-queue equivalent, so for **timer and archival** backlogs use **Task Load Latency by Task Type** at p95 instead. It is an **age, not a size**: ten overdue tasks and ten million read identically, and nothing anywhere counts task rows. It shares the checkpointed position and so its blind spots, it is **not emitted when a read is shed or fails** (absence ≠ no backlog), and it is emitted once per shard every ~5 min — hence the fixed `[11m]` window. `NaN` on an idle cluster is correct. |
| **Throttled Tasks by Task Type and Namespace** | Tasks that ran and were then refused and retried later (`task_errors_throttled`, **every cause summed**), by **task type** and namespace. Two kinds of refusal land here: the task's database call refused by a persistence limit, and the task unable to get its workflow's lock within 500ms (cause `BusyWorkflow`). To tell them apart, **Transfer Tasks Throttled by a Busy Workflow** and **Timer Tasks Throttled by a Busy Workflow** (Busy Workflow Throttling) show the busy-workflow part, and **Transfer Active Task Errors Throttled** splits transfer tasks by cause. The task-side companion to **Rejected Database Calls by Namespace**: that panel counts the refused call and names the limit, this one names **which kind of task** was refused. `task_type` carries the category as a prefix (`TimerActiveTaskDeleteHistoryEvent`), which is how you tell a timer backlog from a transfer one — the older **Transfer Active Task Errors Throttled** panel filters to `TransferActive.*` and cannot. **A refusal is not a failure**: excluded from `task_errors`, never advances the attempt counter toward the DLQ, and nothing is logged, so this and `task_scheduler_throttled` are the only places a throttled task appears. **Above zero is not a fault** — throttling is intended once persistence limits are set. Read the **shape**: one namespace orders of magnitude above the rest, sustained and flat rather than tracking load, means that namespace's tasks are not getting through, which stalls task-row cleanup for *every* namespace on those shards. Empty is normal below the limits. **Cluster-wide** — ignores `$namespace` by design. |

---

### 10. History Timer Task Info

Tracks metrics for timer tasks in the History service. Use this group to monitor timer task throughput, error rates, and latencies which can indicate issues with scheduled workflow timers and activity timeouts.

| Panel | Description |
|---|---|
| **Total Timer Tasks Processed** | Total rate of timer tasks processed across all active timer operations on the History service. A sustained drop may indicate the timer queue is stalling. |
| **Total Timer Tasks Errors** | Total rate of errors for timer tasks across all active timer operations. Any sustained error rate warrants investigation as it can delay workflow timers and activity timeouts. |
| **Timer Task Processing Latency** | Processing latency for active timer tasks on the History service broken down by operation at the selected percentile. High values indicate the History service is slow to execute timer tasks after picking them up. |
| **Timer Task Scheduling Latency** | How far the timer queue's **ack level** is behind its read position, as a histogram across shards (`shardinfo_scheduled_queue_lag`, filtered to `task_category="timer"`). This is the cluster-wide view of the same measurement **Scheduled Queue Lag per Pod** breaks out by pod. It is **not** how late an individual timer fired: the ack level is held by the oldest timer task that has not completed, so one stuck task raises this on its own while every other timer runs on time. What a raised value does mean is that no timer rows at or above that position are being deleted, for every namespace on the affected shards. Uses a fixed `[11m]` rate window for the same reason as the two per-pod lag panels — the metric is emitted once per shard every ~5 minutes, and a shorter window rarely catches two consecutive points, so `histogram_quantile` returns NaN and the panel reads "No data". Two reading traps: it has a structural floor, because the reader always reads ahead of now (an idle cluster with zero workflows still reports several hundred seconds — take a quiet-cluster reading as your zero), and it saturates at 1000s (16.7 min), the top histogram bucket, so a flat line at the top means "at least that, possibly far more". Backs alert 38. |
| **Timer Tasks Processed by Type** | The same timer task processing attempts as **Total Timer Tasks Processed** (`task_requests`), for the selected namespace only and split by timer type (`operation`). Use it to tell which kind of timer makes a spike. `TimerActiveTaskUserTimer` is timers set in workflow code (sleeps and timers). `TimerActiveTaskWorkflowBackoffTimer` is start timers: a start delay, a cron schedule, or the wait before a workflow retry run. `TimerActiveTaskWorkflowTaskTimeout` and `TimerActiveTaskActivityTimeout` are timeout **checks**: the history service creates them for workflow tasks and activities and processes each one even when the task has already finished, so a high rate there is normal and does not mean tasks are timing out (sticky fallbacks are on **Workflow Task Schedule-to-Start Timeouts (sticky fallback)**). `TimerActiveTaskDeleteHistoryEvent` is retention deletes. A spike on one type at the same clock time every cycle means many timers of that type are set for the same moment. Counts attempts, so retries during throttling inflate it. Honours `$namespace`, unlike **Total Timer Tasks Processed**. Empty when no timers fire in the selected namespace. |
| **Timer Task Delay After Due Time by Type** | How long after its due time each kind of timer task finished, at the selected percentile (`task_latency_queue`), next to **Timer Tasks Processed by Type**. For `TimerActiveTaskActivityTimeout` this is how late the server checked activity timeout deadlines, heartbeat deadlines included. **A late check never times anything out early**: it only gives activities more time, so dead workers are noticed later. Timer runs that found nothing to do are not counted. Heartbeat timeouts under 1s are checked about once a second at most. Measured on a test cluster: about 0.24s at p99 normally, about 98s with a busy workflow and slow database writes. All server versions. |

---

### 11. Workflow Stats

Tracks workflow completion outcomes and limit exceeded events.

| Panel | Description |
|---|---|
| **Workflow Success** | Rate of successfully completed workflow executions for the selected namespace. |
| **Workflow Cancel** | Rate of cancelled workflow executions. |
| **Workflow Failed** | Rate of failed workflow executions. Turns red at any non-zero value. |
| **Workflow Timeout** | Rate of workflow executions that timed out, indicating they exceeded their configured execution timeout. |
| **Workflow Terminate** | Rate of workflow executions that were explicitly terminated. A high rate may indicate operator intervention or automated termination policies. |
| **Workflow Continued As New** | Rate of workflow executions that continued as new. A normal pattern for long-running workflows to reset their history size. |
| **Workflow Limit Exceeded** | Rate of workflow tasks failed because they would exceed internal Temporal limits: `wf_too_many_pending_activities` (default limit: 2,000), `wf_too_many_pending_child_workflows` (default: 1,000), `wf_too_many_pending_cancel_requests` (default: 500). These limits exist to protect cluster stability. |
| **Blob Size Errors** | Rate of requests failed because a payload exceeded the configured blob size limit (`BlobSizeLimitError`). Any value above zero indicates SDK-side payloads that are too large and should be moved to external storage. |

---

### 12. Workflow History, State and Payload Sizes

Tracks the size of workflow execution history, event counts, mutable state, and payload sizes. Use this group to identify workflows with growing history or oversized payloads that could impact cluster performance.

| Panel | Description |
|---|---|
| **Workflow History Size** | P-selected percentile of workflow execution history size in bytes by namespace. Workflows approaching the history size limit (default: 50MB error, 10MB warning) should be refactored to use continue-as-new. |
| **Workflow History Event Count** | P-selected percentile of the number of events in workflow execution history by namespace (`history_count` metric). Workflows approaching the event count limit (default: 51,200 events) should use continue-as-new. |
| **Mutable State Size** | P-selected percentile of the mutable state size in bytes, emitted on every read and write. Includes all pending activities, timers, child workflows, signals, and other in-flight state. Large mutable state increases per-operation DB write size and workflow lock hold time. |
| **Persisted Mutable State Size** | P-selected percentile of the mutable state size emitted only on DB writes. A more focused view of the DB write cost per execution update, not inflated by read operations. |
| **Event Blob Size** | P-selected percentile of individual workflow history event blob sizes. Large event blobs (e.g. from large activity inputs or results stored in history) increase the cost of history appends and reads. |
| **Search Attributes Size** | P-selected percentile of search attributes payload size. Large payloads increase visibility indexing costs. |
| **Memo Size** | P-selected percentile of workflow memo payload size. Large memos increase the size of workflow metadata stored in the persistence layer. |
| **Heartbeat Details Size** | Activity heartbeat details accepted by History (`activity_payload_size`, operation `RecordActivityTaskHeartbeat`): total bytes per second, and the average per heartbeat call. Heartbeat details are **not part of the event history**: they are stored in the activity's record (part of the workflow's mutable state) and **rewritten on every heartbeat**, so large details make every heartbeat write bigger. The average is per call, so it reads low when many heartbeats carry no details. Per namespace only (no activity type label). Details over the blob size error limit (2 MB by default) are rejected and show on **Blob Size Errors**. Empty below server v1.30.0 and when activities send no details. |

---

### 13. Matching Task Queue Info

Focuses on matching task queue latencies and throttling. Can be useful among other things for managing task queue partitions if needed. For a detailed guide on when and how to adjust partitions, see the [Changing Task Queue Partitions playbook](../../../playbooks/change-task-queue-partitions.md).

| Panel | Description |
|---|---|
| **Async Match Latency** | Time from task creation to worker pickup for tasks that could not be sync-matched and had to wait in the queue. High values with healthy workers indicate matching is the bottleneck — consider increasing task queue partitions. If workers are unhealthy, fix worker provisioning first. |
| **Sync Match Latency** | Latency for tasks that were directly matched to a waiting poller within the sync match window. Low sync match latency alongside high async match latency indicates workers are present but matching partitions are overwhelmed. |
| **Task Write Throttle Count** | Rate of matching falling behind writing tasks to persistence. This is often caused by insufficient workers (low sync match rate) rather than partition count — check Schedule to Start Latencies and worker health first before increasing partitions. |

---

### 14. SDK Workers Info

Tracks many metrics useful for troubleshooting SDK workers, including task dispatch latencies, task backlogs, timeouts, and sync match rates.

| Panel | Description |
|---|---|
| **Schedule to Start Latencies** | Latency from when a task is scheduled to when it is picked up by an SDK worker poller, by task type and operation. High values are the primary indicator of insufficient worker provisioning. Thresholds: 200ms orange, 1s red. |
| **Tasks Persisted to DB (can indicate task backlog)** | Rate of `CreateTasks` persistence requests. When tasks cannot be dispatched to a worker within the sync match window (default 500ms), they are persisted as a backlog. A sustained increase indicates workers are not keeping up with the task dispatch rate. |
| **Sync Match Latency** | Sync match latency by operation on the Matching service. Sync match dispatches tasks directly to a waiting poller within the sync match duration. A high sync match rate with low latency indicates healthy worker connectivity. |
| **Activity Heartbeat Timeout (Final Attempt)** | Activity heartbeat timeouts per second (`heartbeat_timeout`). Renamed from **Activity Heartbeat Timeout** in v2.36.0. Counts a timeout only when it **ended the activity**: no retry left (maximum attempts reached, the next attempt would pass the schedule-to-close deadline, or the timeout is non-retryable). That is the timeout the workflow receives as a failure. **While an activity is still retrying, this panel does not move**; see the **(Every Attempt)** panel next to it. Empty is normal when activities succeed on a retry. Heartbeat timeouts are not only crashed workers: a busy worker, rate limits or a slow server delay heartbeats too. |
| **Activity Heartbeat Timeout (Every Attempt)** | Activity heartbeat timeouts per second. Counts **every attempt** that hit the timeout, retried or not, by activity type (`activity_task_timeout`). With the default retry policy (no attempt limit) this is where these timeouts show at all. Counts the same timeout again when the database write that records it fails and is retried (measured 8 counts for 1 timeout), so it can read high during database trouble. Empty below server v1.29.0. |
| **Activity StartToClose Timeout (Final Attempt)** | Activity StartToClose timeouts per second (`start_to_close_timeout`). Renamed from **Activity StartToClose Timeout** in v2.36.0. Counts a timeout only when it **ended the activity**: no retry left (maximum attempts reached, the next attempt would pass the schedule-to-close deadline, or the timeout is non-retryable). That is the timeout the workflow receives as a failure. **While an activity is still retrying, this panel does not move**; see the **(Every Attempt)** panel next to it. Empty is normal when activities succeed on a retry. |
| **Activity StartToClose Timeout (Every Attempt)** | Activity StartToClose timeouts per second. Counts **every attempt** that hit the timeout, retried or not, by activity type (`activity_task_timeout`). With the default retry policy (no attempt limit) this is where these timeouts show at all. Counts the same timeout again when the database write that records it fails and is retried (measured 8 counts for 1 timeout), so it can read high during database trouble. Empty below server v1.29.0. |
| **Activity ScheduleToStart Timeout** | Activity tasks that waited longer than their `ScheduleToStart` timeout for a worker. A ScheduleToStart timeout is never retried, so every one ends the activity: this panel is both the final and the every-attempt count. A high rate is a strong signal that workers are not polling fast enough to pick up activity tasks in time. |
| **Activity ScheduleToClose Timeout** | Activity `ScheduleToClose` timers that fired (`schedule_to_close_timeout`); always final. When a retry is skipped because the next attempt would pass the schedule-to-close deadline, the history event says ScheduleToClose but the count goes to the timeout type that fired (StartToClose or Heartbeat). All server versions. |
| **Workflow Task StartToClose Timeouts per Namespace (sticky tq)** | Rate of workflow task `StartToClose` timeouts on sticky task queues. Typically indicates sticky workers restarting or being overwhelmed. |
| **Workflow Task Schedule-to-Start Timeouts (sticky fallback)** | Rate of workflow task `ScheduleToStart` timeout timers firing (metric `schedule_to_start_timeout`, operation `TimerActiveTaskWorkflowTaskTimeout`). A workflow task placed on a sticky task queue that no sticky worker picks up within the sticky ScheduleToStart timeout — server default **5s** — fires this timer and is rescheduled onto the workflow's normal task queue. Normal-queue workflow tasks carry no ScheduleToStart timeout, so this isolates the sticky fallback. Sustained non-zero values mean sticky workers are absent, restarting, or too slow to poll; read alongside **Schedule to Start Latencies**. Note: the separate matching-side fast path (`StickyWorkerUnavailable`, returned after the ~10s `stickyPollerUnavailableWindow` with no sticky poller) has no dedicated counter, so it is not directly graphable. |
| **Approximate Task Backlog** | Approximate number of tasks waiting in the Matching service queue, by namespace and task type. A growing backlog is a key signal for worker scaling decisions. Needs `metrics.breakdownByTaskQueue` and `metrics.breakdownByPartition` both on for the task queue. Both are on by default, and the production baseline files turn both off. Where either one is off, a matching pod started after the change reports no backlog, so the panel is empty. A matching pod that was already running when they were turned off keeps showing its last value as a flat line until the pod restarts. After turning them back on, restart the matching pods one at a time. Until then, a task queue partition that loaded while they were off reports its backlog under one shared series (`taskqueue="__omitted__"`), and the value is wrong. |

---

### 15. Pollers

Tracks the number of concurrent long-poll requests from SDK workers to the Frontend service, reflecting how many workers are actively waiting for tasks.

| Panel | Description |
|---|---|
| **Total Concurrent Pollers** | Total number of concurrent long-poll (pending) requests on the Frontend service for the selected namespace. A sudden drop to zero means all workers have disconnected. |
| **Max Concurrent Pollers per Frontend Pod** | Maximum number of concurrent long-poll requests per frontend instance. Useful for identifying uneven poller distribution across frontend instances, which may indicate load balancer misconfiguration. |

---

### 16. Visibility

Tracks the performance and availability of the Temporal Visibility store, which powers workflow search and listing APIs. Backed by either Elasticsearch or a SQL database. When dual visibility is enabled, the store-level panels split by `visibility_index_name` to distinguish primary from secondary store health — the label value is the SQL database name or the Elasticsearch index name, whichever you configured.

Each panel below is marked with the store types it applies to. Panels marked **Elasticsearch only** rely on metrics that a SQL visibility store never emits, and will be empty on a SQL cluster.

Under dual visibility, note which metric family a panel is built on. Only the
`visibility_persistence_*` family carries the `visibility_index_name` label, so
only those panels can tell you **which** of the two stores is involved. Every
`elasticsearch_bulk_processor_*` panel is store-blind — the bulk processor tags
its metrics with the operation and HTTP status but not the index, so both
stores report into one series. Use the ES panels for *how* a store is failing
and **Visibility Errors by Type per Store** for *which*.

Full operational procedures for running two stores — failure scenarios, recovery, moving reads and writes between stores, and the permanent-data-loss window — are in the [Dual Visibility playbook](../../../playbooks/dual-visibility.md).

| Panel | Stores | Description |
|---|---|---|
| **Visibility Latencies per Operation** | SQL + ES | Latency of visibility tasks on the History service broken down by operation at the selected percentile. High values affect the freshness of workflow search results and the performance of list/search APIs. |
| **Visibility Availability** | SQL + ES | Percentage of visibility-related service requests that succeeded, shown as a gauge. Covers `ListWorkflowExecutions`, `CountWorkflowExecutions` and similar. Thresholds: 99% green, 95% orange. |
| **Visibility Task End-to-End Latencies** | SQL + ES | End-to-end queue latency for visibility tasks — from when a task is generated to when it is processed. High values mean workflow state changes are taking longer to appear in visibility search results. **On Elasticsearch, about 0.5 s at p50 and 1 s at p99 is normal:** the history service sends visibility writes in batches once a second (`worker.ESProcessorFlushInterval`, 1s default), so each write waits up to a second for the next send. That wait, not Elasticsearch, is most of the value (measured on a low-load test cluster, where Elasticsearch itself took 1–6 ms). A SQL store has no such wait. |
| **Visibility Task Processing by Operation** | SQL + ES | Processing latency of individual visibility tasks broken down by operation. Isolates the time spent in the visibility write itself, separate from time spent waiting in the queue. |
| **Visibility Write Request Rate per Store** | SQL + ES | Rate of visibility persistence **write** requests split by `visibility_index_name` and operation. A flat line on one store while the other continues means that store has stopped receiving writes — either it is down or the write mode changed. **Both** lines flat at zero while `task_errors_internal` rises means `system.secondaryVisibilityWritingMode` holds an invalid value. |
| **Visibility Write Error Rate per Store** | SQL + ES | Rate of visibility persistence errors split by `visibility_index_name` and operation. **This counts only a subset of errors** — it excludes timeouts, rate-limit rejections, not-found and invalid-argument. A flat line here is not proof of health; pair it with **Visibility Errors by Type per Store**. Orange > 0.1 req/s, red > 1 req/s. |
| **Visibility Write Latency per Store** | SQL + ES | Selected percentile write latency per store, split by `visibility_index_name` and operation. Divergence between the two stores indicates one is under pressure or recovering. **On Elasticsearch, about 0.5 s at p50 and 1 s at p99 is normal:** the history service sends visibility writes in batches once a second (`worker.ESProcessorFlushInterval`, 1s default), so each write waits up to a second for the next send. That wait, not Elasticsearch, is most of the value (measured on a low-load test cluster, where Elasticsearch itself took 1–6 ms). A SQL store has no such wait. Orange > 3s, red > 5s. |
| **Visibility Read Request Rate per Store** | SQL + ES | Rate of visibility **read** requests (list, count, describe) split by store and by the service issuing them. The write panels filter to the History service, so this is the only view of the read path. Shows which store is actually serving reads: only the primary by default, moving to the secondary for namespaces where `system.enableReadFromSecondaryVisibility` is set. Both stores reporting reads at once means `system.visibilityEnableShadowReadMode` is on. |
| **Visibility Read Error Rate per Store** | SQL + ES | Rate of visibility read errors per store, operation and service. Read failures happen on frontend, matching and worker — **not** History — so alerts 059a/059b/059c never fire on them. This is the only place a broken workflow list shows up per store. Orange > 0.1 req/s, red > 1 req/s. |
| **Visibility Read Latency per Store** | SQL + ES | Selected percentile read latency per store. Use before moving reads to a store: enable shadow read mode so the candidate store receives a copy of real read traffic, then compare the two lines. Orange > 3s, red > 5s. |
| **Visibility Errors by Type per Store** | SQL + ES | **Every** visibility error, split by store and `error_type`. Strictly wider than the Write Error Rate panel. Values are the Go error type with dots replaced by underscores: `serviceerror_Unavailable` = store unreachable or rejecting; `serviceerror_ResourceExhausted` = throttled; `persistence_TimeoutError` = an Elasticsearch write never confirmed within `worker.ESProcessorAckTimeout`. The short forms match nothing. `persistence_TimeoutError` appears on **neither** the Write Error Rate panel nor the ES Bulk Processor Errors panel, so this is the only place a hung Elasticsearch shows up. Orange > 0.1 req/s, red > 1 req/s. |
| **Visibility Rate Limit Rejections per Store** | SQL + ES | Requests rejected for being over a limit, split by store and cause. Cause `PersistenceLimit`: Temporal's own visibility rate limiters rejected the request. Cause `SystemOverloaded` (Elasticsearch only, v1.32.0+): Elasticsearch itself rejected a read because it had more requests than it could handle; this is not a sign that a visibility persistence limit is too low. Budgets are `system.visibilityPersistenceMaxWriteQPS` and `system.visibilityPersistenceMaxReadQPS` (both 9000 default), applied **per store**. Absent from the Write Error Rate panel. Empty is normal on a healthy cluster. Orange > 0.1 req/s, red > 1 req/s. |
| **Visibility Task Retry Depth (approaching DLQ)** | SQL + ES | Deepest attempt count reached by visibility tasks, from the `task_attempt` histogram. Every task records its attempt count on completion, so a healthy cluster reads **about 1 and is not empty** — the signal is the line climbing. At `history.TaskDLQUnexpectedErrorAttempts` (70 default, roughly 70 minutes) the task is dead-lettered and its record stops being written. Thresholds mark 30 and 70, but buckets step 1/2/5/10/20/50/100 so readings are coarse and the thresholds trigger on the bucket above. Cluster-wide — ignores `$namespace`. |
| **Visibility Tasks Dead-Lettered by Task Type** | SQL + ES | Visibility tasks written to the history task DLQ, split by task type. Above zero means those tasks gave up retrying — on **Elasticsearch** the buffered document may still have been indexed after recovery, so verify against the store before assuming loss (on SQL there is no buffer and the write really did not land). A dropped `Start` or `Upsert` is rebuilt by the workflow's next visibility write; a dropped `CloseExecution` never is, and a dropped `DeleteExecution` leaves a record that outlives its workflow. Recover with `tdbg dlq read` / `merge --dlq-type visibility`. Narrower than the Dead-Lettered Tasks panels in group 20, which blend visibility with retention and workflow-task-timeout operations. Reads `task_terminal_failures`, not `dlq_writes`: `dlq_writes` only carries the `operation` label from server **v1.32.0**, so an operation-filtered query on it returns nothing on older servers. `task_terminal_failures` carries `operation` on every version and records the same moment. With `history.TaskDLQEnabled` off, though, nothing reaches this panel at all: a corrupt or otherwise non-retryable task is dropped and marked complete, counted by `task_errors_corruption` instead, and a task failing with unexpected but retryable errors is never dead-lettered — it retries with no limit. Zero here does not mean nothing is being abandoned. |
| **Visibility Task Failures & Internal Errors** | SQL + ES | Unexpected errors processing visibility tasks. `task_errors_internal` rising while the Write Request Rate panel sits at zero on **both** stores is the signature of an invalid `system.secondaryVisibilityWritingMode` value. It counts attempts, so it falls back to zero once tasks are dead-lettered even though writes stay broken — the durable signals are a flat Write Request Rate on both stores and new workflows never appearing — only `off`, `on` and `dual` are accepted, and anything else is rejected before either store is touched, so no `visibility_persistence_*` error metric fires. Reads keep working, so the cluster looks healthy. |
| **ES Bulk Processor Errors by HTTP Status** | **Elasticsearch only** | Bulk write failures by the HTTP status Elasticsearch returned. `0` = Elasticsearch **gone** (address stopped resolving or refused), `429` = overloaded, `400` = mapping problem, `404` = index does not exist (never self-recovers). **Stays empty when Elasticsearch is reachable but hung** — the bulk never completes so no status is recorded; use Visibility Errors by Type per Store for that case. Carries no store label, so two ES stores cannot be told apart here. |
| **ES Bulk Processor Queue Depth** | **Elasticsearch only** | Documents waiting inside the bulk processor after each flush. Climbing means the processor cannot keep up: handing a document over blocks once it is busy, stalling History's visibility workers. Tune `worker.ESProcessorBulkActions` / `BulkSize` / `FlushInterval` / `NumOfWorkers` — read by **History** despite the `worker.` prefix, and all four need a History restart. Carries no store label, so under dual visibility the two ES stores cannot be told apart here. |
| **ES Write Confirm Latency vs Ack Timeout** | **Elasticsearch only** | Time from handing a document to the bulk processor until Elasticsearch confirms the write. The red line marks `worker.ESProcessorAckTimeout` (30s default); anything reaching it fails the task as a timeout, which does **not** appear on the Write Error Rate panel but does count toward the 70-attempt DLQ threshold. Carries no store label, so under dual visibility the two ES stores cannot be told apart here. **On Elasticsearch, about 0.5 s at p50 and 1 s at p99 is normal:** the history service sends visibility writes in batches once a second (`worker.ESProcessorFlushInterval`, 1s default), so each write waits up to a second for the next send. That wait, not Elasticsearch, is most of the value (measured on a low-load test cluster, where Elasticsearch itself took 1–6 ms). **ES Write Latency Breakdown** splits this time into its steps. Orange > 10s, red > 30s. |
| **ES Write Latency Breakdown** | **Elasticsearch only** | The confirm latency above, split into the steps a visibility write goes through in the history service's batch sender, at the selected percentile (log scale): **1.** hand-off to the batch sender (`elasticsearch_bulk_processor_wait_add_latency`), normally near zero; **2.** waiting for the next batch send (`..._wait_start_latency`), 0–1 s on a healthy cluster; **3.** from the send until Elasticsearch confirms (`..._commit_latency`), network plus Elasticsearch; **4.** the time Elasticsearch itself reports for the whole batch (`..._bulk_request_took_latency`). Steps 1–3 add up to the confirm latency. **Reading it:** step 2 high with 3 and 4 flat is normal batching; 3 and 4 rising together means Elasticsearch is slowing down; 3 rising with 4 flat puts the extra time on the network or HTTP side (reasoning, not tested under pressure). **Step 1 is not a live alarm:** it is recorded only after the hand-off returns, so while Elasticsearch is unreachable it shows nothing new and the long values appear once Elasticsearch is back — use `persistence_TimeoutError` on **Visibility Errors by Type per Store** for a hung Elasticsearch. Healthy values on a low-load test cluster: step 3 about 2–3 ms p50 / 9–16 ms p99, step 4 about 1 ms p50 / 6–7 ms p99. No thresholds. The smallest bucket is 1 ms, so a step that is really near zero (usually step 1) reads just under 1 ms at high percentiles. Step 4 needs server **v1.21.0** or later. History service only, whole cluster (ignores `$namespace`); carries no store label, so under dual visibility both ES stores report into the same lines. |

---

### 17. Worker Registry (In-memory)

Tracks the matching service's in-memory worker heartbeat cache — registrations, evictions, capacity utilization, and activity slot usage. The registry is rebuilt from incoming worker heartbeats; a matching service restart means zero entries until workers re-heartbeat. Each matching instance has its own independent registry with no cross-host synchronization.

| Panel | Description |
|---|---|
| **Workers Added** | Rate of new workers being registered in the registry (first heartbeat seen for a worker instance key). A sustained high rate alongside a high removed rate may indicate workers crash-looping. |
| **Workers Removed** | Rate of workers removed from the registry across all causes: `SHUTDOWN` status heartbeat, TTL expiry (default 5m without a heartbeat), and capacity-based eviction. |
| **Percentile of Num of Cached Entries** | Estimated number of worker entries in the registry at the selected percentile across matching instances. Derived as `capacity_utilization × 1,000,000`, which assumes the default `matching.workerRegistryMaxEntries = 1,000,000`. If that config has been changed, values will be off by a proportional factor. |
| **Percentile of Cache Utilization** | Registry capacity utilization as a percentage at the selected percentile across matching instances. Threshold lines: 80% orange, 100% red. A value above 100% means the registry is temporarily over `maxItems`, blocked from eviction by `minEvictAge` (default 1m). Sustained > 100% warrants increasing `matching.workerRegistryMaxEntries` or decreasing `matching.workerRegistryMinEvictAge`. |
| **Workers - Number of Activity Slots Used** | Distribution of activity slots currently in use per worker at the selected percentile. Only emitted by workers that include `ActivityTaskSlotsInfo` in their heartbeat — older SDK versions may not populate this field. |

---

### 18. Cluster Replication

Tracks metrics related to multi-cluster replication from the **active cluster's perspective** — task generation, send throughput, and stream health toward standby clusters. This group is only relevant when running Temporal in a multi-cluster configuration with active replication between clusters.

> **Standby-side monitoring:** This section shows what the active cluster is sending. To monitor replication fidelity and readiness from the standby side — including lag, DLQ depth, standby task retries, and failover readiness — use the dedicated [Temporal Standby Cluster — Replication Health](#related-resources) dashboard.

> **Two different DLQs, do not confuse them.** The **history task DLQ** parks a history task that has failed processing (governed by `history.TaskDLQEnabled` and `history.TaskDLQUnexpectedErrorAttempts`); it is covered by the [History Task DLQ / Terminal Failures](#20-history-task-dlq--terminal-failures) row. The **replication task DLQ** parks a replication task that failed to apply (governed by `history.ReplicationTaskProcessorErrorRetryMaxAttempts`, default 80) and is covered by **Replication DLQ Non-Empty and Enqueue Failures** in this row. Neither is Cassandra-only — both are implemented for PostgreSQL, MySQL and SQLite as well. Earlier versions of this dashboard labelled the replication panel "⚠️ Cassandra Only" and described it as the history task DLQ; both were wrong and were corrected in v2.21.0.

| Panel | Description |
|---|---|
| **Replication Task Throughput** | Rate of replication tasks received, applied, failed, and skipped on a single panel. **On streaming replication, the default (`history.enableReplicationStream: true`), the server does not emit the applied series, so that line is always empty:** compare received with failed and skipped instead. Applied is emitted only by pull-based replication. A sustained failed rate indicates replication processing problems. |
| **Backfill and Duplicate Events** | Rate of backfill replication tasks processed and duplicate replication events detected. Backfill is used to catch up after replication lag. A sustained high duplicate rate outside of failover may indicate a replication loop. |
| **Send and Recv Backlog** | Average backlog depth on both the sender and receiver sides. **The send backlog series is emitted only by pull-based replication (`history.enableReplicationStream: false`) and is always empty on streaming replication, the default.** The receive backlog works on both: a growing receive backlog means this cluster is receiving tasks faster than it can apply them. |
| **Tasks Fetched per Batch and Attempts per Task** | Average tasks fetched per batch and average attempts per task. **Tasks fetched is emitted only by pull-based replication and is always empty on streaming replication, the default.** Attempts per task works on both: a high value indicates tasks are repeatedly failing and being retried. |
| **Replication Latencies** | End-to-end, send, queue, processing, and transmission latencies at the selected percentile on a single panel. End-to-end latency is the primary replication health SLO metric. |
| **Backfill Latency** | Latency of replication backfill task processing. High values indicate the cluster is struggling to catch up on historical replication tasks. |
| **Replication Errors by Type** | Rate of replication task errors broken down by error type. Useful for diagnosing specific causes of replication failures. |
| **Stream Health** | Rate of stream-level signals: `replication_stream_stuck` (most critical — stream has stopped making progress), `replication_stream_error`, `replication_stream_panic`, and `replication_stream_channel_full` (buffer pressure). Any non-zero value on stream stuck warrants immediate investigation. |
| **Sender Rate Limit Latency** | Time spent waiting on a server-side limiter before sending a **low-priority** replication task (`history.ReplicationEnableRateLimit`, default `true`). In every release through v1.32.2 that limiter lets every task through at once, so the panel reads near zero, and it is empty when no low-priority task is sent. Through v1.32.2, force-replication backfill is sent as high priority whenever transition history is on (the default from v1.30.0), so low-priority sends are rare. The per-stream sender limits, `history.ReplicationStreamSenderHighPriorityQPS` and `history.ReplicationStreamSenderLowPriorityQPS` (default 100 tasks per second per stream each), **apply only when `history.EnableReplicationTaskTieredProcessing` is `true`**; with it `false`, the default, nothing limits the send rate (measured on a two-cluster test bed: about 600 tasks per second over 4 streams). Neither is measured here. |
| **Replication Task Generation and Load Latency** | Generation latency measures the time from a workflow event to replication task creation. Load latency measures the persistence schedule-to-start for replication tasks. High values here indicate the active cluster is slow to produce replication tasks, which contributes to end-to-end replication lag. |
| **Outlier Namespaces** | Namespaces that are disproportionately contributing to replication problems. Useful for isolating a single namespace as the root cause of broader replication degradation. |
| **Replication DLQ Non-Empty and Enqueue Failures** | The **replication** task DLQ — where a replication task lands after failing to apply `history.ReplicationTaskProcessorErrorRetryMaxAttempts` times (default 80). Not the history task DLQ, and not Cassandra-only. Two series on two different windows, because the metrics behave differently. `Enqueue failures/s` (`replication_dlq_enqueue_failed`) is a rate: the task failed all retries **and** could not be written to the DLQ, so it is not preserved for inspection — more severe than landing in the DLQ, and because the write retries indefinitely this climbs fast while it lasts. `Non-empty observations (11m)` (`replication_dlq_non_empty`) is an **increase**, not a gauge: the metric is a counter incremented by a periodic check that finds a non-empty DLQ, running roughly every 5 minutes per shard per source cluster with full jitter. A short window reads zero at random, so it uses a fixed `[11m]`; and because it is an increase rather than a running total it returns to zero once the DLQ drains. Above zero means something is in the DLQ now. Inspect and replay with `tdbg dlq`. |
| **Replication Tasks Sent per Second by Task Type** | Replication tasks this cluster sends to each remote cluster, per second, by task type (`replication_tasks_send`, without the status messages). Only a cluster that is the active cluster for at least one namespace with another cluster in its cluster list sends anything; a cluster that is the standby for every replicated namespace shows nothing. The rate follows workload: each workflow update in such a namespace produces one or more tasks. The `to_cluster` label is the remote cluster's initial failover version (`initialFailoverVersion` in its cluster metadata), not its name. Empty while a remote cluster is down or not connected. Streaming replication only (the default). |
| **Replication Streams Received from Each Remote Cluster** | Status messages this cluster sends back on the replication streams it receives from each remote cluster (`replication_tasks_send{operation="SyncWatermark"}`). Each stream sends one about every second (`history.ReplicationStreamSyncStatusDuration`, default 1s) whether or not anything is replicated, so a steady line means the streams from that remote cluster are connected; with equal shard counts it reads about this cluster's shard count. **A line falling to zero means this cluster is not receiving from that remote cluster**, most often because it is down. While that lasts this cluster also cannot deliver replication tasks to it, so it keeps every task the remote cluster has not acknowledged and its replication task table grows. The label is the remote cluster's initial failover version. If a history service instance restarts while the remote cluster is unreachable, the series is not recreated and the line disappears instead of reading zero. Alert 93 fires on this panel. Measured on a two-cluster test bed (v1.31.0): one message per shard per second while connected, zero once the remote cluster was stopped. |
| **Replication Task Cleanup Runs and Failures** | How often this cluster deletes replication tasks that every connected remote cluster has acknowledged (`replication_task_cleanup_count`), and how often the delete fails (`replication_task_cleanup_failed`). Each shard checks every `history.ReplicationTaskProcessorCleanupInterval` (default 1m) and records a run only when there is something new to delete, so on a cluster that sends replication tasks the runs line reads about the shard count divided by 60. When a history service instance starts, each shard it owns records one run within about a minute, so a short burst of about that many runs is normal after a restart (about 1,800 in one minute on a 2,048-shard test cluster). **Zero runs on its own is not a fault**: a cluster that sends no replication tasks has nothing to delete. Zero runs while workflows are updated in replicated namespaces, with **Replication Streams Received from Each Remote Cluster** at zero, means a remote cluster has stopped acknowledging and replication tasks are being kept. A remote cluster that is down does not show as failures; cleanup simply does not run. |

---

### 19. Authorization

Tracks authorization-related metrics including denied requests, authorization system failures, and latency of authorization checks. Only relevant when an authorization plugin is configured on the cluster.

| Panel | Description |
|---|---|
| **Unauthorized Requests** | Rate of requests denied by the authorization system, broken down by namespace and operation. Means auth worked and said no. A sustained rate may indicate misconfigured permissions or clients using incorrect credentials. |
| **Authorization System Failures** | Rate of authorization system failures (e.g. plugin crash, misconfiguration, network failure to an external auth service). This is distinct from a request being denied and is **the more urgent signal**. Turns red at any value above zero. |
| **Authorization Check Latency** | Latency of authorization checks by operation at the selected percentile. High auth latency adds directly to end-to-end API latency. Thresholds: 300ms orange, 500ms red. |

---

### 20. History Task DLQ / Terminal Failures

Surfaces history tasks being sent to the **history task DLQ** under database stress. When a history task fails processing with *unexpected* errors (`context deadline exceeded` / `context canceled`, e.g. during a DB outage) it accumulates attempts toward `history.TaskDLQUnexpectedErrorAttempts` (default 70 ≈ 1h); on crossing that, or on a terminal/corruption error, the task is written to the DLQ (`history.TaskDLQEnabled`, default true), removed from the active queue, and **not auto-retried**. For activity retry/timeout timers this strands the activity until an operator redrives the DLQ (`tdbg dlq merge --dlq-type 2`) or pause/unpauses the activity. For a user timer or a workflow start timer (start delay, cron, workflow retry) the timer never fires again, so the workflow stays asleep until the DLQ is redriven. The mechanism is DB-agnostic (Cassandra and SQL alike) and on by default.

**Not all DLQ writes indicate a problem — filter by `operation`.** Visibility, retention (`DeleteHistoryEvent`), and workflow-task-timeout writes do not strand a running execution (WFT timeouts are covered by alerts 56/76). Only the execution-stranding types (activity retry/timeout timers, user timers, workflow start timers, activity/workflow-task dispatch) mean stuck work — that subset is what alert 80 pages on. Rate-limit rejections (`ResourceExhausted`) are *excused* and never reach the DLQ; they are retried with no loss.

| Panel | Description |
|---|---|
| **Dead-Lettered Tasks — Execution-Stranding (page-worthy)** | `task_terminal_failures` filtered to the stranding `operation` types (`ActivityRetryTimer`, `ActivityTimeout`, `UserTimer`, `WorkflowBackoffTimer`, transfer `Activity`/`WorkflowTask`; Active + Standby). Any non-zero rate = permanently stranded work until DLQ redrive, or activity pause/unpause for activity tasks. User timers and workflow start timers were added in v2.32.0. Backs essential alert 80. Reads `task_terminal_failures`, not `dlq_writes`: `dlq_writes` only carries the `operation` label from server **v1.32.0**, so an operation-filtered query on it returns nothing on older servers. `task_terminal_failures` carries `operation` on every version and records the same moment. With `history.TaskDLQEnabled` off, though, nothing reaches this panel at all: a corrupt or otherwise non-retryable task is dropped and marked complete, counted by `task_errors_corruption` instead, and a task failing with unexpected but retryable errors is never dead-lettered — it retries with no limit. Zero here does not mean nothing is being abandoned. |
| **Dead-Lettered Tasks — Informational** | `task_terminal_failures` for visibility / retention / WFT-timeout types. These do not strand executions; a trend of visibility/retention pipeline health, not page-worthy. Reads `task_terminal_failures`, not `dlq_writes`: `dlq_writes` only carries the `operation` label from server **v1.32.0**, so an operation-filtered query on it returns nothing on older servers. `task_terminal_failures` carries `operation` on every version and records the same moment. With `history.TaskDLQEnabled` off, though, nothing reaches this panel at all: a corrupt or otherwise non-retryable task is dropped and marked complete, counted by `task_errors_corruption` instead, and a task failing with unexpected but retryable errors is never dead-lettered — it retries with no limit. Zero here does not mean nothing is being abandoned. |
| **Task Terminal Failures (all DLQ paths)** | `task_terminal_failures` — rate of tasks marked terminally failed and sent to the DLQ across all three paths (70-attempt threshold, terminal/corruption, and `history.TaskDLQErrorPattern` regex match). |
| **Leading Indicator — Unexpected Errors on Stranding Task Types** | `task_errors` on the stranding `operation` types. These accumulate toward the 70-attempt threshold before dead-lettering, so a sustained climb here is the early warning during a DB outage/overload window — before any DLQ write occurs. |
| **Dead-Letter Queue Depth by Category** | `dlq_message_count` by `task_category` — how many messages are **sitting** in each dead-letter queue right now. Every other panel in this group is a *rate*, and a rate reads zero once dead-lettering stops, so a queue that filled months ago and has been quiet since is invisible on all of them. This is the only panel that shows an existing backlog. The gauge refreshes every **3 hours** and is emitted only by the history host owning **shard 1**, so it is a staircase and gaps when that host restarts. |
| **Task Retry Depth — Stranding Types (approaching DLQ)** | `task_attempt` for the execution-stranding operation types — the companion to **Visibility Task Retry Depth (approaching DLQ)** in group 16. Healthy clusters sit near 1; the signal is the line climbing toward `history.TaskDLQUnexpectedErrorAttempts` (70). Read it beside **Dead-Lettered Tasks — Execution-Stranding**: a line that climbs and then **resets with no dead-lettering** means tasks are being discarded and reloaded before they reach the threshold, so they retry forever instead of being parked — the queue's position stops advancing and its task table grows without bound. Buckets step 1/2/5/10/20/50/100, so readings are coarse. |
| **Visibility & Archival Tasks — Attempts, Completions, Errors by Task Type** | `task_requests`, `task_latency_count` and `task_errors` per visibility and archival task type (`operation`), as exact counts per interval. Use it after merging the visibility or archival DLQ: on server **v1.30.0 and later**, attempts that rise with no matching completions and no errors are tasks the server **dropped** because their workflow no longer exists. A dropped task writes nothing and leaves no log line, so this panel is the only place to see it; dropping is expected and harmless when the workflow was already deleted. **Below v1.30.0** a dropped task is counted as completed, so a drop cannot be seen here. A task **moved to the DLQ** also counts as one attempt and one completion at the moment it is moved, so a burst of errors followed by an equal number of completions is tasks going to the DLQ, not tasks succeeding. During a visibility or archival outage, attempts with errors and no completions mean the tasks are still failing. The counts subtract each counter from its value one interval earlier rather than using `increase()`, which never counts the first value of a new series and would hide the first completions after a merge; right after a history service restart, one interval can read low. Empty on an idle cluster. Cluster-wide — ignores the namespace variable. |

---

### 21. Archival Health

Detection surface for a **sustained archival-backend (S3 / GCS / custom provider) outage**. A dead backend fails every closed workflow's archival task; after `history.TaskDLQUnexpectedErrorAttempts` (default 70 ≈ 1h) each task is dead-lettered, and a large burst of DLQ writes can back-pressure the whole database (the single-partition history task DLQ serializes writes as lightweight transactions on Cassandra / row-locked transactions on SQL). Retention deletion also stalls, since it is chained after a successful archive. This group provides two primary detection signals plus context; full mechanism, detection queries, pause remediation, and recovery are in the **[Detecting & Recovering from an Archival Backend Outage playbook](../../../playbooks/detecting-recovering-archival-outage.md)**.

`archiver_archive_latency` carries a `status` tag with three values — `ok`, `err`, `rate_limit_exceeded` (verified in `service/history/archival/archiver.go`). Signal 1 uses `status="err"` so it excludes rate-limit rejections and reflects genuine backend failures. `task_terminal_failures` carries an `operation` tag whose archival value is `ArchivalTaskArchiveExecution`. Signal 2 reads it rather than `dlq_writes`, because `dlq_writes` only carries `operation` from server **v1.32.0** - on older servers an operation-filtered query on it returns nothing.

| Panel | Description |
|---|---|
| **Signal 1 — Archival Attempt Error Rate** | `archiver_archive_latency` with `status="err"` — rate of archival attempts to the configured backend that failed (excludes rate-limit rejections). The **earliest** signal of an outage; fires ~1h before failing tasks reach the DLQ. Backs essential alert 81. |
| **Archival Attempts by Status (ok / err / rate_limit_exceeded)** | `archiver_archive_latency` count by `status`. `ok`: archived. `err`: the archival store failed (Signal 1). `rate_limit_exceeded`: held back by `history.archivalBackendMaxRPS`. **`rate_limit_exceeded` with `ok` at zero means archival has stopped**, because `history.archivalBackendMaxRPS` is below the number of archival types turned on (2 with history and visibility archival), or `0`. Alert 81 does not fire for it, because it counts only `err`. A limit that is only too low makes archives wait instead, and shows on **Archive Time per History Pod**. See the [Archival Backend Outage playbook, section 3](../../../playbooks/detecting-recovering-archival-outage.md#3-detection). |
| **Signal 2 — History Task DLQ Writes & Write Failures** | `task_terminal_failures{operation="ArchivalTaskArchiveExecution"}` (archival tasks reaching the DLQ after 70 failed attempts) and `task_dlq_failures` (writes to the single-partition DLQ themselves failing — database distress). Backs essential alert 82. Reads `task_terminal_failures`, not `dlq_writes`: `dlq_writes` only carries the `operation` label from server **v1.32.0**, so an operation-filtered query on it returns nothing on older servers. `task_terminal_failures` carries `operation` on every version and records the same moment. With `history.TaskDLQEnabled` off, though, nothing reaches this panel at all: a corrupt or otherwise non-retryable task is dropped and marked complete, counted by `task_errors_corruption` instead, and a task failing with unexpected but retryable errors is never dead-lettered — it retries with no limit. Zero here does not mean nothing is being abandoned. |
| **Archival Errors by Type (non-retryable vs transient)** | `history_archiver_archive_non_retryable_error` / `_transient_error` and the `visibility_archiver_archive_*` equivalents. Non-retryable (e.g. bad endpoint / DNS NXDOMAIN) = a hard, sustained outage; transient (timeouts, connection resets) may be a passing blip. Use to judge whether the failure is sustained before pausing. Emitted by the built-in S3/GCS archivers; a custom archival provider must emit these counters itself or this panel stays empty. |
| **Archive Time per History Pod** | `archiver_archive_latency` for successful archives (`status="ok"`), at the selected percentile, by history pod. Includes the wait for `history.archivalBackendMaxRPS`. Normal is milliseconds. Seconds with no errors on Signal 1 means archival is held back by `history.archivalBackendMaxRPS` or by a slow archival store. Empty when archival is off or no workflow closed. See the [Archival Backend Outage playbook, section 3](../../../playbooks/detecting-recovering-archival-outage.md#3-detection). |

---

### 22. History Scavenger

Detection surface for **unbounded history growth when the history scavenger falls behind** — most often on an XDC standby. The scavenger is Temporal's built-in cleanup for leftover history (`history_tree` / `history_node` rows whose workflow execution has already been deleted). It runs on every cluster about every 12 hours and skips any branch younger than `worker.historyScannerDataMinAge` (default **60 days**). For short-lived, high-volume workflows almost every branch is younger than 60 days, so the scavenger skips nearly all of them and history piles up. The mechanism is the same on any persistence store; diagnosis and remediation on SQL persistence are in the **[XDC Standby Database Growth on SQL playbook](../../../playbooks/xdc-standby-database-growth-sql.md)** (a Cassandra-specific playbook is planned).

These three counters are emitted **only** by the history scavenger (the metric names are shared in code but only `service/worker/scanner/history/scavenger.go` records them), so they always carry `operation="HistoryScavenger"`. Note `scavenger_success` counts branches **handled** — kept *or* deleted — not deletions; no counter isolates actual deletions.

| Panel | Description |
|---|---|
| **Scavenger Activity — Skipped vs Handled** | `scavenger_skips` (branches skipped only because they are younger than `worker.historyScannerDataMinAge`) versus `scavenger_success` (branches handled without error — kept or deleted). When skipped dwarfs handled, the 60-day wait is blocking cleanup — lower `worker.historyScannerDataMinAge`. |
| **Scavenger Errors** | `scavenger_errors` — branches the scavenger failed to process (unreadable branch, or the mutable-state lookup / history-branch delete failed). Should sit at ~0; a sustained non-zero rate is a different problem from the 60-day wait. |

---

### 23. History Task Cleanup

Detection surface for **task tables growing without bound because row cleanup has stopped**. This is a different failure from a slow task pipeline: the tasks may all be completing fine and the table still grows.

A task completing does **not** delete its row. Rows are removed only by a periodic **range delete** of everything older than the oldest still-incomplete task in that queue — one statement per shard per checkpoint (`history.<category>ProcessorUpdateAckInterval`, default **30s**), and only when the deletion watermark actually moved. Two consequences follow, and this row exists to separate them.

**If the watermark is pinned**, no delete is attempted at all. A single task that never completes holds the position for the whole shard, so rows accumulate for **every namespace on that shard**, silently — the stuck task is slow rather than failing, so nothing appears on `task_errors` and nothing reaches the dead-letter queue.

**If the watermark then moves after a long pin**, the first delete has to cover the entire stuck window. That statement is unbounded — no `LIMIT`, no batching — and runs under a **hard-coded 5-second timeout** that no dynamic config changes. If it cannot finish it is cancelled, deletes nothing, and because the cursor only advances on success the next attempt covers a **wider** range. Once a category reaches that state it does not recover on its own; the only fix is reducing the number of rows the statement matches.

> **Reading the four panels together.** No attempts and no failures means every watermark is pinned — nothing is being cleaned up and nothing is complaining. Attempts with failures at ~5s means the delete itself is failing. Those are different problems with different fixes.

Categories with no task traffic report `NaN` and draw nothing, which is correct rather than broken. All four panels use a fixed `[5m]` rate window rather than `$__rate_interval`, because deletes fire on a 30-second checkpoint and shorter windows are noisy.

| Panel | Description |
|---|---|
| **Task Row Cleanup Latency by Category** | `persistence_latency` for the `RangeComplete*` operations, p99 by task category. **The primary signal.** Healthy is single-digit milliseconds — measured 4.9 ms (timer) and 2.0 ms (archival) on an idle reference cluster. Climbing toward 5s means approaching the server's internal timeout. **Field-measured:** a delete blocked past the timeout reports p99 around **9.9s**, not exactly 5s — the Seconds histogram steps 5 → 10, so a timed-out delete lands in the 5–10s band. Anything at or above the red line means deletes are being cancelled and no rows freed. Thresholds: orange 2.5s, red 5s. |
| **Task Row Cleanup Failures by Category** | `persistence_error_with_type` for the same operations, by category and error type. Should be flat zero. Sustained non-zero means cleanup is broken for that category and its table is growing. Cross-check the latency panel — it will sit in the 5–10s band. **Field-measured:** the `error_type` for a blocked or cancelled delete is `serviceerror_Unavailable`. Note a cancelled delete rolls back, so it leaves **no dead tuples**: database vacuum pressure comes from real cleanup, not from these failures. |
| **Task Row Cleanup Success Rate** | Percentage of range deletes that completed, cluster-wide. 100% healthy, 0% fully broken. Use the failures panel to see which queue is affected. |
| **Task Row Cleanup Attempts by Category** | How often a delete is even attempted. Not a fixed cadence — a delete is issued only when the watermark moved. **Zero attempts is the pinned-watermark signal**, and it is the only panel here that distinguishes "nothing is trying" from "trying and failing". |

### 24. Resting Load (Idle Baseline)

What the cluster consumes with **no workload on it**, and the inputs that set it. A cluster at rest still reads and writes its database: every history shard checks its timer queue — and its archival queue, when archival is enabled in the static config — twice per poll interval, deletes completed rows once per interval, and saves its progress once per `history.shardUpdateMinInterval`; every service instance re-reads the whole namespace list every 2 seconds; and each namespace adds a few reads every 5 minutes in matching.

> **Read a baseline from the 30-minute panels, not the short-window persistence panels.** After a full restart every shard starts its 5-minute cycle at the same moment, so the idle load arrives in waves for a long time afterwards. A short rate window draws the waves — measured on an idle reference cluster, anything from 6 to 136 calls/s around a true average of 53.6 — while a 30-minute window draws the average. The first 30 minutes after any restart are not a baseline.

Memory appears here as Go heap, in **Heap per Service Instance, 10-Minute Low**. Resident memory and CPU are not on this row: the server does not export them, so read both from your container metrics. None of the panels honour `$namespace` — most resting load is recorded under `namespace="system"`.

| Panel | Description |
|---|---|
| **Database Calls per Operation, 30-Minute Average** | `persistence_requests` by operation, `rate[30m]`. On an idle cluster the largest lines are `GetTimerTasks` and `GetArchivalTasks` (two reads per shard per 5 minutes each), `RangeCompleteTimerTasks` and `RangeCompleteArchivalTasks` (one delete per shard per 5 minutes), `UpdateShard` (one write per shard per 5 minutes) and `ListNamespaces` (0.5 per service instance). `GetTransferTasks`, `GetVisibilityTasks` and `GetOutboundTasks` are **absent** at idle from v1.19 onward — those queues read only when tasks are written. Archival lines are absent when archival is off in the static config. |
| **Database Calls Total, 30-Minute Average** | The same, summed — the number to compare against a planned baseline. Measured on an idle reference cluster (PostgreSQL, 2048 shards, 8 service instances, 2 namespaces, archival enabled): **53.6 calls/s**; 38.2 with archival disabled at 500 namespaces. Rises with shard count, service instance count and namespace count, and multiplies when the timer poll interval or `history.shardUpdateMinInterval` is lowered. A step change with no workload change usually means a restart (read again after 30 minutes) or a changed setting. |
| **Namespaces Registered** | `total_namespaces` per service. Every service instance holds every namespace, so all lines agree; one lagging for more than a few seconds is an instance whose registry refresh is failing. Includes namespaces in the DELETED state until their rows are removed. **Emitted from v1.31.0; empty on older servers.** |
| **Namespace Registry Refresh Latency** | `$p` of `namespace_registry_refresh_latency` per service. Every service instance re-reads every namespace every `system.namespaceCacheRefreshInterval` (2s), one database page per 1000 namespaces — so the request rate is flat up to 1000 namespaces while the rows read and decoded grow with every namespace. **This latency is the signal that moves.** Measured on an idle reference cluster: about 2 ms at 2 namespaces, 4–8 ms at 150, 10–36 ms at 500 shortly after creating them. Dashed lines at 1s (orange) and the 2s default interval (red). **Emitted from v1.31.0; empty on older servers.** |
| **Metric Series Scraped per Service** | `scrape_samples_scraped` per Temporal service instance, joined to `service_name` by `instance`. The monitoring cost of the cluster, and it grows with namespace count: measured on an idle reference cluster at server defaults, matching went from about 2,000 to 120,000–147,000 per instance, the internal frontend to 158,000 and the worker to 104,000 between 2 and 500 namespaces — about **1,060 per namespace** across the cluster — while history and the public frontends stayed in the low thousands. Series for deleted namespaces stay in the output until the process restarts. On a constrained monitoring host a jump in namespace count can exhaust Prometheus memory before it affects the cluster. Empty if your collector drops `scrape_samples_scraped` or relabels `instance`. |
| **Heap per Service Instance, 10-Minute Low** | Lowest `memory_heap` reading per service instance over 10 minutes. `memory_heap` is the Go runtime's allocated heap, emitted by every service once a minute; it includes garbage not yet collected, so a single reading can be far above what a service instance is using, while the 10-minute low gets close to it. **Field-tested:** 0–28% above live heap measured right after a forced garbage collection, across all 8 service instances on an idle reference cluster. Use it to compare against the idle cluster playbook's live-heap numbers and to watch heap grow with namespace count on matching, the internal frontend and the worker. **Not** what to compare with a pod's memory limit: that is resident memory, all the memory the process occupies on the machine, which is several times higher at rest and is not exported by the server — read it from container metrics. |

---

## Threshold Reference Lines

Several panels in this dashboard include **visual threshold reference lines** — horizontal lines drawn across the chart at meaningful latency, size, or count values. These are distinct from alert rules: they are passive visual guides that help you spot when a metric is approaching or exceeding a meaningful boundary without requiring any alerting infrastructure.

> **These thresholds are starting points, not absolute rules.** Every Temporal deployment is different — cluster size, workload characteristics, persistence backend performance, and SLO requirements all vary. Treat the values below as a baseline to get you oriented. You should expect to adjust them over time as you observe your own cluster's normal operating ranges. A threshold that fires constantly on a large busy cluster may be perfectly appropriate for a smaller one.

> **Threshold lines only appear when your data is close to or above them.** Grafana auto-scales the y-axis to fit your actual data, so a threshold line set at 300ms will not be visible on a panel where all values are below 30ms — the line exists above the visible chart area. If you don't see the dashed lines, it means your cluster is performing well within the threshold bounds, which is good. To make the lines always visible as a reference, lower the threshold values to be closer to your observed normal operating range.

The following panels have threshold reference lines configured:

### Cluster Throughput

| Panel | Orange | Red | Notes |
|---|---|---|---|
| **Total RPS** | 2,000 req/s | 7,000 req/s | Assumes ~3 frontend instances. Adjust to `frontend.rps` (default 2,400/host) × your instance count. If `frontend.globalRPS` is configured, use that value directly. |

### Shard and Workflow Lock Latencies

| Panel | Orange | Red |
|---|---|---|
| **Shard Lock Latency** | 150ms | 300ms |
| **Workflow Lock Latency** | 200ms | 400ms |

### Persistence

| Panel | Orange | Red | Notes |
|---|---|---|---|
| **Persistence Requests Total** | 7,000 req/s | 8,500 req/s | Based on `history.persistenceMaxQPS` default of 9,000/host. Adjust if `history.persistenceGlobalMaxQPS` is configured — use that value instead. |
| **Persistence Latencies** | 300ms | 1s | |

### Service Latencies

| Panel | Orange | Red | Notes |
|---|---|---|---|
| **Service Requests by Namespace** | 1,800 req/s | 2,200 req/s | Based on `frontend.namespaceRPS` default of 2,400/host. Adjust if `frontend.globalNamespaceRPS` is configured — use that value instead. |
| **Frontend Service Latency** | 300ms | 2s | `PollWorkflowTaskQueue` and `PollActivityTaskQueue` excluded — long-poll operations can legitimately run up to 60–70s |
| **History Service Latency** | 400ms | 2s | |
| **Matching Service Latency** | 400ms | 2s | `MatchingClientGetTaskQueueUserData` excluded — can legitimately run up to 5 minutes |

### Shard Queue Health

| Panel | Orange | Red | Notes |
|---|---|---|---|
| **Immediate Queue Lag per Pod** | 500K tasks | 3M tasks | Red threshold matches the server's hardcoded internal log threshold (`logWarnImmediateTaskLag`). Thresholds are on the lag value (task count), not a rate. |
| **Scheduled Queue Lag per Pod** | 600,000 ms (10 min) | 1,800,000 ms (30 min) | Red threshold matches the server's hardcoded internal log threshold (`logWarnScheduledTaskLag`). |
| **DB Pool Refresh Failure Rate per Pod** | — | any > 0 | No orange — any failure rate is immediately actionable. SQL backends only. |
| **DB Pool Refresh Failure Ratio per Pod** | 10% | 50% | — |
| **Suspected Deadlocks (current) per Pod** | — | 1 (any) | No orange — any non-zero value requires pod restart. Metric is event-driven; no data = healthy. |
| **Deadlock Event Rate per Pod** | — | any > 0 | No orange — any detection event warrants investigation. |

### History Timer Task Info

| Panel | Orange | Red |
|---|---|---|
| **Timer Task Processing Latency** | 300ms | 2s |

### Workflow History, State and Payload Sizes

| Panel | Orange | Red | Notes |
|---|---|---|---|
| **Workflow History Size** | 4 MB | 30 MB | Dynamic config warn limit is 10MB, error limit is 50MB — reference lines set conservatively below those |
| **Workflow History Event Count** | 4,096 events | 30,720 events | Dynamic config warn limit is 10,240, error limit is 51,200 |
| **Mutable State Size** | 2 MB | 10 MB | Dynamic config warn limit is 1MB, error limit is 8MB — adjust if your workloads regularly carry large pending state |

### Matching Task Queue Info

| Panel | Orange | Red | Notes |
|---|---|---|---|
| **Async Match Latency** | 500ms | 2s | High values with healthy workers indicate matching partitions are the bottleneck. See the [Changing Task Queue Partitions playbook](../../../playbooks/change-task-queue-partitions.md). |
| **Task Write Throttle Count** | — | 1 (any) | Any non-zero rate warrants investigation. Rule out worker shortage before adjusting partitions. |

### SDK Workers Info

| Panel | Orange | Red |
|---|---|---|
| **Schedule to Start Latencies** | 200ms | 1s |
| **Tasks Persisted to DB** | 1,000 req/s | 2,000 req/s |
| **Approximate Task Backlog** | 1,000 tasks | 2,000 tasks |

### Visibility

| Panel | Orange | Red |
|---|---|---|
| **Visibility Latencies per Operation** | 3s | 5s |
| **Visibility Task End-to-End Latencies** | 3s | 5s |
| **Visibility Task Processing by Operation** | 2s | 5s |
| **Visibility Write Error Rate per Store** | 0.1 req/s | 1 req/s |
| **Visibility Write Latency per Store** | 3s | 5s |
| **Visibility Read Error Rate per Store** | 0.1 req/s | 1 req/s |
| **Visibility Read Latency per Store** | 3s | 5s |
| **Visibility Errors by Type per Store** | 0.1 req/s | 1 req/s |
| **Visibility Rate Limit Rejections per Store** | 0.1 req/s | 1 req/s |
| **Visibility Task Retry Depth (approaching DLQ)** | 30 attempts | 70 attempts |
| **Visibility Tasks Dead-Lettered by Task Type** | — | any non-zero |
| **Visibility Task Failures & Internal Errors** | 0.1 req/s | 1 req/s |
| **ES Bulk Processor Errors by HTTP Status** | 0.1 req/s | 1 req/s |
| **ES Write Confirm Latency vs Ack Timeout** | 10s | 30s (ack timeout) |

### Cluster Replication

| Panel | Orange | Red |
|---|---|---|
| **Replication Latencies** | 2s | 4s |
| **Sender Rate Limit Latency** | 2s | 5s |
| **Replication Task Generation and Load Latency** | 2s | 5s |

### Authorization

| Panel | Orange | Red |
|---|---|---|
| **Authorization Check Latency** | 300ms | 500ms |

### 25. Namespace Deletion

What an internal namespace deletion is doing. A deletion runs as system workflows in `temporal-system` long after the `DeleteNamespace` API returned success, and reports nothing back to the caller — these panels and a `stats` query against the delete-executions workflow are the only way to follow one.

> **The `namespace` label is not the name that was typed.** A deletion renames the namespace before deleting anything, and Prometheus replaces hyphens with underscores, so deleting `orders-prod` produces `namespace="orders_prod_deleted_a3f91"`. A filter on the original name matches nothing on any panel in this row.

| Panel | Description |
|---|---|
| **Namespace Deletion — Executions Deleted per Second** | `delete_executions_success` as a rate, by namespace. Recorded once per execution as the deletion works, so **this is the only counter that moves while a deletion is still running** — the `reclaim_resources_` counters are written when the reclaim workflow ends and stay flat until then. A flat line here on a deletion that has not finished means it is not deleting. |
| **Namespace Deletion — Execution Deletion Failures per Second** | `delete_executions_failure` as a rate. Zero is the normal reading, including on large deletions. A sustained line is executions being asked to go and not going, which eventually ends the deletion with a not-deleted-executions error. |
| **Namespace Deletions Completed** | `reclaim_resources_namespace_delete_success`. Written once, when the namespace record is removed, so it is the only unambiguous sign a deletion finished. The counter reaches `1` and stays there — `rate()` and `increase()` both read zero on it, so the panel graphs the counter itself and shows a step up at the moment the deletion completed. |
| **Namespace Deletions Failed** | `reclaim_resources_namespace_delete_failure`. Every reclaim run that ends writes this or the success counter, never both. **One point is one failed attempt, not an abandoned deletion** — a deletion gets three workflow attempts, and on Elasticsearch visibility a lagging remaining-execution count can fail a healthy deletion that its own retry then completes. Check for a later success on the same namespace before acting. Alert 92 fires on this counter. |

### 26. Schedules

Whether schedules start their workflows on time, and what holds them back when they do not. Each panel shows every namespace, because the schedule start limit applies per namespace; the namespace selector at the top of the dashboard does not apply. Namespace names show with `-` and `.` replaced by `_`. Classic schedules write these metrics from the worker service, schedules on the new CHASM scheduler from the history service; every series carries a `scheduler_backend` label (`legacy` or `chasm`, v1.31.0 and later) that tells the two apart.

| Panel | Description |
|---|---|
| **Schedule Starts per Second by Namespace** | `schedule_action_success` as a rate, by namespace. Includes manual triggers and backfills. Classic schedules are limited to `worker.schedulerNamespaceStartWorkflowRPS` starts per second per namespace (default `30`, shared by all worker service pods). **A line that stays flat near that limit while Schedule Start Delay by Namespace climbs means the limit is holding starts back.** Schedules on the CHASM scheduler have no start limit. Empty when no schedule started a workflow in the time range. |
| **Schedule Start Delay by Namespace** | `schedule_action_delay` at the percentile picked at the top of the dashboard: the time from when the schedule asked for the start to when the workflow started. Manual triggers and backfills are not counted. A healthy reading is well under a second; seconds or more on classic schedules usually mean the start limit is holding starts back. The second line per namespace, `incl. overlap wait` (`schedule_action_e2e_delay`, v1.32.0 and later), also counts time waiting for the previous run to finish under the schedule's overlap policy, so it can be much higher without anything being wrong. |
| **Schedule Starts Delayed by the Start Limit** | `schedule_rate_limited` as a rate: starts the start limit held back for longer than `worker.schedulerLocalActivitySleepLimit`: **more than 5 seconds** from v1.28.0, more than 1 second before v1.28.0. The metric's own description in the server still says 1 second. Shorter waits show only in Schedule Start Delay by Namespace. A delayed start is not dropped; it starts once the limit allows. Classic schedules only. **Empty on a healthy cluster** — the metric appears only after the first delayed start. |
| **Schedule Starts Missed, Dropped or Failed** | Three counters as rates, by namespace. `missed catch-up window` (`schedule_missed_catchup_window`): the schedule was later than its catch-up window and skipped the start. This happens after the worker service or the cluster was down, and also when the start limit holds a classic schedule back for longer than its catch-up window. `dropped, buffer full` (`schedule_buffer_overruns`): the schedule had too many starts waiting and dropped the extra ones. `start errors` (`schedule_action_errors`): a start call failed on the server side and is tried again; errors caused by the schedule's own settings are not counted. All three should stay at zero. **Empty on a healthy cluster** — each metric appears only after its first event, and a counter that appears for the first time can show only a later increase. |

### 27. Dynamic Config

Whether every pod loaded the dynamic config file. A pod that fails to load a changed file keeps the values it loaded before, and nothing else on the dashboard shows it. Shows every pod; the namespace selector at the top of the dashboard does not apply.

| Panel | Description |
|---|---|
| **Dynamic Config Load Failures by Pod** | `dynamic_config_update_failure`, highest value over the last 10 minutes, by pod (`instance`). **1 means the pod failed to load the dynamic config file at least once in the last 10 minutes.** A broken file, such as one with a duplicate key, sets the metric to `1` for only one poll of the file (`dynamicConfigClient.pollInterval`) and then back to `0`, while the pod keeps using its old values; the panel holds that spike for 10 minutes. A missing or unreadable file stays at `1` until the file is back. Warnings, such as an unregistered key or a value of the wrong type, never show here. **A `0` does not prove the current file loaded:** check the pod log for `Updated dynamic config`. The spike can be missed when Prometheus scrapes less often than the pod polls the file. Needs v1.31.0 or later and the file-based dynamic config client; **empty before v1.31.0 and with a custom dynamic config client**. A pod that starts with a broken file does not start, so it shows nothing here. Alert 96 fires on this panel's query. |

---

## Related Resources

- [Temporal Standby Cluster — Replication Health Dashboard](./temporal-standby-readme.md)