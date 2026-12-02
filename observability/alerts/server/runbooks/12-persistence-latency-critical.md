## Persistence Latency Critical

**Severity:** Critical
**Component:** persistence
**Dashboard panel:** [Persistence Latencies](https://github.com/tsurdilo/temporal-server-operations/blob/main/observability/dashboards/server/temporal-server-readme.md) — panel ID 71

### What this alert detects

p99 persistence latency exceeding 1s for 5 consecutive minutes, scoped to critical-path DB operations: `CreateWorkflowExecution`, `UpdateWorkflowExecution`, `ConflictResolveWorkflowExecution`, `GetWorkflowExecution`, `GetCurrentExecution`, `AppendHistoryNodes`, `ReadHistoryBranch`, `CreateTasks`, `GetTasks`, `GetTransferTasks`, `GetTimerTasks`, `CompleteTransferTask`, `CompleteTimerTask`.

### Why it matters

Persistence latencies can cause delays writing and reading from the database, causing slowness for critical operations that support forward progress of workflow executions.

### Triage steps

1. Open the **Persistence Latencies** panel (panel 71) in the Temporal Server dashboard — identify which operation(s) are slow and since when
2. Check **Persistence Errors by Namespace and Operation** for errors on the same operations. With Cassandra persistence, `serviceerror_Unavailable` alone does not prove the database failed, because a call the server cancelled itself is counted the same way.
3. Check DB host metrics (CPU, IOPS, connection count) — persistence latency spikes often originate at the DB layer, not the Temporal service
4. Check if alert 8 (Shard Lock Latency Critical) is also firing — confirms the DB slowness is cascading into history service contention
5. Check **SQL DB Connection Pool** panel if using a SQL backend — a saturated connection pool causes queuing before requests even reach the DB

### What does not cause high persistence latency

- **Persistence QPS limits** (`history.persistenceMaxQPS`, `frontend.persistenceMaxQPS`, `matching.persistenceMaxQPS`, `history.persistencePerShardNamespaceMaxQPS`). A call over the limit is refused at once, not queued, so it adds no latency here. Refused calls show up as rejected calls instead, in alert 86 (History Database Calls Rejected). Raising a limit will not fix slow database calls. Lowering one can take load off a struggling database.
- **`history.shardIOConcurrency`** (default 1). The wait for a shard's I/O slot happens before the database call and is measured separately, as shard lock latency (alert 8), not here.
