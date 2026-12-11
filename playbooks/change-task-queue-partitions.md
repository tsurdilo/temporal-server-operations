# Changing Task Queue Partitions Playbook

This playbook covers how to safely change the number of partitions behind a task queue on the matching service — raising or lowering the count — and, just as important, how to determine whether a partition change is actually needed in the first place.

---

## Table of Contents

- [References](#references)
- [Using the Dashboard with This Playbook](#using-the-dashboard-with-this-playbook)
- [What Are Task Queue Partitions?](#what-are-task-queue-partitions)
- [Which Matcher Are You On? (classic vs priority)](#which-matcher-are-you-on-classic-vs-priority)
- [The Rule for Changing Partition Counts](#the-rule-for-changing-partition-counts)
- [Scoping the Change: Namespace, Task Queue, or Task Type](#scoping-the-change-namespace-task-queue-or-task-type)
- [Where a Task Queue's Dispatch Rate Limit Comes From](#where-a-task-queues-dispatch-rate-limit-comes-from)
- [Defaults and Sizing](#defaults-and-sizing)
- [How to Increase Partitions](#how-to-increase-partitions)
  - [Required order](#required-order)
- [When to Increase Partitions](#when-to-increase-partitions)
  - [How a partition's throughput works](#how-a-partitions-throughput-works)
  - [What to watch on the dashboard](#what-to-watch-on-the-dashboard)
  - [Recommendations: before you increase](#recommendations-before-you-increase)
- [Adding Partitions Won't Drain an Existing Backlog](#adding-partitions-wont-drain-an-existing-backlog)
- [Monitoring After an Increase](#monitoring-after-an-increase)
- [How to Decrease Partitions](#how-to-decrease-partitions)
  - [Required order](#required-order-1)
- [When to Decrease Partitions](#when-to-decrease-partitions)
  - [You have more partitions than the workload needs](#you-have-more-partitions-than-the-workload-needs)
  - [You want the closest control over a task queue's rate limit](#you-want-the-closest-control-over-a-task-queues-rate-limit)
- [Monitoring After a Decrease](#monitoring-after-a-decrease)
- [Letting the Server Manage Partition Counts (v1.32.0+)](#letting-the-server-manage-partition-counts-v1320)
  - [Turning On the Partition Scaler](#turning-on-the-partition-scaler)
  - [Routing by Backlog with `BacklogCap`](#routing-by-backlog-with-backlogcap)
  - [How Often the Server Refreshes Backlog Counts](#how-often-the-server-refreshes-backlog-counts)
  - [Turning the Partition Scaler Off](#turning-the-partition-scaler-off)
- [Signs of Trouble — Red Flags After a Change](#signs-of-trouble--red-flags-after-a-change)
- [Reading the Metrics](#reading-the-metrics)
  - [Backlog age can read 0 even when it isn't](#backlog-age-can-read-0-even-when-it-isnt)
  - [Backlog panels update about once a minute](#backlog-panels-update-about-once-a-minute)
  - [Activity queues can look empty: eager dispatch](#activity-queues-can-look-empty-eager-dispatch)
- [Detecting and Fixing an Existing `Write > Read` Misconfiguration](#detecting-and-fixing-an-existing-write--read-misconfiguration)
  - [Checking the Partition Counts and the Backlog Above the Read Count](#checking-the-partition-counts-and-the-backlog-above-the-read-count)
  - [Raising the Read Count to Match the Write Count](#raising-the-read-count-to-match-the-write-count)

---

## References

1. **[Temporal Task Queue Partitions dashboard](../observability/dashboards/server/task-queue-partitions-readme.md)** — the companion Grafana dashboard for this playbook: watch a single task queue's per-partition metrics while you change its partitions. Requires `metrics.breakdownByPartition` and `metrics.breakdownByTaskQueue` on for the queue(s) or namespace you're watching (they make the server emit the finer-grained per-partition metrics the dashboard reads). [Using the Dashboard with This Playbook](#using-the-dashboard-with-this-playbook) shows how to turn the per-partition metrics on, with sample YAML.

2. **[Server Overview dashboard](../observability/dashboards/server/temporal-server-readme.md)** — cluster-wide health. When you want the bigger picture, its Matching Task Queue Info and SDK Worker Info panels show the same signals (async match latency, task write throttle, approximate backlog, schedule-to-start) at cluster scale.

3. **Task queue rate limits (server v1.29.0+), which are not dynamic config.** The task queue's rate limit and the per-fairness-key limit are set with the `UpdateTaskQueueConfig` operation, through the Temporal CLI command `temporal task-queue config set` (CLI v1.6.0+). The task queue's rate limit can also come from the SDK worker options, Go SDK `TaskQueueActivitiesPerSecond` or Java SDK `setMaxTaskQueueActivitiesPerSecond`. [Where a Task Queue's Dispatch Rate Limit Comes From](#where-a-task-queues-dispatch-rate-limit-comes-from) covers which limit wins, how to check both sources with the Temporal CLI, and how the limits combine with the per-partition caps.

4. **Alerting on a stuck partition backlog** — an optional per-queue alert (**Alert 88**) for a `Write > Read` stall or any non-draining per-partition backlog is documented in the [server alert index](../observability/alerts/server/alerts-index.md#alert-88--task-queue-partition-backlog-not-draining). It's not in the essential set — the threshold is workload-specific and the metric is opt-in per queue — so scope it to a queue you've instrumented and tune the threshold.

---

## Using the Dashboard with This Playbook

This playbook is meant to be read with the companion **[Task Queue Partitions dashboard](../observability/dashboards/server/task-queue-partitions-readme.md)** open on the exact queue you're changing — set its `namespace`, `taskqueue`, and `task_type` variables and keep it beside you. Nearly every signal below is a panel on it, called out by name where it matters, so at each step you're looking at a graph rather than guessing. If the per-partition panels read empty, the per-partition metrics are off. **Turning on the per-partition metrics**, under the table below, shows how to turn them on.

The dashboard's rows line up with the work here:

| Dashboard row | Use it for |
|---|---|
| **Per-Partition Backlog** | Confirming a clean [drain during a decrease](#monitoring-after-a-decrease), watching [load spread after an increase](#monitoring-after-an-increase), the backlog read + dispatch ceiling, and [`Write > Read` detection](#detecting-and-fixing-an-existing-write--read-misconfiguration) |
| **Sync Match & Dispatch (Path 1)** | The [sync-match ceiling](#when-to-increase-partitions), read from how long tasks wait before an SDK worker receives them |
| **Backlog Write (Path 2)** | The [write ceiling](#when-to-increase-partitions) — is matching persisting tasks fast enough? |
| **Rule-Outs** | Answering ["is matching even the bottleneck?"](#recommendations-before-you-increase) before you add partitions |
| **Server-Managed Partitions and Backlog Routing (v1.32.0+)** | Whether the server is managing the queue's partition count, and where polls from SDK workers are waiting. See [Letting the Server Manage Partition Counts (v1.32.0+)](#letting-the-server-manage-partition-counts-v1320) |

**Turning on the per-partition metrics.** The per-partition backlog gauges only emit when both `metrics.breakdownByPartition` and `metrics.breakdownByTaskQueue` are on (both default `true`; when off, the `partition` tag reads `__normal__` and `taskqueue` reads `__omitted__`). **If the dashboard shows no per-partition data, check these two first.**

Because both default to on, every task queue emits this per-partition detail out of the box. On a cluster with many task queues that's a lot of extra metrics for your monitoring system to store — and `metrics.breakdownByTaskQueue` adds the task-queue tag to History metrics too, not just Matching. If that overhead is a concern, a common pattern is to turn them **off cluster-wide and back on only for the one queue you're resizing** — you get the detail where you need it without the fleet-wide cost:

```yaml
metrics.breakdownByPartition:
  - value: false                    # default: off for every task queue
  - value: true                     # …except this one
    constraints:
      namespace: 'your-namespace'
      taskQueueName: 'your-task-queue'
metrics.breakdownByTaskQueue:
  - value: false
  - value: true
    constraints:
      namespace: 'your-namespace'
      taskQueueName: 'your-task-queue'
```

The order of the two entries doesn't matter — matching resolves the **most specific** constraint first, so the queue you named gets `true` and every other queue falls back to the `false` default. (Drop `taskQueueName` to scope a whole namespace instead. Each entry needs its own `value:` — a bare `- false` won't parse.)

**Restart the matching pods after changing these two dynamic configs.** A matching pod sets the task queue and partition labels when it loads a task queue partition. A task queue that workers keep polling stays loaded until the matching pod restarts, or until the partition moves to another matching pod. So after changing `metrics.breakdownByPartition` or `metrics.breakdownByTaskQueue`, restart the matching pods one at a time before you read the dashboard. Until every matching pod has restarted:

- After the two dynamic configs are turned on, a partition that loaded while they were off reports its backlog without the task queue name. The task queue then does not show up in the task queue picker of the dashboard.
- After the two dynamic configs are turned on, several such partitions on one matching pod overwrite each other's backlog value.
- After the two dynamic configs are turned off, the backlog panels keep the last value of each partition, as a flat line that no longer changes.

---

## What Are Task Queue Partitions?

A single task queue *name* is not one queue. Behind that name Temporal keeps a separate **workflow** task queue and **activity** task queue, each managed independently and each with its own partition count. (Workflow workers also get a per-worker **sticky** queue — a special case with no partitions, covered further below.)

The workflow and activity queues (the **normal** queues, as opposed to the per-worker sticky queue) are each split into several **partitions**, 4 by default. Each partition is owned by one matching host at a time, and one host owns many partitions across your task queues. The matching service spreads partitions across its hosts by consistent hashing, and moves the affected partitions when a host joins or leaves.

**Partitions exist so a busy task queue can use more than one matching host.** Each partition has its own task backlog and enforces its own share of the task queue's dispatch limits. A single partition would send the whole task queue through one host, which caps its throughput. Several partitions spread the task queue's tasks over several hosts.

**The partition count can go down as well as up.** A high-throughput task queue can **add** partitions to raise its ceiling. **Reducing** partitions, down to 1, is just as valid, for two reasons:

- A quiet task queue does not need the matching-host resources that extra partitions use.
- A single partition gives the closest control over a limit on how many tasks per second SDK workers receive from an activity task queue. That limit is set with `UpdateTaskQueueConfig` or with an SDK worker option, as [Where a Task Queue's Dispatch Rate Limit Comes From](#where-a-task-queues-dispatch-rate-limit-comes-from) describes. With several partitions the limit is split across them, and short bursts can go above the limit. [Defaults and Sizing](#defaults-and-sizing) shows the arithmetic.

This playbook covers changing the partition count safely in either direction.

A queue's partitions have two sides, sized **independently** — how many partitions new tasks are **written** to, and how many workers **read** (poll) for them. Both counts refer to the **same** numbered partitions, not two separate sets you add together (a queue with write count 4 and read count 4 has **4** partitions, not 8):

- **Write** — new tasks arriving for the queue are placed onto a partition.
- **Read** — workers poll a partition to pick tasks up. "Read" doesn't mean a single reader: many pollers can wait on the same partition at once. The frontend service spreads polls across the queue's partitions, sending every poll to the partition with the fewest polls already waiting. (From v1.32.0, a task queue with `BacklogCap` turned on sends polls toward the partitions with the most backlog instead; see [Routing by Backlog with `BacklogCap`](#routing-by-backlog-with-backlogcap).)

Each side is its own dynamic config:

| Config | Role |
|---|---|
| `matching.numTaskqueueWritePartitions` | The **write count** — how many partitions new tasks are placed on |
| `matching.numTaskqueueReadPartitions` | The **read count** — how many partitions workers poll for tasks |

Under normal operation the read and write counts should match — with 4 partitions, all 4 are written to and all 4 are polled. They are separate settings for one reason: when you *change* the partition count, you set them apart briefly so the change stays safe — the danger is writing tasks to partitions no worker is polling yet (see [The Rule for Changing Partition Counts](#the-rule-for-changing-partition-counts)). Deciding whether to change the count — and, when you do, changing it safely — is what the rest of this playbook covers. Both counts are dynamic config and take effect without a server restart.

Not every queue behind a task queue name is partitioned the same way. There are three kinds:

1. **Normal — the workflow and activity queues.** The shared queues workers poll, split into partitions (default 4). **These are what this playbook tunes** (everything above and below).
2. **Sticky — one per workflow worker.** The SDK creates it to route an execution's follow-up workflow tasks back to the worker caching its state. It has a **single, fixed partition** — the partition configs don't apply. In metrics it always appears under `partition="__sticky__"`, never a numbered partition (normal partitions show as `partition="0"`, `partition="1"`, and so on). If it backs up, the fix is worker-side — see below.
3. **Internal / system — including the per-namespace workers behind Schedules.** These default to a single partition, pinned by their internal name. Because that default is name-specific, a cluster-wide or per-namespace change to your own queues **won't affect them** (the name-specific default wins over a broader override). You *can* change one — e.g. the per-namespace Schedules queue — by targeting its exact internal name, but that's rarely necessary and normally best left alone.

**When a sticky queue backs up** — meaning a single worker can't keep up with the workflow tasks for the executions it has cached — the fix is worker-side, since the sticky task queue can't be partitioned. It's self-limiting, not a stuck state — the work falls back to the normal, partitioned workflow task queue, where any worker picks it up and replays the execution to rebuild state. There are two fallback paths. If the worker has stopped polling its sticky queue (no sticky poll in the last 10s), the server stops routing workflow tasks to sticky and schedules them on the normal queue directly (matching returns `StickyWorkerUnavailable`). If a task was already placed on sticky but isn't picked up within the sticky ScheduleToStart timeout (default 5s) — for example the worker just went down — it times out and is rescheduled on the normal queue. Recommended fixes, all worker-side:

- Add more workflow workers.
- Raise the worker's workflow-task concurrency (`MaxConcurrentWorkflowTaskExecutionSize`) and poller count.
- Increase the worker's sticky (workflow) cache size.

**You can see it happening** on either dashboard. The [Server Overview](../observability/dashboards/server/temporal-server-readme.md) dashboard graphs the fallback timeouts directly, in its *Workflow Task Schedule-to-Start Timeouts (sticky fallback)* panel. On the [companion dashboard](../observability/dashboards/server/task-queue-partitions-readme.md), pick `task_type = Workflow` — that view is the **normal** workflow queue. The workflow tasks that fall back from sticky get rescheduled onto it, so the normal queue's **Approximate Backlog** and **Schedule to Start Latency** panels climb.

---

## Which Matcher Are You On? (classic vs priority)

Matching has two task-dispatch implementations, and which one your cluster runs changes which metrics you get:

- **Classic matcher** — the original implementation.
- **Priority matcher** — adds priority-level dispatch (`matching.priorityLevels`). Selected by `matching.useNewMatcher`.

`matching.useNewMatcher` was **added in server v1.28.0** (opt-in) and **became the default in v1.31.0**:

- **v1.31.0+** — you are on the priority matcher unless you explicitly set `matching.useNewMatcher: false`. Turning it off returns you to the classic matcher — **not the recommended path**: the priority matcher is the default, and priority-level dispatch requires it. (`matching.enableFairness` is a further opt-in built on the priority matcher.)
- **v1.28.0–v1.30.x** — the classic matcher is the default; the priority matcher is available but off unless enabled.
- **before v1.28.0** — classic matcher only.

**What this means for this playbook.** The priority matcher doesn't emit some metrics the classic matcher did — most importantly **`sync_throttle_count`**. On a default (v1.31.0+) cluster it's absent, with no replacement, so it can't serve as a signal here — rely on the backlog signals (`approximate_backlog_*`, `asyncmatch_latency`) instead. The same applies to the [Matching Partition Sync Throttle Active](../observability/alerts/server/alerts-index.md#alert-74--matching-partition-sync-throttle-active) alert (`temporal-alert-074`): it keys on `sync_throttle_count`, so it only works on the classic matcher. Because it doesn't apply across all versions it's kept in the alerts index rather than the essential alert set — add it to your cluster's alerts if you run the classic matcher. Every other signal in this playbook is emitted regardless of matcher.

> The companion [Task Queue Partitions dashboard](../observability/dashboards/server/task-queue-partitions-readme.md) is **matcher-agnostic** — it uses base metric names that both matchers emit, so it works whichever matcher you're on.

---

## The Rule for Changing Partition Counts

Under normal operation you want the read count and write count **equal** — every partition being written to is also being polled. You only set them apart on purpose, while changing the partition count, and even then one rule holds:

> **`matching.numTaskqueueWritePartitions` must always be ≤ `matching.numTaskqueueReadPartitions` — not only before and after a change, but at every moment while you are applying one.**

In plain terms, move the two settings in whichever order keeps write ≤ read the whole time — which flips depending on direction:

- **Increasing** partitions → raise the **read** count first, then the write count.
- **Decreasing** partitions → lower the **write** count first (let the retiring partitions drain), then the read count.

**Quick reference — safe change order:**

```
RULE: write partitions ≤ read partitions — at every moment.

INCREASE  (e.g. 4 → 8)          DECREASE  (e.g. 8 → 4)
  read leads                      write leads
  1. raise READ                   1. lower WRITE
  2. raise WRITE                  2. drain retiring partitions
                                  3. lower READ
```

The reason is to avoid writing a task to a partition that no worker reads. Tasks are spread across the write partitions, but workers only poll the read partitions — so if there are more write partitions than read partitions, a task can land on a partition nobody is polling. It isn't lost: matching forwards that partition's backlog up to the root partition, which is always polled. But forwarding the task adds latency (it has to be moved before it can be picked up) and concentrates load on the root partition. Keeping `Write ≤ Read` guarantees every partition a task can be written to is also one that workers read. See [Detecting and Fixing an Existing `Write > Read` Misconfiguration](#detecting-and-fixing-an-existing-write--read-misconfiguration) if a queue is already in this state.

So the two procedures below — [increasing partitions](#how-to-increase-partitions) and [decreasing partitions](#how-to-decrease-partitions) — are the same idea: change the read count and the write count in the order that keeps `Write ≤ Read` true the whole way through. This ordering is the safeguard, and it works on every version: [Signs of Trouble](#signs-of-trouble--red-flags-after-a-change) and [Detecting and Fixing an Existing `Write > Read` Misconfiguration](#detecting-and-fixing-an-existing-write--read-misconfiguration) below cover how to spot and repair a bad state if one already exists.

**From v1.32.0, task queues whose partition count the server manages get a second safeguard.** When the partition scaler is managing a queue ([Letting the Server Manage Partition Counts (v1.32.0+)](#letting-the-server-manage-partition-counts-v1320)), the matching service turns away three kinds of request:

- a poll or task sent to a partition outside the current read count
- a new task sent to a partition being removed
- a request from a frontend whose partition counts are well out of date

The frontend then takes the current counts from the reply and sends the request again, once, to a valid partition. Workers normally never see this. The safeguard does not cover counts you set by hand with `matching.numTaskqueueReadPartitions` and `matching.numTaskqueueWritePartitions`, so the ordering rule above still applies to them.

---

## Scoping the Change: Namespace, Task Queue, or Task Type

The `constraints` block on `matching.numTaskqueueReadPartitions` / `matching.numTaskqueueWritePartitions` decides **what** the change applies to:

| `constraints` | Applies to |
|---|---|
| omitted / `{}` | every task queue in the cluster, across all namespaces |
| `namespace` | every task queue in that namespace |
| `namespace` + `taskQueueName` | that one task queue name — **both** its workflow and activity queues (what the examples below use) |
| `namespace` + `taskQueueName` + `taskType` | one task type of that name only |

This applies to **normal** task queues only (as covered in [the three kinds](#what-are-task-queue-partitions) above). A name's workflow and activity queues are partitioned independently, so the scopes above change **both** — to change just one, add a **`taskType`** constraint with value `Activity` or `Workflow`:

```yaml
# Activity queue only — the workflow queue of this name keeps its own (default) count
matching.numTaskqueueReadPartitions:
  - value: 8
    constraints:
      namespace: 'your-namespace'
      taskQueueName: 'your-task-queue'
      taskType: Activity
matching.numTaskqueueWritePartitions:
  - value: 8
    constraints:
      namespace: 'your-namespace'
      taskQueueName: 'your-task-queue'
      taskType: Activity
```

The step-by-step increase and decrease procedures later in this playbook use `namespace` + `taskQueueName` (no `taskType`), so they change both the workflow and activity queues of the name. The procedure is identical either way — add a `taskType` constraint to those steps to change just one type.

---

## Where a Task Queue's Dispatch Rate Limit Comes From

An activity task queue can have a limit on how many tasks per second SDK workers polling that task queue can receive from it. This playbook calls it **the task queue's rate limit**.

**The task queue's rate limit applies to activity task queues.** Workflow task queues can't have one. Nexus task queues can, but only through the task queue's config, and this playbook does not cover them.

The task queue's rate limit is one number for the whole task queue, and it comes from one of two places:

| Where the task queue's rate limit comes from | Operation that carries it | How to set the limit | When the limit is used |
|---|---|---|---|
| The task queue's config (server v1.29.0+) | `UpdateTaskQueueConfig`, field `update_queue_rate_limit` | The Temporal CLI command `temporal task-queue config set --task-queue <name> --task-queue-type activity --queue-rps-limit <tasks per second>` (CLI v1.6.0+). Add `--queue-rps-limit-reason "<text>"` to record why it was set. | Always, once it is set. It replaces the worker value, whether that is higher or lower. |
| The SDK worker options | `PollActivityTaskQueue`, field `task_queue_metadata.max_tasks_per_second`, sent with every poll | Go SDK `TaskQueueActivitiesPerSecond`, Java SDK `setMaxTaskQueueActivitiesPerSecond` | Only when the task queue's config has no limit |

**A limit set with the `UpdateTaskQueueConfig` operation overrides the limit that workers send with `PollActivityTaskQueue` operations.** Workers keep sending their value with every poll, but the matching service ignores the worker value while the task queue's config has a limit. Removing the limit from the task queue's config hands control back to the worker value.

> **Test cluster result:** a limit in the task queue's config replaced the worker value within a second, and removing the limit brought the worker value back.
>
> - **Goal:** check which limit the matching service enforces when the task queue's config and the workers both set one.
> - **Setup:** server v1.32.2, one task queue partition, Go SDK workers with `TaskQueueActivitiesPerSecond` set to 20, and a steady supply of activity tasks.
> - With only the worker value, the matching service dispatched 20 tasks per second.
> - After `--queue-rps-limit 5`, the matching service dispatched 5 tasks per second, starting the next second.
> - After `--queue-rps-limit default`, the matching service dispatched 20 tasks per second again.

To check and change the task queue's rate limit with the Temporal CLI:

- **The limit set with `UpdateTaskQueueConfig`** is shown by the Temporal CLI command `temporal task-queue config get --task-queue <name> --task-queue-type activity`, with its reason and who set it and when. If a limit is shown there, that limit replaces the limits SDK workers send.
- **The limit each SDK worker sends** is shown by the Temporal CLI command `temporal task-queue describe --task-queue <name> --task-queue-type activity`, in the `RatePerSecond` column of its Pollers table, one row per SDK worker. A `RatePerSecond` of `100000` means the SDK worker set no limit. The `RatePerSecond` column keeps showing the SDK worker's own limit while a limit in the task queue's config overrides it, so read `config get` first.
- **To remove the limit set with `UpdateTaskQueueConfig`**, run the Temporal CLI command `temporal task-queue config set --task-queue <name> --task-queue-type activity --queue-rps-limit default`. The command removes only the limit in the task queue's config. The limits SDK workers send are not changed, and the matching service goes back to using them.

**A limit of `0` set with `UpdateTaskQueueConfig` stops all dispatch from the task queue.** Tasks wait in the backlog until the limit is raised or removed, and then reach SDK workers right away. A limit of `0` is the way to stop a task queue on purpose, but the text output of the Temporal CLI command `temporal task-queue config get` shows a limit of `0` as "Not Set", the same as no limit. With `-o json`, a limit of `0` shows as `"rateLimit": {}`, and a task queue with no limit has no `rateLimit` field.

> **Recommendation:** when you set a limit of `0`, always add `--queue-rps-limit-reason "<text>"`. The **Reason** column of `config get` then shows why the task queue is stopped, and an operator who sees "Not Set" next to a reason knows to check with `-o json`.

**A task queue stopped by a limit of `0` shows tasks waiting while SDK workers wait for tasks.** On the Temporal Task Queue Partitions dashboard, **[Approximate Backlog Count by Partition](../observability/dashboards/server/task-queue-partitions-readme.md#row-1--per-partition-backlog-drain--writeread-detection)** and **[Approximate Backlog Age by Partition](../observability/dashboards/server/task-queue-partitions-readme.md#row-1--per-partition-backlog-drain--writeread-detection)** rise, while **[Waiting Worker Polls by Partition (v1.32.0+)](../observability/dashboards/server/task-queue-partitions-readme.md#row-5--server-managed-partitions-and-backlog-routing-v1320)** stays at the number of polls the SDK workers hold open. The backlog panels update once a minute by default (see [Backlog panels update about once a minute](#backlog-panels-update-about-once-a-minute)). No panel shows the task queue's rate limit itself, so confirm with `config get -o json`.

> **Test cluster result:** a limit of `0` held every task until the limit was removed, and the text output of `config get` showed the limit of `0` as "Not Set".
>
> - **Goal:** check what a limit of `0` does to dispatch, how the Temporal CLI shows it, and what the Temporal Task Queue Partitions dashboard shows while it is set.
> - **Setup:** server v1.32.2, 4 task queue partitions, Go SDK workers holding 20 polls open with no worker limit, and 10 activity tasks scheduled at once. The limit of `0` was set before the tasks arrived and removed about 100 seconds later.
> - No task was dispatched for 98 seconds. All 10 tasks started within 20 milliseconds of the limit being removed.
> - `config get` showed "Not Set" both with the limit of `0` and after the limit was removed. The **Reason** column showed the reason given with the limit of `0`, and was empty after the limit was removed.
> - While the limit of `0` was set, **[Approximate Backlog Count by Partition](../observability/dashboards/server/task-queue-partitions-readme.md#row-1--per-partition-backlog-drain--writeread-detection)** showed 10 tasks, **[Approximate Backlog Age by Partition](../observability/dashboards/server/task-queue-partitions-readme.md#row-1--per-partition-backlog-drain--writeread-detection)** showed about 60 seconds, and **[Waiting Worker Polls by Partition (v1.32.0+)](../observability/dashboards/server/task-queue-partitions-readme.md#row-5--server-managed-partitions-and-backlog-routing-v1320)** showed all 20 polls waiting.

**The task queue's rate limit is split evenly across the task queue's read partitions.** Each partition enforces its own share, which is the task queue's rate limit divided by `matching.numTaskqueueReadPartitions` (`4` by default). For example, a limit of 100 tasks per second on 4 read partitions lets each partition dispatch 25 tasks per second. Adding partitions does not raise the total, because each partition gets a smaller share of the same limit. [Defaults and Sizing](#defaults-and-sizing) shows what the split does to short bursts.

**A per-partition cap from dynamic config applies on top of the task queue's rate limit.** No partition dispatches more tasks per second than the lower of two settings:

- `admin.matchingNamespaceTaskqueueToPartitionDispatchRate`, `1000` by default, settable per namespace and task queue.
- `admin.matchingNamespaceToPartitionDispatchRate`, `10000` by default, settable per namespace.

At the default values the per-partition cap is 1,000 tasks per second, so a task queue with 4 read partitions is capped at 4 × 1,000 = 4,000 tasks per second. When neither the task queue's config nor the SDK workers set a limit, the per-partition cap is the only limit.

**A partition reaches the per-partition cap only if the database keeps up with its backlog.** Tasks that wait in the backlog are written to the database and read back before they are dispatched, so under load the database usually decides how many tasks per second a partition dispatches, not the per-partition cap. [How a partition's throughput works](#how-a-partitions-throughput-works) explains the real limit and how to size partitions for it.

**On server v1.29.0 through v1.32.3, lowering a per-partition cap setting may not slow a task queue down.** In server v1.29.0 through v1.32.3, when a matching instance starts serving a partition, it does not apply the per-partition cap. The partition starts enforcing the cap only after one of the following changes while the same matching instance is serving it:

- a limit is set or changed with `UpdateTaskQueueConfig`;
- an SDK worker sends a limit whose share per partition is lower than the per-partition cap;
- `admin.matchingNamespaceTaskqueueToPartitionDispatchRate` or `admin.matchingNamespaceToPartitionDispatchRate` is changed in dynamic config.

Server releases before v1.29.0 apply the per-partition cap as soon as a matching instance starts serving the partition.

**A task queue that relies on the per-partition cap alone has no cap at all on server v1.29.0 through v1.32.3.** Relying on the per-partition cap alone means no limit set with `UpdateTaskQueueConfig`, no SDK worker limit below the per-partition cap, and no change to `admin.matchingNamespaceTaskqueueToPartitionDispatchRate` or `admin.matchingNamespaceToPartitionDispatchRate` since a matching instance started serving the partition. The partition loses the cap again each time a matching instance starts serving it again, for example after the matching instance restarts.

> **Test cluster result:** a per-partition cap set before a matching instance started serving the partition was not enforced, and the same cap was enforced after it was changed while the partition was being served.
>
> - **Goal:** check whether the per-partition cap limits dispatch on a task queue that has no limit in its config and no worker limit, and whether it still does after the matching instances restart.
> - **Setup:** server v1.32.2, one task queue partition, Go SDK workers that sent no limit, nothing set with `UpdateTaskQueueConfig`, and `admin.matchingNamespaceToPartitionDispatchRate` set to 5 on purpose, far below its default, so that any cap would show.
> - With the cap of 5 set before a matching instance started serving the partition, all 60 waiting tasks started within 150 milliseconds.
> - After the cap was changed to 6 while the same matching instance was serving the partition, a second batch of tasks was dispatched at about 6 tasks per second.
> - On a new task queue, whose partition was first served with the cap already at 6, all 60 waiting tasks again started within 150 milliseconds.
> - On a second task queue, `admin.matchingNamespaceTaskqueueToPartitionDispatchRate` was set to 6 and enforced at 6 tasks per second. After both matching instances were restarted, with the cap still at 6, all 40 waiting tasks on that task queue started within 150 milliseconds.

**A per-partition cap of `0` is not the best way to stop a task queue on purpose.** Setting `admin.matchingNamespaceTaskqueueToPartitionDispatchRate` or `admin.matchingNamespaceToPartitionDispatchRate` to `0` stops SDK workers from receiving tasks from every task queue the setting covers. Two things make a cap of `0` harder to use than a limit of `0` set with `UpdateTaskQueueConfig`:

- **Setting the cap to `0` may not stop the task queue.** On server v1.29.0 through v1.32.3, a matching instance that starts serving a partition after the cap was set to `0` ignores the cap, so SDK workers polling that partition keep receiving tasks.
- **Setting the cap back from `0` does not start the task queue again right away.** Tasks that waited while the cap was `0` keep waiting until a new poll from an SDK worker, or a new task, reaches the partition. The test cluster result below shows how long that took.

**To stop a task queue on purpose, set a limit of `0` with `UpdateTaskQueueConfig`.** SDK workers then receive no tasks from that task queue, and the tasks wait in the backlog. When the limit is removed, SDK workers receive the waiting tasks right away.

> **Test cluster result:** a per-partition cap of `0` set while the partition was being served stopped dispatch, and removing the cap restarted dispatch only about 45 seconds later.
>
> - **Goal:** check what a per-partition cap of `0` does, and how fast dispatch restarts when the cap is removed.
> - **Setup:** server v1.32.2, 4 task queue partitions, Go SDK workers holding 20 polls open, and 20 activity tasks. `admin.matchingNamespaceTaskqueueToPartitionDispatchRate` was set to `0` for that activity task queue only, while its partitions were being served.
> - While the cap was `0`, no task was dispatched, and all 20 tasks waited.
> - After the cap was removed, no task was dispatched for about 44 seconds. Then 17 tasks started at once, and the last 3 about 7 seconds later.
> - On another task queue, `admin.matchingNamespaceToPartitionDispatchRate` was set to `0` before its partitions were first served. All 20 tasks started within 41 milliseconds.

> **Recommendation:** on server v1.29.0 through v1.32.3, if a task queue needs a dispatch limit, set the task queue's rate limit with `UpdateTaskQueueConfig` or with the SDK worker option. Do not rely on the per-partition cap to limit dispatch on those versions.

**An activity task queue can also limit each fairness key separately.** A fairness key is a value set on each activity task (the `fairness_key` field of the task's priority) that groups tasks, for example by customer. The limit is set with `UpdateTaskQueueConfig`, using the Temporal CLI command `temporal task-queue config set --task-queue <name> --task-queue-type activity --fairness-key-rps-limit-default <tasks per second>` (server v1.29.0+, CLI v1.6.0+). The fairness key limit works like the task queue's rate limit in four ways:

- The fairness key limit is split evenly across the read partitions.
- After a quiet period, the tasks for one fairness key can briefly start faster than the fairness key limit, because each partition can start a few tasks for that key at once. For example, with a fairness key limit of 5 tasks per second on 4 partitions, up to 8 tasks for one key can start at once, 2 from each partition. On 1 partition, up to 6 can start at once. The burst table in [Defaults and Sizing](#defaults-and-sizing) has the formula.
- A key whose tasks carry a fairness weight (the `fairness_weight` field) gets the fairness key limit multiplied by that weight. A weight of 2 doubles the limit for that key.
- The fairness key limit applies on the priority matcher even with `matching.enableFairness` off (see [Which Matcher Are You On?](#which-matcher-are-you-on-classic-vs-priority)). The classic matcher does not enforce it.

> **Test cluster result:** with fairness off, the fairness key limit held each key to its limit, and a weight of 2 doubled the limit for one key.
>
> - **Goal:** check whether the fairness key limit applies on the priority matcher with `matching.enableFairness` off, and how the fairness weight changes it.
> - **Setup:** server v1.32.2, priority matcher, `matching.enableFairness` off, one task queue partition, a fairness key limit of 2 tasks per second, and activity tasks spread over fairness keys A and B.
> - Keys A and B were each dispatched at 2 tasks per second.
> - With the tasks for key A carrying a fairness weight of 2, key A was dispatched at about 4 tasks per second, and key B stayed at 2.

**A task's priority does not raise the fairness key limit.** The matching service tracks the fairness key limit by fairness key only, and the task's priority key (the `priority_key` field) is not part of it. Tasks with a higher priority are dispatched before the key's other tasks, but all of the key's tasks together still get no more than the fairness key limit. To give one fairness key a higher limit, use a fairness weight, not a priority key.

**The task queue's rate limit and the fairness key limit both limit how many tasks start each second, not how many activities run at the same time.** With activities that take several seconds each, many activities for one key can be running at the same time. A downstream system that can take only a fixed number of requests at once needs that number enforced somewhere else, because neither limit enforces it.

> **Test cluster result:** with tasks for one fairness key spread over 5 priority keys, the key stayed at its fairness key limit of 5 tasks per second after a first burst of 8.
>
> - **Goal:** check whether priority keys raise the fairness key limit, and how many tasks for one key start at once on 4 partitions.
> - **Setup:** server v1.32.2, priority matcher, `matching.enableFairness` off, and 4 task queue partitions. A fairness key limit of 5 tasks per second was set with `UpdateTaskQueueConfig`, and Go SDK workers held 20 polls open. Then 60 activity tasks for fairness key A were scheduled at once, spread over priority keys 1 to 5. The test was run twice.
> - In both runs, 8 tasks started within 30 milliseconds, and 12 within the first second.
> - Over the next 4 seconds, 20 more tasks started in each run, 5 per second on average. In single seconds, up to 8 tasks started, because each partition dispatches its share of the limit on its own.

[Defaults and Sizing](#defaults-and-sizing), next, uses the task queue's rate limit and the per-partition cap to size partitions, because the two together decide how many tasks per second a task queue can dispatch.

---

## Defaults and Sizing

- **Default: 4 partitions** — `matching.numTaskqueueReadPartitions` and `matching.numTaskqueueWritePartitions` both default to 4 for a **normal** task queue (your own workflow and activity queues).
- **Each loaded partition also makes one database read a minute, even with no tasks**, to confirm which matching instance owns it. [Idle Cluster Resource Utilization](./idle-cluster-resource-utilization.md#32-database-calls-made-once-for-the-whole-cluster) shows what that adds for the worker service's own internal task queues.
- More partitions can raise a task queue's throughput ceiling, but each one adds load on the matching hosts. Increase only when the queue needs it — see [When to Increase Partitions](#when-to-increase-partitions).
- For low-traffic task queues, reducing partitions down to 1 can be beneficial to reduce resource consumption on matching hosts.
- **Setting partitions to 1 also gives the closest control over the task queue's rate limit** (see [Where a Task Queue's Dispatch Rate Limit Comes From](#where-a-task-queues-dispatch-rate-limit-comes-from)). Each read partition enforces its own share of the task queue's rate limit, which is the limit divided by `matching.numTaskqueueReadPartitions`. After a quiet period, each partition can start a few tasks at once before the partition falls back to its share of the limit. Those tasks add up across the partitions, so the whole task queue can briefly go above the limit. How many tasks one partition can start at once depends on the matcher (see [Which Matcher Are You On?](#which-matcher-are-you-on-classic-vs-priority)):

  | Matcher | Burst per partition | Limit of 10 tasks per second on 4 partitions | Limit of 10 tasks per second on 1 partition |
  |---|---|---|---|
  | Priority matcher, the default from v1.31.0 | `floor(limit ÷ numReadPartitions) + 1` | floor(10 ÷ 4) + 1 = 3 per partition, up to 3 × 4 = 12 for the task queue | floor(10 ÷ 1) + 1 = 11 |
  | Classic matcher | `ceil(limit ÷ numReadPartitions)` | ceil(10 ÷ 4) = 3 per partition, up to 3 × 4 = 12 for the task queue | ceil(10 ÷ 1) = 10 |

  `floor` rounds down to a whole number, and `ceil` rounds up. The two formulas give different bursts whenever the limit divides evenly by the number of read partitions. For example, a limit of 10 tasks per second on 2 partitions gives a burst of 6 + 6 = 12 on the priority matcher and 5 + 5 = 10 on the classic matcher.

  **One partition keeps bursts closest to the task queue's rate limit**, at most one task over on the priority matcher and none over on the classic matcher. More partitions keep the rate over several seconds near the limit, but let short bursts go further over it.

  > **Test cluster result:** on the priority matcher, a limit of 10 tasks per second let 11 tasks through at once on 1 partition, and 11 or 12 on 4 partitions.
  >
  > - **Goal:** measure how many tasks start at once after a quiet period, under a limit of 10 tasks per second.
  > - **Setup:** server v1.32.2, priority matcher, Go SDK workers holding 20 polls open, a limit of 10 tasks per second set with `UpdateTaskQueueConfig`, and more activity tasks scheduled at once than the limit allows in one second. The 1-partition test and the 4-partition test were each run twice.
  > - On 1 partition, 11 tasks started at once in both runs, followed by 10 tasks per second.
  > - On 4 partitions, 12 tasks started at once in one run and 11 in the other.

- **The task queue's rate limit and the partition count together decide how many tasks per second a task queue can dispatch, so size them together.** A task queue dispatches no more than the lower of two numbers:
  - the task queue's rate limit;
  - the number of read partitions × the number of tasks per second one partition can sustain.

  Adding partitions does not raise the task queue's rate limit. The limit is split evenly across the read partitions, so each new partition only gets a smaller share of the same total. How many tasks per second one partition can sustain depends mostly on the database, because tasks that wait in the backlog are written to the database and read back (see [How a partition's throughput works](#how-a-partitions-throughput-works)). As a planning number, size each partition for about **500 tasks per second**, half the default per-partition cap of 1,000. The planning number is a rule of thumb, not a guarantee.

  **A task queue's rate limit above the number of read partitions × 500 tasks per second is more than the partitions are planned for.** The partitions then limit the task queue before its rate limit does. If the downstream system behind the SDK workers needs a higher rate, raise the partition count as well. For example, a limit of 3,000 tasks per second on 4 partitions is planned for only 4 × 500 = 2,000 tasks per second. To plan for 3,000, run 3,000 ÷ 500 = 6 partitions.

[How to Increase Partitions](#how-to-increase-partitions), next, gives the steps for raising a task queue's partition count without stranding tasks. [When to Increase Partitions](#when-to-increase-partitions) and [How to Decrease Partitions](#how-to-decrease-partitions) cover when a task queue needs more partitions and how to lower the count.

---

## How to Increase Partitions

Increasing takes **two steps**: raise the read count first, then the write count. Keeping read ahead of write is what holds `Write ≤ Read` the whole way through — it's the mirror image of the decrease procedure.

### Required order

The examples below raise **one** task queue from the default 4 to 8 using a per–task-queue override (matched on `namespace` + `taskQueueName`), leaving every other task queue at 4. Both entries live in the same key: the unconstrained `value: 4` is what all task queues get, and the constrained `value: 8` overrides just the one you name — the more specific entry always wins. That first `value: 4` only restates the built-in default; keep it to pin the default explicitly, or drop it to leave whatever cluster-wide default you already have untouched.

**Step 1 — Increase read partitions first**

Raise `matching.numTaskqueueReadPartitions` for that task queue to the target value. Workers begin polling the new partitions while they are still empty — no tasks are written to them yet.

```yaml
matching.numTaskqueueReadPartitions:
  - value: 4              # cluster-wide default — all other task queues
  - value: 8              # override: raise just this one queue
    constraints:
      namespace: 'your-namespace'
      taskQueueName: 'your-high-traffic-tq'
```

**Step 2 — Increase write partitions**

Once the read change has propagated to the matching hosts, raise `matching.numTaskqueueWritePartitions` for the same task queue to match. Every partition that now receives tasks is already in the read range, so workers' pollers can reach it — you are not writing to a partition no poller is able to poll.

```yaml
matching.numTaskqueueWritePartitions:
  - value: 4              # cluster-wide default — all other task queues
  - value: 8              # override: now match write to read for this queue
    constraints:
      namespace: 'your-namespace'
      taskQueueName: 'your-high-traffic-tq'
```

Make these as **two separate edits** — raise read, wait, then raise write. The file-based dynamic config client polls for changes on an interval (10s in the standard server config, 5s minimum), so pausing at least one interval between the edits lets every matching host pick up the higher read count before the higher write count. Combining them into one edit risks a host seeing the new write count before the new read count and briefly routing tasks to partitions no poller reads directly (added forwarding latency until it corrects).

Then verify the change landed cleanly — see [Monitoring After an Increase](#monitoring-after-an-increase).

---

## When to Increase Partitions

**Quick reference — does this partition need more capacity?**

```
A partition's real throughput = the SLOWEST of three ceilings:

  1. sync match             hand task straight to a poller (in-memory)   fastest, rarely the limit
  2. backlog write          persist tasks to the DB                    | the backlog path is
  3. backlog read+dispatch  read tasks back out, dispatch to pollers   | what decides under load

Before you add partitions:
  - Size so the BACKLOG stays small at PEAK load (aim: backlog age < 5s) — not by the sync-match rate.
  - More partitions aren't free: each adds matching-host load and needs pollers to cover it.
  - Then work through the RECOMMENDATIONS below:
      1. Find out WHY the write path is behind — partitions help in only one case
      2. Confirm matching is the bottleneck   — not pollers, the DB, or busy workflows
      3. Partitions WON'T drain a backlog that already exists

These signals are on the companion dashboard — per partition for backlog & write, per queue for the rule-outs.
```

### How a partition's throughput works

A partition's real limit is the **slowest** of the three paths in the card above. Sync match (path 1) hands a task to a waiting poll in memory, and is usually much faster than the two **backlog** paths, which go through the database. So size for the backlog paths, writing tasks to the database and then reading them back and dispatching them.

**The per-partition cap is a separate upper limit that a partition reaches only if all three paths keep up.** The per-partition cap is `admin.matchingNamespaceTaskqueueToPartitionDispatchRate`, 1,000 tasks per second by default. On server v1.29.0 through v1.32.3 the per-partition cap is often not enforced at all, as [Where a Task Queue's Dispatch Rate Limit Comes From](#where-a-task-queues-dispatch-rate-limit-comes-from) explains.

A task only falls to the backlog when sync match can't place it. Matching first holds it for up to `matching.syncMatchWaitDuration` (200ms) hoping a poller frees up; if none does, it spools the task to the database so it isn't lost while it waits. And once the backlog head is older than `matching.backlogNegligibleAge` (5s), matching stops sync-matching altogether and spools straight to the backlog, to keep dispatch roughly in order. Those backlog writes and reads are batched (up to 100 tasks per write, 1,000 per read) but still database round-trips — far slower than an in-memory hand-off.

**So tune to the backlog, not the sync-match rate.** A high sync-match rate just means workers are keeping up *right now* — it says nothing about how the partition copes under load. What you actually want is a partition sized so that, under your **expected peak workload**, the backlog stays **small and draining** rather than growing. Validate it like any capacity change: load-test with the workload you expect, watch the backlog panels, and pick the *smallest* partition count that keeps the backlog low. A good target is to hold **Approximate Backlog Age by Partition** under `matching.backlogNegligibleAge` (5s) — cross it and matching stops sync-matching entirely (as above), pushing every task onto the slower database-bound backlog path. (More partitions aren't free either, so smallest-that-keeps-up beats biggest.)

### What to watch on the dashboard

There's no single "add partitions now" metric — you'll generally just see latency rising. Instead you read each ceiling off its panels on the [companion dashboard](../observability/dashboards/server/task-queue-partitions-readme.md) (backlog and write signals per partition, rule-outs per queue), and each of the three shows up differently:

**Backlog write (path 2) — can matching persist tasks fast enough?**
**Watch: Task Write Throttle Count by Partition** (`task_write_throttle_count`). Any non-zero rate means that partition's write buffer (`matching.outstandingTaskAppendsThreshold`, 250 pending writes) is full and it's rejecting the task-writes history sends it — the write path is saturated, and the panel shows you *which* partition. Two companions on the same row: **Resource Exhausted by Cause** shows those same rejections from history's side (`AddActivityTask` / `AddWorkflowTask`, `SystemOverloaded` cause), and **Task Write Latency by Partition** rising means the database writes themselves are getting slow.

**Backlog read + dispatch (path 3) — can it drain the backlog fast enough?**
**Watch: Approximate Backlog Count** and **Approximate Backlog Age by Partition** (`approximate_backlog_count` / `approximate_backlog_age_seconds`). Bad looks like a backlog that **keeps growing and won't drain** — a short one that forms and clears is normal. There's no single metric for this ceiling, so confirm with **Async Match Latency by Partition** (`asyncmatch_latency`) climbing at the same time: together they mean tasks are arriving faster than the partition can read them back out and hand them to pollers.

**Sync match (path 1) is usually fine and rarely the real limit.**
No panel shows this path directly. Read it off the same **[Approximate Backlog Count by Partition](../observability/dashboards/server/task-queue-partitions-readme.md#row-1--per-partition-backlog-drain--writeread-detection)** and **[Approximate Backlog Age by Partition](../observability/dashboards/server/task-queue-partitions-readme.md#row-1--per-partition-backlog-drain--writeread-detection)** panels. When a partition reaches the task queue's rate limit or the per-partition cap, sync match cannot hand out tasks in time, and the tasks wait in the backlog instead.

No released server version emits a metric for dispatch rate limiting on the default priority matcher. To check the task queue's rate limit, use the signs under the table in [what to check before you increase partitions](#recommendations-before-you-increase).

### Recommendations: before you increase

Adding partitions helps in **one** situation: a partition's own **write** or **read + dispatch** path is maxed out while your database and matching hosts still have room to spread the work wider. Every other bottleneck is somewhere partitions can't reach — and spreading the same pollers across more partitions can even make things *worse*. So before you increase, check whether the dashboard is pointing at one of these instead:

| If the dashboard shows… | The bottleneck is likely… | Do this instead of adding partitions |
|---|---|---|
| Write throttling **with** rising **Task Write Latency** | the database write path itself | Scale the database — every partition writes to the *same* DB, so more of them won't help |
| Write throttling but **Task Write Latency** looks fine | the matching service's limit on database requests, `matching.persistenceMaxQPS` per pod (3,000 by default), or `matching.persistenceGlobalMaxQPS` across all matching pods when set | If the database has headroom, raise the limit in force. With `matching.persistenceGlobalMaxQPS` set, more matching pods do not raise the total ([baseline persistence limits](./production-baseline-dynamic-config.md#34-persistence-limits)). A larger `matching.maxTaskBatchSize` (100) also drains the write buffer in fewer round-trips |
| High **Schedule to Start Latency** while the backlog is small or empty | too few worker pollers — not matching | Raise poller / slot counts. More partitions would spread the same pollers thinner, sending *more* tasks to the root before a worker picks them up |
| A backlog stays while SDK workers' polls wait, and the task queue dispatches at about its rate limit | the task queue's rate limit, often set on purpose to protect a downstream system | Neither more pollers nor more partitions help. See **When the task queue's rate limit is the bottleneck**, under this table |
| High **Persistence Latency** (Update / CreateWorkflowExecution) | the history → database write path | Address the database; adding partitions doesn't touch this path |
| **Busy Workflow Throttling** climbing | workflow-level lock contention on history (`history.cacheNonUserContextLockTimeout`) | Not a matching bottleneck — partitions won't help |
| Matching hosts already hot (CPU / memory) | matching-fleet capacity | Scale out matching hosts first — each partition is loaded and served in memory on a host |

**When the task queue's rate limit is the bottleneck.** The task queue's rate limit is the bottleneck when the following show at the same time:

- **[Approximate Backlog Count by Partition](../observability/dashboards/server/task-queue-partitions-readme.md#row-1--per-partition-backlog-drain--writeread-detection)** stays above zero.
- **[Waiting Worker Polls by Partition (v1.32.0+)](../observability/dashboards/server/task-queue-partitions-readme.md#row-5--server-managed-partitions-and-backlog-routing-v1320)**, or **[Total Concurrent Pollers](../observability/dashboards/server/temporal-server-readme.md#15-pollers)** on servers before v1.32.0, shows SDK workers' polls waiting for tasks.
- The **TasksDispatchRate** column of the Temporal CLI command `temporal task-queue describe --task-queue <name> --task-queue-type activity` holds at about the task queue's rate limit.

Adding pollers or partitions does not help, because the task queue's rate limit is split across the partitions. To raise the task queue's rate limit:

- **Find where the limit was set** with the Temporal CLI command `temporal task-queue config get`. If `config get` shows a limit, change that limit with the Temporal CLI command `temporal task-queue config set`. If `config get` shows no limit, change the SDK worker option instead. [Where a Task Queue's Dispatch Rate Limit Comes From](#where-a-task-queues-dispatch-rate-limit-comes-from) shows both ways.
- **Raise the limit only if the downstream system can take more.** Otherwise the backlog is the intended pacing, and the idle pollers can be scaled down.

> **Test cluster result:** with a backlog, the **TasksDispatchRate** column of the Temporal CLI command `temporal task-queue describe` held at the task queue's rate limit.
>
> - **Goal:** check that the Temporal CLI command `temporal task-queue describe` shows when a task queue is held at its rate limit.
> - **Setup:** server v1.32.2, 4 task queue partitions, a limit of 5 tasks per second set with `UpdateTaskQueueConfig`, Go SDK workers holding 20 polls open, and 300 activity tasks scheduled at once.
> - While the backlog drained from 184 to 56 tasks, **TasksDispatchRate** read 5.29 and then 5.11 tasks per second.

**If no row of the table above matches, adding partitions is the right move.** Adding partitions is right when a panel in the **[Per-Partition Backlog](../observability/dashboards/server/task-queue-partitions-readme.md#row-1--per-partition-backlog-drain--writeread-detection)** or **[Backlog Write](../observability/dashboards/server/task-queue-partitions-readme.md#row-3--backlog-write-path-2-ceiling)** row of the Task Queue Partitions dashboard shows a partition at its limit, while the database and the matching hosts still have room. More partitions give more parallel write and read loops, spread across more matching hosts.

**And even then, partitions won't drain a backlog that already exists** — they only let *new* work skip ahead of the old pile. This one trips people up often enough to have its own section: see [Adding Partitions Won't Drain an Existing Backlog](#adding-partitions-wont-drain-an-existing-backlog).

---

## Adding Partitions Won't Drain an Existing Backlog

Adding partitions does not drain a backlog that has already built up. This is a common thing to try when a task queue has a large backlog, so it's worth knowing why it doesn't work.

A partition's backlog is never moved to another partition. A task stays on the partition it was written to until a poller reads it from there, and nothing rebalances an existing backlog across partitions. So if one partition already holds 700k tasks, adding partitions has no effect on those 700k tasks — they remain on their original partition.

New partitions only affect new tasks: they give new work somewhere else to land, so it isn't queued behind the existing backlog. There is a trade-off. A new partition starts with no tasks of its own, so its pollers are forwarded to partitions that do have tasks, and that forwarding is rate-limited (`matching.forwarderMaxOutstandingPolls`, 1 in-flight poll per partition; `matching.forwarderMaxRatePerSecond`, 10 per second). Spreading the same number of pollers across more partitions can reduce the overall dispatch rate rather than raise it.

A backlog shrinks as its partitions are read and their tasks are dispatched to SDK workers, so two things decide how fast the backlog shrinks:

- **Worker capacity.** If there aren't enough pollers or activity slots to take tasks as fast as they can be read, the backlog drains slowly regardless of anything else. Add pollers or activity slots, or use faster workers.
- **Rate limits on reading and dispatching backlog tasks.** Three kinds of limit can slow how fast a backlog shrinks:
  - **Database reads.** `matching.persistenceMaxQPS` limits each matching pod to 3,000 database requests per second by default. When `matching.persistenceGlobalMaxQPS` is set, it limits all matching pods together instead. `matching.persistenceNamespaceMaxQPS` can set a lower limit for one namespace on each matching pod. `matching.persistenceNamespaceMaxQPS` is `0` by default, which means one namespace can use the whole per-pod limit. The [Production Dynamic Config — Baseline](./production-baseline-dynamic-config.md) playbook sets all three ([Persistence limits](./production-baseline-dynamic-config.md#34-persistence-limits)).
  - **The task queue's rate limit.** A limit set with `UpdateTaskQueueConfig` or with an SDK worker option also applies to tasks read from the backlog. The paragraph **When the task queue's rate limit is the bottleneck**, under the table in [what to check before you increase partitions](#recommendations-before-you-increase), shows how to tell when the task queue's rate limit holds a backlog back.
  - **The per-partition cap.** `admin.matchingNamespaceTaskqueueToPartitionDispatchRate`, 1,000 tasks per second for each partition by default, also applies to tasks read from the backlog. On server v1.29.0 through v1.32.3 the per-partition cap is often not enforced, as [Where a Task Queue's Dispatch Rate Limit Comes From](#where-a-task-queues-dispatch-rate-limit-comes-from) explains.

  If one of these limits keeps the backlog from shrinking while the database and the matching hosts still have room, raising that limit lets SDK workers receive the waiting tasks sooner. If the database or the matching hosts are already at their own limit, raising a rate limit does not help.

**To shrink a backlog that already exists, work through these three steps in order:**

1. Check whether one of the rate limits above keeps the backlog from shrinking. For the task queue's rate limit, use the signs in [what to check before you increase partitions](#recommendations-before-you-increase).
2. Add pollers or activity slots if the SDK workers cannot take tasks as fast as they can be read.
3. Raise a rate limit only if the database, the matching hosts or the downstream system behind that rate limit has room.

**[Approximate Backlog Count by Partition](../observability/dashboards/server/task-queue-partitions-readme.md#row-1--per-partition-backlog-drain--writeread-detection)** and **[Approximate Backlog Age by Partition](../observability/dashboards/server/task-queue-partitions-readme.md#row-1--per-partition-backlog-drain--writeread-detection)** should come down as you work through these steps. If both panels stay flat, the partitions are at the limit of how fast they can read tasks from the database and dispatch them, as [How a partition's throughput works](#how-a-partitions-throughput-works) explains. More partitions would not raise that limit for the existing backlog.

**In short, add partitions to raise a task queue's throughput before a backlog forms.** To shrink a backlog that already exists, add worker capacity and raise any rate limit that keeps the backlog from shrinking.

---

## Monitoring After an Increase

Open the dashboard on the queue you changed (`namespace` / `taskqueue` / `task_type`) and confirm three things:

1. **The new partitions are receiving and dispatching work.** After you raise write, **Tasks Added by Partition** should climb on the new high-index partitions (`Read-1 … newRead-1`). That's the direct confirmation they're in use — it stays non-zero even when a partition sync-matches everything and shows no backlog (so a new partition with zero backlog is fine, not a problem). Two failure signatures: if **Tasks Added** stays flat on a new partition, tasks aren't landing there and the write-count change didn't take; if **Tasks Added** climbs but that partition's **Approximate Backlog Age by Partition** also climbs and won't drain, tasks are landing but no worker is polling it — the read-count change didn't propagate, or workers didn't reconnect.

2. **The signal you acted on is receding.** Whatever drove the increase should ease on its panel. **[Async Match Latency by Partition](../observability/dashboards/server/task-queue-partitions-readme.md#row-2--sync-match--dispatch-path-1-ceiling)** should fall, or the backlog on **[Approximate Backlog Count by Partition](../observability/dashboards/server/task-queue-partitions-readme.md#row-1--per-partition-backlog-drain--writeread-detection)** should shrink.

3. **The write count didn't end up higher than the read count.** SDK workers only poll partitions up to the read count. If the write count is higher, tasks also land on partitions at or above the read count, which no SDK worker polls directly. What happens to those tasks depends on whether the partition stays loaded on a matching instance:

   - While the partition stays loaded, the partition passes its tasks on to a partition that is polled, so the tasks reach SDK workers late.
   - If the partition unloads before its tasks are passed on, the tasks wait in the database until the partition loads again.

   On the backlog panels this looks like a higher-numbered partition whose backlog stays up or keeps climbing. If you see a backlog like that, the read count is set too low for the write count. Fix the counts with [Detecting and Fixing an Existing `Write > Read` Misconfiguration](#detecting-and-fixing-an-existing-write--read-misconfiguration).

---

## How to Decrease Partitions

Decreasing takes **three steps**: lower the write count, let the partitions you're removing drain, then lower the read count. The order matters. Lowering the write count first stops new tasks from landing on the partitions you're dropping, so they can empty out. You keep the read count high while that happens, so workers keep polling those partitions and finish the tasks still on them — then, once they're empty, you lower the read count. Lower it too early and those partitions have no poller, so any tasks left on them are stuck until you raise the read count again.

### Required order

The examples below take the same task queue back down from 8 to 4 using its per–task-queue override. (If your target is the default of 4, you can instead remove the override entirely — but do it in the same write-first order below.)

**Step 1 — Decrease write partitions first**

Lower `matching.numTaskqueueWritePartitions` for that task queue to the target value. No new tasks will be written to the partitions being retired.

```yaml
matching.numTaskqueueWritePartitions:
  - value: 4              # cluster-wide default — all other task queues
  - value: 4              # this queue, lowered from 8 back to 4
    constraints:
      namespace: 'your-namespace'
      taskQueueName: 'your-high-traffic-tq'
```

**Step 2 — Wait for drain**

Keep the read count at the higher value and watch the partitions you're removing (the higher-numbered ones, at index ≥ the new write count) empty out. Three panels tell you when they're done:

- **Tasks Added by Partition** — the partitions you're removing should drop to zero, confirming Step 1 took effect and no new tasks are landing on them.
- **Approximate Backlog Count by Partition** and **Approximate Backlog Age by Partition** — their lines should fall to zero as workers finish the tasks already queued there.

**Move on to Step 3 only once both the count and the age read 0 on every partition you're removing.** Read the age from **Approximate Backlog Age by Partition** (the logical `approximate_backlog_age_seconds`) — the physical age gauge can show 0 while tasks are still queued (see [Backlog age can read 0 even when it isn't](#backlog-age-can-read-0-even-when-it-isnt)).

**Step 3 — Decrease read partitions**

Only after you are confident the extra partitions are drained, lower `matching.numTaskqueueReadPartitions` for the same task queue to match the write partition count.

```yaml
matching.numTaskqueueReadPartitions:
  - value: 4              # cluster-wide default — all other task queues
  - value: 4              # this queue, now lowered from 8 to match write
    constraints:
      namespace: 'your-namespace'
      taskQueueName: 'your-high-traffic-tq'
```

> **Why the drain step is not optional.** Lower the read count while a partition you're removing still holds backlog, and that backlog is **stranded**. Workers only poll partitions up to the read count, so the removed partitions get no more polls; with no polls and no new writes, they unload from the matching host after `matching.maxTaskQueueIdleTime` (5 min). An unloaded partition doesn't dispatch its tasks, so they sit undelivered in the database — not lost, but stuck (and able to hit their ScheduleToStart timeouts) — until you raise the read count again to reload them. It's the same failure as a [`Write > Read` misconfiguration](#detecting-and-fixing-an-existing-write--read-misconfiguration). Drain first, then lower read.

---

## When to Decrease Partitions

You lower the count less often than you raise it. Two situations call for it.

### You have more partitions than the workload needs

Partitions aren't free — each is held in memory on a matching host and needs pollers covering it. Past the point where your load fills them, the extra ones only add matching-host load and split a fixed set of pollers across more queues, which can *raise* dispatch latency instead of lowering it. There's no single metric that says "too many partitions," so judge it from two things on the dashboard:

- **Partitions are barely used, even at your busiest.** This is the clearest sign. On **Tasks Added by Partition**, if most partitions carry only a trickle of tasks at peak — with their backlog sitting near zero on **Approximate Backlog Count by Partition** — the count is larger than the workload needs, and you're paying matching-host cost for capacity you aren't using.
- **Schedule-to-start latency rises while backlogs stay small.** Tasks are being handed off but wait before a worker picks them up (**Schedule to Start Latency**). Assuming you have enough workers overall, that points to pollers spread across more partitions than they can cover — tasks keep landing on partitions where no poller is waiting. Fewer partitions concentrate the same pollers, so each is likelier to have one. (If you're actually short on workers, that's a worker problem — add workers, don't drop partitions.)

Only decrease for this reason when **no partition is at its throughput ceiling** — if a partition is backlog-bound, you need *more* capacity, not fewer (see [When to Increase Partitions](#when-to-increase-partitions)).

### You want the closest control over a task queue's rate limit

**One read partition keeps bursts closest to the task queue's rate limit.** The task queue's rate limit is split across the read partitions, and after a quiet period each partition can start a few tasks at once. With several partitions, those tasks add up, so the task queue can briefly go further above the limit. On one partition, a burst goes over the limit by at most one task:

- On the priority matcher, the default from v1.31.0, a burst goes over the limit by one task.
- On the classic matcher, a burst does not go over the limit.

[Defaults and Sizing](#defaults-and-sizing) has the burst formula for each matcher. If close control of the rate matters more than throughput for a task queue, run the task queue on a single partition.

**Before you decrease:**

- **Size for your peak, not a quiet moment** — pick the count for the busiest load you expect, so you're not resizing right back up.
- **Never strand a backlog** — only decrease through the drain-first procedure: lower write, wait for the partitions you're removing to drain to zero, then lower read. Dropping read while one of them still holds backlog strands those tasks. See [How to Decrease Partitions](#how-to-decrease-partitions).

---

## Monitoring After a Decrease

The check that tells you *when* to lower read is part of the procedure itself — the drain wait in [How to Decrease Partitions](#how-to-decrease-partitions) (Step 2). Once you've taken that final step and lowered read, confirm the smaller set of partitions is healthy:

- **The partitions you kept are handling the load.** On **Approximate Backlog Count / Age by Partition** the remaining partitions should hold steady with no growing backlog, and **Schedule to Start Latency** should stay flat. (On **Tasks Added by Partition** they'll each carry more now — the same work spread over fewer partitions — which is expected.) If a backlog starts building or latency climbs, you cut too far; raise the count back up.
- **Nothing was left behind.** On **Approximate Backlog Count / Age by Partition**, none of the partitions you removed should still show a backlog. If you followed the drain wait they won't — but if one does, it has no poller now, so raise the read count to reload and drain it.

---

## Letting the Server Manage Partition Counts (v1.32.0+)

From v1.32.0 the matching service can choose a task queue's partition count itself, from how fast tasks are added and how much backlog builds up, instead of you setting `matching.numTaskqueueReadPartitions` and `matching.numTaskqueueWritePartitions` by hand. The part of the matching service that does this is the **partition scaler**. The partition scaler is off by default and set per task queue, so on a cluster that has not set `matching.partitionScaler`, nothing in this section is running. The subsections below cover:

- [Turning On the Partition Scaler](#turning-on-the-partition-scaler)
- [Routing by Backlog with `BacklogCap`](#routing-by-backlog-with-backlogcap), the one scaler setting that changes how tasks and polls are routed
- [How Often the Server Refreshes Backlog Counts](#how-often-the-server-refreshes-backlog-counts), and what else that refresh controls
- [Turning the Partition Scaler Off](#turning-the-partition-scaler-off)

### Turning On the Partition Scaler

The partition scaler runs in the task queue's root partition (partition 0). It measures how many tasks are added per second and, if you configure it to, how much backlog each partition holds, and from those it sets a target partition count. The matching service uses that target for both the read and the write count, and applies the safe order from [The Rule for Changing Partition Counts](#the-rule-for-changing-partition-counts) itself:

- **On the way up** it raises both counts together, and the [second safeguard](#the-rule-for-changing-partition-counts) turns away any request still sent with the old counts.
- **On the way down** it lowers the write count first, keeps the partitions being removed polled until they are empty, and only then lowers the read count.

While the scaler manages a queue, `matching.numTaskqueueReadPartitions` and `matching.numTaskqueueWritePartitions` are not used for it.

`matching.partitionScaler` is one setting with several fields:

| Field | Default | What the field does |
|---|---|---|
| `Enabled` | `false` | `true` turns the scaler on for the namespace, task queue or task type in `constraints`. `false` returns the queue to the dynamic config counts. See [Turning the Partition Scaler Off](#turning-the-partition-scaler-off). |
| `Fixed` | `0` | A fixed partition count. Any value above 0 overrides every field below except `BacklogCap`. `0` means not used. |
| `Ups` | none | A list of `Window` and `TargetRate` pairs. The scaler measures the add rate over `Window` and raises the count to about the rate divided by `TargetRate` (tasks per second per partition). |
| `Downs` | none | Same shape as `Ups`, and may lower the count. Give it a lower `TargetRate` than `Ups`, so the count does not move up and down around one rate. |
| `BacklogBase`, `BacklogReset` | `0` | Adds one partition for each partition whose backlog goes above `BacklogBase`, until that partition's backlog falls below `BacklogReset`. `BacklogBase` and `BacklogReset` must both be above 0 to apply. |
| `Min`, `Max` | `0` | Lower and upper bounds on the count. `0` means no bound. |
| `BacklogCap` | `0` | Routes tasks and polls by backlog. Leave it at `0`. See [Routing by Backlog with `BacklogCap`](#routing-by-backlog-with-backlogcap). |

**The scaler waits for its longest window before it changes the partition count.** After you turn the scaler on, it does not change the partition count until it has measured the add rate over its longest `Window`:

- With the 10-minute `Downs` window in the example below, the first change comes about 10 minutes after the setting goes in.
- The same wait applies whenever the queue's root partition reloads, for example after a matching instance restarts, because those measurements are kept only in memory. Until then the queue keeps the partition count it already has.
- Once the scaler is measuring, it changes the count at most about once every 3 seconds.

On a test cluster running 250 activity tasks per second with an `Ups` `TargetRate` of 50, the scaler set 5 partitions (250 ÷ 50) about 2 minutes after the setting went in, the length of its 2-minute `Downs` window. When the tasks stopped, it lowered the write count first, and the read count about 45 seconds later once the removed partitions were empty.

This example scales one activity queue at about 500 tasks per second per partition, the planning number from [Defaults and Sizing](#defaults-and-sizing), between 4 and 16 partitions:

```yaml
matching.partitionScaler:
  - value:
      Enabled: true
      Ups:
        - Window: 1m
          TargetRate: 500     # raise to about (tasks per second ÷ 500) partitions
      Downs:
        - Window: 10m
          TargetRate: 250     # lower only when well below that
      Min: 4
      Max: 16
    constraints:
      namespace: 'your-namespace'
      taskQueueName: 'your-task-queue'
      taskType: Activity
```

> **Recommendation: write every field you want in one entry.** Fields left out of `matching.partitionScaler` are 0, not a default. If any field is invalid, for example a `Window` under 100 milliseconds or a `TargetRate` under 1, the whole entry is ignored and the scaler stays off for that queue.

> **Recommendation: leave `BacklogCap` at 0.** The scaler sets partition counts without it. [Routing by Backlog with `BacklogCap`](#routing-by-backlog-with-backlogcap) explains why turning it on can make tasks wait while workers sit idle.

**Where to see the scaler working.** **Server-Managed Partition Count (v1.32.0+)** shows the read and write counts the server has set and the scaler's target. Read, write and target all at 0 means the server is not managing the queue, and -1 means the queue's root partition is not loaded on any matching instance. **Partition Scaler Decisions (v1.32.0+)** shows each time the scaler made a decision. The dashboard's **Server-Managed Partitions and Backlog Routing (v1.32.0+)** row holds these panels.

Turning on the partition scaler is now covered. One of its fields, `BacklogCap`, changes where tasks and polls go rather than how many partitions there are; [Routing by Backlog with `BacklogCap`](#routing-by-backlog-with-backlogcap) covers it.

### Routing by Backlog with `BacklogCap`

This subsection explains what the `BacklogCap` field of `matching.partitionScaler` changes, why it can leave tasks waiting while workers sit idle, how that shows on the dashboard, and how to turn it off.

**How the frontend service picks a partition by default.** Every time a task is added or an SDK worker polls, the frontend service picks one of the queue's partitions for it. With `BacklogCap` at 0, the default, the frontend service spreads both evenly:

- each new task goes to a random partition
- each poll goes to the partition with the fewest polls already waiting

**What `BacklogCap` changes.** With `BacklogCap` above 0, the frontend service uses each partition's backlog when it picks:

- **New tasks** go mostly to the partitions furthest below the cap. A partition at or above the cap gets no new tasks, and if every partition is at or above the cap, new tasks go back to random.
- **Polls** go mostly to the partitions with the most tasks waiting, as long as at least one partition shows a backlog.

The idea behind `BacklogCap` is sound. New work goes where there is room, and workers go where work has piled up.

**Where the per-partition backlog counts come from.** The frontend service does not see each partition's live backlog. The queue's root partition reads every partition's backlog once per scale manager refresh, every 23 seconds by default (see [How Often the Server Refreshes Backlog Counts](#how-often-the-server-refreshes-backlog-counts)), and the frontend service routes on that snapshot until the next one arrives. The numbers are also rounded, and any backlog below 32 tasks counts as 0.

**Why tasks can wait while workers sit idle.** Say the last refresh showed partition A with 9,000 tasks waiting and partition B with none:

1. Nearly every poll goes to A. Workers empty A in a few seconds.
2. New polls keep going to A, because the snapshot still shows its backlog. B gets almost no polls until the next refresh, while new tasks keep arriving on it. With no poll waiting there, those tasks go into B's backlog.
3. At the next refresh, B shows a large backlog and A shows none, and the polls move to B.

This playbook calls these three steps, repeating at every refresh, the **backlog swap**. At each refresh the backlog moves to the partitions the polls just left, instead of draining. During a backlog swap, tasks reach workers in bursts one refresh interval apart, the oldest task waits up to about one refresh interval, and workers sit idle in between. More pollers follow the same snapshot, so they make each burst larger without shortening the wait.

A backlog swap keeps going as long as new tasks keep arriving at the same rate while workers are handed fewer of them. The backlog swap ends only when a refresh finds fewer than 32 tasks waiting on every partition. Under a steady flow of new tasks, the partitions that get few polls collect more than that between refreshes, so the backlog swap continues until someone changes `BacklogCap`.

**A backlog swap measured on a test cluster.** With 4 partitions, 32 pollers and 250 activity tasks arriving per second, a burst of extra tasks started a backlog swap:

- Each refresh released between 1,100 and 1,700 tasks to workers within one second.
- Between refreshes, workers started only 100 to 140 tasks per second.
- The oldest task waited up to about 20 seconds before the next refresh released it.
- When new tasks instead slowed down whenever workers received fewer of them, the same burst caused three rounds of the backlog swap, and then the backlog swap ended.

**How a backlog swap shows on the dashboard:**

- **Waiting Worker Polls by Partition (v1.32.0+)** shows most of the queue's polls waiting on one or two partitions, moving to other partitions about once per refresh interval. With `BacklogCap` at 0 the polls are spread roughly evenly.
- **Schedule to Start Latency (queue)** stays high while workers report free capacity, and does not come down when workers or pollers are added.
- **Approximate Backlog Count by Partition** and **Approximate Backlog Age by Partition** cannot show the backlog moving, because by default they update only about once a minute. See [Backlog panels update about once a minute](#backlog-panels-update-about-once-a-minute).

**How to check whether `BacklogCap` is on.** No metric shows the `BacklogCap` setting. Run `tdbg` against the queue's root partition, using the namespace ID from `temporal operator namespace describe`:

```bash
tdbg taskqueue describe-task-queue-partition --namespace-id <namespace-id> --task-queue <task-queue> --task-queue-type TASK_QUEUE_TYPE_ACTIVITY --partition-id 0
```

In the output, find `backlogCap` under `scaleInfo`:

- **Missing or 0** means backlog routing is off.
- **Any other number** means backlog routing is on. Read the number only as on or off. The server stores the cap in a compact form, so the printed number is not the value you set. For example, a `BacklogCap` of 1000 prints as `27`.

A `BacklogCap` set below 32 is stored as 0, so it turns backlog routing off.

**How to end a backlog swap.** Set `BacklogCap` to 0 for the task queue, and keep every other field of the entry as it was, because fields left out are 0:

```yaml
matching.partitionScaler:
  - value:
      Enabled: true
      Ups:
        - Window: 1m
          TargetRate: 500
      Downs:
        - Window: 10m
          TargetRate: 250
      Min: 4
      Max: 16
      BacklogCap: 0         # was above 0
    constraints:
      namespace: 'your-namespace'
      taskQueueName: 'your-task-queue'
      taskType: Activity
```

Setting `BacklogCap` to 0 takes effect within about a second, and partition scaling keeps working. On the test cluster the polls were spread evenly again within a few seconds, and the waiting tasks reached workers about 5 seconds after the change.

> **Recommendation: leave `BacklogCap` at 0, and set it back to 0 to end a backlog swap.** Do not turn the whole scaler off to end a backlog swap ([Turning the Partition Scaler Off](#turning-the-partition-scaler-off) covers what turning the scaler off changes), and do not add pollers or partitions, which follow the same snapshot.

> **Recommendation: if you turn `BacklogCap` on anyway, set it to 32 or more**, keep `BacklogReset` below `BacklogBase` and `BacklogBase` below `BacklogCap`, and watch **Waiting Worker Polls by Partition (v1.32.0+)** for polls piling onto one or two partitions. A shorter refresh interval makes a backlog swap less likely; [How Often the Server Refreshes Backlog Counts](#how-often-the-server-refreshes-backlog-counts) covers it.

Backlog routing is now covered. The numbers it routes on are refreshed once per scale manager refresh interval, and [How Often the Server Refreshes Backlog Counts](#how-often-the-server-refreshes-backlog-counts) covers that setting, what else it controls, and what shortening it adds.

### How Often the Server Refreshes Backlog Counts

This subsection covers `matching.partitionScaleManager`, the setting for the background work the partition scaler runs in the queue's root partition, and what shortening its refresh interval changes.

**What each refresh does.** Every `BackgroundInterval` (23 seconds by default), the root partition of a task queue with the partition scaler on does three things:

- **Runs the partition scaler**, even if few tasks arrived since the last run, so the scaler can lower the partition count when traffic stops. The scaler also runs after every 100 added tasks, so a busy queue does not wait for the refresh.
- **Reads every read partition's backlog count**, with one internal request from the root partition to each read partition. Each partition answers from memory, not from the database. These counts are what `BacklogCap` routes on ([Routing by Backlog with `BacklogCap`](#routing-by-backlog-with-backlogcap)).
- **Checks whether partitions being removed are empty**, so the read count can come down after a scale-down.

Each refresh interval is changed at random by up to 5% in either direction, so the default refresh comes every 21.85 to 24.15 seconds. The 5% is fixed and no setting changes it. A changed `BackgroundInterval` applies from the next refresh, without restarting any matching instance. With the partition scaler off, the refresh makes no requests.

`matching.partitionScaleManager` has several fields. Only these three are worth knowing:

| Field | Default | What the field controls |
|---|---|---|
| `BackgroundInterval` | `23s` | How often each refresh runs. **Never `0`**, which makes the refresh run again as soon as the previous one finishes, with no pause. |
| `DrainBufferTime` | `15s` | How long the server waits after lowering the write count before it checks whether the removed partitions are empty. |
| `MaxRate` | `0.33` | The most partition count changes per second, so at most one change about every 3 seconds. |

The other fields (`ShrinkRatio`, `ShrinkDelta`, `BatchSize`, `ShadowModeLogInterval`) are best left at their defaults.

Unlike `matching.partitionScaler`, `matching.partitionScaleManager` keeps its defaults for any field you leave out, so list only the fields you change. If any field fails to parse, the whole entry falls back to the defaults. This example shortens the refresh for one activity queue:

```yaml
matching.partitionScaleManager:
  - value:
      BackgroundInterval: "5s"
    constraints:
      namespace: 'your-namespace'
      taskQueueName: 'your-task-queue'
      taskType: Activity
```

**What a shorter refresh interval changes.** A shorter `BackgroundInterval` gives `BacklogCap` fresher backlog counts to route on, so a backlog swap is less likely to start:

- On the test cluster from [Routing by Backlog with `BacklogCap`](#routing-by-backlog-with-backlogcap), with `BackgroundInterval` at `5s`, the same burst that had started a backlog swap at the default drained in about 37 seconds, and workers went straight back to receiving tasks at a steady rate. Treat that as one run, not as proof that a 5-second refresh can never start a backlog swap.
- The partition scaler also lowers the count sooner after traffic stops, and the read count comes down sooner after a scale-down.
- The root partition sends more internal requests. Each refresh sends one request per read partition, so a queue with 8 read partitions sends 8 ÷ 23, about 0.35 requests per second, at the default, and 8 ÷ 5, about 1.6 requests per second, at `5s`. The requests are answered from memory, so they add no database load.

> **Recommendation: to end a backlog swap, set `BacklogCap` to 0 rather than shortening `BackgroundInterval`.** A shorter `BackgroundInterval` only makes a backlog swap less likely while `BacklogCap` stays on. Shorten it only for a task queue that keeps `BacklogCap` above 0, and never to `0`.

`matching.partitionScaleManager` controls only the partition scaler's refresh. How often the dashboard's backlog panels update is a separate setting, `matching.backlogMetricsEmitInterval`, covered in [Backlog panels update about once a minute](#backlog-panels-update-about-once-a-minute).

How often the server refreshes backlog counts is now covered. What is left is turning the partition scaler off again, which changes the partition counts back to dynamic config; [Turning the Partition Scaler Off](#turning-the-partition-scaler-off) covers it.

### Turning the Partition Scaler Off

This subsection covers what happens to a task queue's partitions when you turn the partition scaler off, and how to do it without leaving tasks behind.

**How to turn the partition scaler off.** Set `Enabled` to `false` in the queue's `matching.partitionScaler` entry, or remove the entry:

```yaml
matching.partitionScaler:
  - value:
      Enabled: false
    constraints:
      namespace: 'your-namespace'
      taskQueueName: 'your-task-queue'
      taskType: Activity
```

**What changes when the partition scaler is off.** Within a few seconds the server drops the partition counts it was managing:

- The queue's read and write counts go back to `matching.numTaskqueueReadPartitions` and `matching.numTaskqueueWritePartitions`, the dynamic config counts.
- `BacklogCap` stops applying, so tasks and polls are spread evenly again.
- **Server-Managed Partition Count (v1.32.0+)** reads 0 for read, write and target.

**Partitions above the dynamic config read count.** If the scaler was managing more partitions than `matching.numTaskqueueReadPartitions`, the extra partitions are no longer polled directly, the same situation as a [`Write > Read` misconfiguration](#detecting-and-fixing-an-existing-write--read-misconfiguration):

- While one of those partitions stays loaded on a matching instance, it passes its waiting tasks to partitions that are polled, and its backlog drains. On a test cluster where the scaler was managing 8 partitions and dynamic config set 4, about 1,400 tasks waiting on each of partitions 4 to 7 reached workers within about 75 seconds of turning the scaler off.
- If one of those partitions unloads before its backlog has drained, its tasks wait in the database until the partition loads again. A partition unloads after `matching.maxTaskQueueIdleTime` (5 minutes by default) with no polls and no new tasks. [Raising the Read Count to Match the Write Count](#raising-the-read-count-to-match-the-write-count) loads that partition again.

> **Recommendation: before turning the partition scaler off, set the dynamic config counts to the count the server is using.** Read the current count on **Server-Managed Partition Count (v1.32.0+)**, set `matching.numTaskqueueReadPartitions` and `matching.numTaskqueueWritePartitions` to it for the queue (the scaler ignores them while it is on), then set `Enabled` to `false`. No partition leaves the read range, so no backlog has to move. To run with fewer partitions afterwards, follow [How to Decrease Partitions](#how-to-decrease-partitions).

**How to confirm the partition scaler is off.** **Server-Managed Partition Count (v1.32.0+)** reads 0 for read, write and target, and on **Approximate Backlog Count by Partition** no partition at or above the new read count still shows a backlog. **Approximate Backlog Count by Partition** updates about once a minute by default.

Server-managed partition counts are now covered, from turning the partition scaler on to turning it off. [Signs of Trouble](#signs-of-trouble--red-flags-after-a-change) collects what goes wrong after any partition change, manual or server-managed, and what to do about each.

---

## Signs of Trouble — Red Flags After a Change

Each sign below is something you can see on a dashboard panel — named in the first column, so you know where to look.

| Sign on the dashboard | What it means | What to do |
|---|---|---|
| A higher-numbered partition holds a backlog that stays up or keeps climbing, and/or latency climbs — **Approximate Backlog Count / Age by Partition**, **Schedule to Start Latency** | The write count ended up higher than the read count, so that partition gets tasks but no worker polls it — its tasks have to be forwarded to a partition that *is* polled, which adds delay | Raise `matching.numTaskqueueReadPartitions` so it's ≥ the write count — see [Raising the Read Count to Match the Write Count](#raising-the-read-count-to-match-the-write-count) |
| After an **increase**, the new partitions stay empty or latency got worse instead of better — **Tasks Added by Partition** flat on the new partitions, **Schedule to Start Latency** / **Async Match Latency by Partition** up | The change didn't reach the workers: the read change didn't propagate to all matching hosts, or workers didn't reconnect to poll the new partitions | Confirm the read change propagated and workers reconnected, and that write ≤ read |
| After an **increase**, **Task Write Throttle Count by Partition** keeps the same rate | The partitions were not what slowed task writes. Every partition writes to the same database, so more partitions do not help when the database, or the matching service's limit on database requests, is slowing the writes | Check **Task Write Latency by Partition**. Rising write latency means the database is slowing the writes. Steady write latency means the matching service's limit on database requests is slowing the writes. See [what to check before you increase partitions](#recommendations-before-you-increase) |
| After a **decrease**, a partition you removed still shows a backlog — **Approximate Backlog Count / Age by Partition** | You lowered the read count before it finished draining, so its leftover tasks now have no worker polling them | Raise the read count to reload and drain it; next time, wait for the drain before lowering read |
| Most polls wait on one or two partitions on **Waiting Worker Polls by Partition (v1.32.0+)**, moving to others about every 23 seconds, while **Schedule to Start Latency (queue)** stays high and does not fall when workers are added | `BacklogCap` is above 0 and polls are following backlog counts up to one refresh old, a [backlog swap](#routing-by-backlog-with-backlogcap) | Set `BacklogCap` to 0 for the queue. See [Routing by Backlog with `BacklogCap`](#routing-by-backlog-with-backlogcap) |
| After **turning the partition scaler off**, a partition at or above the new read count still shows a backlog on **Approximate Backlog Count by Partition** | The scaler was managing more partitions than `matching.numTaskqueueReadPartitions`, and that partition is outside the read range now | Raise `matching.numTaskqueueReadPartitions` to cover it. See [Turning the Partition Scaler Off](#turning-the-partition-scaler-off) |

---

## Reading the Metrics

Three reasons the numbers might not show what you expect. (Turning the per-partition metrics *on* is covered in [Using the Dashboard with This Playbook](#using-the-dashboard-with-this-playbook).)

### Backlog age can read 0 even when it isn't

On the priority matcher, the **physical** backlog-age metric (`physical_approximate_backlog_age_seconds`) has a bug: it can read **0 even with thousands of tasks queued**. It's a known issue with a server-side fix underway. Until that lands, read backlog age from the dashboard's **Approximate Backlog Age by Partition** panel — it uses the reliable **logical** metric (`approximate_backlog_age_seconds`), the true age of the oldest waiting task. (This is also why the dashboard has no physical-*age* panel for now; the physical backlog **count** is unaffected.)

### Backlog panels update about once a minute

From v1.31.0, **Approximate Backlog Count by Partition** and **Approximate Backlog Age by Partition** update once every `matching.backlogMetricsEmitInterval`, 1 minute by default. Between updates, each of the two panels keeps showing its last value:

- A partition that drains in a few seconds still shows its old backlog for up to a minute.
- A backlog that moves between partitions faster than once a minute does not show at all, and every partition can look alike, as during a [backlog swap](#routing-by-backlog-with-backlogcap).

There are two ways to see faster changes. **Waiting Worker Polls by Partition (v1.32.0+)** shows where polls are waiting at every metrics scrape. For a task queue you are watching closely, you can also set `matching.backlogMetricsEmitInterval` to `10s` for that queue, so the backlog panels update about every 10 seconds:

```yaml
matching.backlogMetricsEmitInterval:
  - value: 10s
    constraints:
      namespace: 'your-namespace'
      taskQueueName: 'your-task-queue'
      taskType: Activity
```

The matching service reads these backlog counts from memory, so a shorter `matching.backlogMetricsEmitInterval` adds no database load. On a test cluster with the setting at `10s`, a 2,000-task backlog appeared on **Approximate Backlog Count by Partition** within about 13 seconds, and the panel read 0 within about 21 seconds of workers starting to drain the backlog.

> **Recommendation: do not set `matching.backlogMetricsEmitInterval` to `0` to make the backlog panels faster.** A `0` turns off the per-worker-version backlog breakdown, and the backlog panels then update only when the matching service saves the queue's state, every `matching.updateAckInterval` (1 minute by default).

How often the backlog panels update is now covered. [Activity queues can look empty: eager dispatch](#activity-queues-can-look-empty-eager-dispatch) covers the other reason an activity queue's panels can read empty under load.

### Activity queues can look empty: eager dispatch

Eager dispatch affects **activity** task queues only, and happens when both of the following are true:

- The server setting `system.enableActivityEagerExecution` is on. The setting is `true` by default from server v1.32.0, and `false` by default on earlier releases.
- The SDK worker asks for eager dispatch. Go and Java SDK workers ask for eager dispatch by default.

An activity scheduled during a workflow task is then handed straight back to the SDK worker that completed the workflow task, inside the server's reply to that workflow task. The activity never reaches the matching task queue. So an activity queue can show **flat, empty per-partition metrics even under heavy load**. The metrics `approximate_backlog_*`, `asyncmatch_latency` and `task_schedule_to_start_latency` show nothing for `task_type="Activity"`.

**Because eager activities bypass matching entirely, changing partition counts does nothing for them.** Partitions only matter for activities that fall back to the task queue — which happens when the worker has no free activity slot, or when eager is disabled.

**Is it happening?** Watch the dashboard's **Eager Activity Dispatch** panel — it graphs `activity_eager_execution` (one count per eagerly-dispatched activity, per namespace and task queue; the `taskqueue` tag needs `metrics.breakdownByTaskQueue` on, same as the per-partition metrics). A high rate there while the activity backlog and Tasks Added panels sit flat is the confirmation.

To observe real matching-side load on an activity queue (for sizing, or to reproduce a backlog), the activities have to actually reach matching. Force that by either saturating the worker's activity slots — eager falls back to the task queue when no slot is free — or turning eager off. Turn it off **on the SDK/worker side** where you can: that scopes it to just the worker you're testing. The server setting `system.enableActivityEagerExecution` also works, but it's **namespace-wide** — setting it to `false` disables eager for *every* task queue in the namespace, not only the one you're investigating. (Workflow tasks never dispatch eagerly, so workflow queues are unaffected.)

---

## Detecting and Fixing an Existing `Write > Read` Misconfiguration

A task queue can end up with the **write count higher than the read count** — from a bad change order, a one-sided edit, or an override applied to only one of the two. When that happens, tasks get written to higher-numbered partitions that no worker polls directly.

**Usually these tasks aren't stuck, just slow.** While such a partition stays loaded, it forwards its backlog to a partition that *is* polled, so the tasks still get dispatched — they just take an extra hop, which adds latency and concentrates load on that one partition. Nothing is lost, but it defeats the point of the extra write partitions.

**They can get stuck in one case:** if an unpolled partition goes idle and unloads (`matching.maxTaskQueueIdleTime`, 5 min) while still holding a backlog, that backlog waits in the database until the partition loads again — and with no polls and no new writes, it may not reload promptly. You can catch it coming, though: a partition heading there shows a **backlog age that climbs and won't drain** on **Approximate Backlog Age by Partition**. A rising per-partition backlog age (`approximate_backlog_age_seconds`) is a good thing to alert on — it flags a `Write > Read` stall and any other non-draining backlog alike, and there's a ready-to-adapt rule for it in [Alert 88](../observability/alerts/server/alerts-index.md#alert-88--task-queue-partition-backlog-not-draining). Rising **Schedule to Start Latency** is the broader "tasks aren't getting picked up" catch-all. The fix is simple, so it's worth correcting rather than living with.

### Checking the Partition Counts and the Backlog Above the Read Count

1. Compare the two counts for the queue — `matching.numTaskqueueReadPartitions` vs `matching.numTaskqueueWritePartitions` (check the global default *and* any per-namespace / per-task-queue override). Write higher than read is the misconfiguration.
2. On the dashboard, open **Approximate Backlog Count / Age by Partition** and look at the higher-numbered partitions (index ≥ the read count). A backlog sitting on one of those confirms it. The per-partition metrics must be on for these panels to show data. [Using the Dashboard with This Playbook](#using-the-dashboard-with-this-playbook) shows how to turn them on.

### Raising the Read Count to Match the Write Count

Raise `matching.numTaskqueueReadPartitions` so it's **≥** the write count. Those partitions now fall in the range workers poll, so pollers read them directly — the forwarding latency goes away, and any partition that had unloaded with a leftover backlog reloads and drains. From there, decide your real target; if you want fewer partitions, use the [decrease procedure](#how-to-decrease-partitions).

**An activity whose ScheduleToStart timeout passed while its task was delayed has already failed, and raising the read count does not bring it back.** The server does not retry an activity after its ScheduleToStart timeout, whatever the activity's retry policy says. Instead the activity fails, and the workflow receives a timeout failure of type ScheduleToStart. The workflow code decides what happens next, for example by scheduling the activity again. Activities whose timeout had not passed are still waiting on their partition, and SDK workers receive them once the partition is in the read range.
