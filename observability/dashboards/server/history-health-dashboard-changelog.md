# Changelog — Temporal History Host Health Dashboard

## v1.4.1 — 2026-12-10

### Changed
- **History Pods Frontend Cannot Reach (Health Poller) (74)**: description says it needs server v1.31.0 or later, and that the pod's own `host_health` does not change.

### Documentation
- Readme row 6 and "Per-pod results from the poller" updated to match.

## v1.4.0 — 2026-12-10

### Added
- **History Pods That Frontend Cannot Reach (70)** row, appended at the end, with:
  - **Frontend Calls to History Failing as Unavailable (72)**
  - **History Pods With Shards but No Requests (Last 5 Minutes) (73)**
  - **History Pods Frontend Cannot Reach (Health Poller) (74)**
  - **History Pods Running but Not Reporting Health (75)**

### Changed
- **Per-Pod Health State (10)** description: a pod that has not answered a health check since it started does not appear at all.
- **Fleet Size Change (11)** description: drops back to 0 one hour after a pod stops reporting.

### Documentation
- Compatibility line corrected to v1.28.0+, the first release that emits `host_health`.
- New prerequisite for the poller metrics used by panel 74.

---

## v1.3.0 — 2026-06-18

### Fixed
- Corrected health state value table — `host_health` emits values `1`, `2`, and `3` per pod; removed incorrect claim that value `3` (DECLINED_SERVING) is never emitted by the per-pod gauge
- Updated **Pods DECLINED_SERVING** panel description — non-zero is expected during rolling restarts and startup, not "always 0"
- Updated Threshold Reference table entry for Pods DECLINED_SERVING to reflect correct behavior
- Removed stale reference to a "60s init window" in the NOT_SERVING state description — no such window exists in the server

---

## v1.2.0 — 2026-05-12

### Changed
- Renamed **History Pods Count** panel to **Fleet Size Change** — the name better reflects that the signal covers both unexpected pod loss and planned scale-down events, which are indistinguishable at the metric level.

---

## v1.1.0 — 2026-05-12

### Added
- **Fleet Size Change** stat panel in the History Host Health row — detects pods that stopped emitting `host_health` entirely (e.g. crashed or killed), which do not appear as NOT_SERVING. Uses `max_over_time` over a 1-hour window as the fleet baseline; turns red when current pod count falls below that baseline.

---

## v1.0.0 — 2026-05-12

Initial versioned release.

### Added
- History Host Health row: `host_health` gauge panels (Pods SERVING / NOT_SERVING / DECLINED_SERVING, Total Pods Reporting, Metric Freshness, Pod Count by Health State, Pod Health State Percentage, Per-Pod Health State)
- Service Readiness (gRPC Health) row: Frontend / History / Matching Pods Ready, Ready Pod Count Over Time
- Persistence Health row: Persistence Latency, Errors by Type, Availability, SQL DB Connection Pool, Session Refresh Attempts and Failures
- History RPC Health row: History Service Latency, Errors by Type, Shard Ownership Lost, Membership Changes, Service Panics
- Shard Acquisition Health and Movement row: Shards Per Pod, Shard Acquisition Latency, Shards Created, Shards Removed, Shards Closed, Service Restarts

### Fixed
- Used correct metric name `shard_closed_count` (not `sharditem_closed_count`)
