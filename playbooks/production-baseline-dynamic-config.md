# Production Dynamic Config — Baseline Playbook

**Dynamic config is an important part of a production Temporal cluster.** Dynamic config holds the
cluster's limits and the switches that decide how the server behaves. You set it up before the
cluster takes on any workload. You keep using it for as long as the cluster runs, to tune the cluster
as its workload grows and to fix problems while they are happening.

Unlike the server's static config, which is read once when the server starts, dynamic configs
can be changed while the cluster is running, and each change is applied without restarting the
server. A few dynamic configs are the exception, and take effect only after the service that reads
them restarts. [Section 6.2](#62-applying-the-baseline-file-to-a-cluster) lists the exceptions
among the dynamic configs that this playbook recommends.

## Introduction

### What this playbook gives you

**This playbook gives you a recommended dynamic config for a production Temporal cluster.** The
recommended dynamic config is called **the baseline** throughout this playbook. Use the baseline as
the starting dynamic config for a production cluster.

The baseline comes as ready-to-apply dynamic config files in the
[baseline dynamic config directory](../dynamic-config/baseline/), one file per minor server
release from v1.26 to v1.32, such as `baseline-v1.31.yaml` for every v1.31.x release. For each
dynamic config in the baseline, this playbook says what the dynamic config does, why the baseline
gives the dynamic config its value, and which playbook covers the dynamic config in depth. Where
another playbook already explains a dynamic config, this playbook links to that playbook instead of
repeating it.

Every dynamic config has a default value, which the server uses whenever the dynamic config file
does not set that dynamic config. A Temporal server has several hundred dynamic configs (684 in
v1.32.2). This playbook covers four kinds of dynamic configs:

- **Dynamic configs whose default values do not fit a production cluster.** The baseline sets values
  that fit ([section 3](#3-dynamic-configs-that-set-limits) and
  [section 4](#4-other-dynamic-configs-that-the-baseline-covers-for-a-production-cluster)).
- **Dynamic configs whose default values change between server releases.** Each baseline file sets
  the default value of its own release, except for eager activities, so that a server upgrade does
  not change how the cluster behaves ([section 2.1](#21-why-each-minor-release-has-its-own-baseline-dynamic-config-yaml-file)).
- **Dynamic configs written out at their default values.** Each baseline file also writes out the
  default value of some dynamic configs, such as the on/off dynamic config of each API and server
  feature. You can then see in the baseline file which APIs and server features are on
  ([section 4.1](#41-server-features)).
- **Dynamic configs never to change**
  ([section 5](#5-dynamic-configs-never-to-change)).

The baseline files set no other dynamic configs, so every other dynamic config keeps its default
value. For any other dynamic config, the reference is the Temporal server source code of the release
your cluster runs, which defines every dynamic config with its default value and a short
description.

### Why the default values of dynamic configs are not enough

A Temporal server can run without a dynamic config file. Every dynamic config then keeps its
default value, which is set in the Temporal server source code. Some default values do not fit a
production cluster:

- **Most limits for each namespace give one namespace the whole limit.** One busy namespace can use
  up a limit and leave nothing for the other namespaces.
- **Limits shared by all pods of a service are off.** The total that a service accepts grows with
  every pod you add.
- **Adaptive backoff, the history task processing limits and workflow ID reuse throttling are
  off.**

[Section 3](#3-dynamic-configs-that-set-limits) covers the limits in this list and the values that
the baseline files give them.
[Section 4](#4-other-dynamic-configs-that-the-baseline-covers-for-a-production-cluster) covers the
other dynamic configs that the baseline files set.
[The baseline files and what each file contains](#the-baseline-files-and-what-each-file-contains)
lists which baseline file to use for each server release, and what each baseline file contains.

### The baseline files and what each file contains

Each minor server release has its own baseline file.
[Section 2](#2-choosing-the-baseline-dynamic-config-yaml-file-for-your-server-release) explains
which baseline file to use for your server release. The
[baseline dynamic config README](../dynamic-config/README.md) lists the same baseline files:

| Server release | Baseline file |
|---|---|
| v1.26.x | [`baseline-v1.26.yaml`](../dynamic-config/baseline/baseline-v1.26.yaml) |
| v1.27.x | [`baseline-v1.27.yaml`](../dynamic-config/baseline/baseline-v1.27.yaml) |
| v1.28.x | [`baseline-v1.28.yaml`](../dynamic-config/baseline/baseline-v1.28.yaml) |
| v1.29.x | [`baseline-v1.29.yaml`](../dynamic-config/baseline/baseline-v1.29.yaml) |
| v1.30.x | [`baseline-v1.30.yaml`](../dynamic-config/baseline/baseline-v1.30.yaml) |
| v1.31.x | [`baseline-v1.31.yaml`](../dynamic-config/baseline/baseline-v1.31.yaml) |
| v1.32.x | [`baseline-v1.32.yaml`](../dynamic-config/baseline/baseline-v1.32.yaml) |

Each baseline file has four parts, always in the same order:

1. **Dynamic configs that set limits.** One block for each limit that
   [section 3](#3-dynamic-configs-that-set-limits) covers, from request rate limits to workflow size
   and count limits. The request rate, persistence and history task processing limits, and the
   adaptive backoff thresholds, have example numbers that you replace with numbers for your cluster.
2. **Dynamic configs for server features, cluster scaling and restarts, cluster background work
   and metric labels.** The same values on every cluster, used as they are.
3. **Dynamic configs for one setup**, such as multi-cluster replication. Commented out until your
   cluster has the setup.
4. **Dynamic configs for troubleshooting.** Commented out. Each troubleshooting dynamic config is for
   one specific problem, and its comment names the problem and the default to put back.
   [Section 4.9](#49-troubleshooting) links the playbook or recommendation that covers each problem.

Every dynamic config value in the baseline files comes from a recommendation in this knowledge
base's [playbooks](./README.md).

## Audience

Operators of self-hosted Temporal clusters.

## Applies to

- Server releases **v1.26.0 to v1.32.x**, one baseline file for each minor release.
  [Section 7](#7-keeping-the-baseline-right-across-upgrades) covers what to do when a later server
  release comes out.
- Cassandra, PostgreSQL and MySQL persistence.
- Elasticsearch or SQL visibility, with or without a secondary visibility store.
- Single clusters and multi-cluster replication.

## Contents

1. [How dynamic config works](#1-how-dynamic-config-works)
   - [1.1 How the server finds and reads the dynamic config file](#11-how-the-server-finds-and-reads-the-dynamic-config-file)
   - [1.2 How dynamic configs are named](#12-how-dynamic-configs-are-named)
   - [1.3 Writing a dynamic config in the dynamic config file](#13-writing-a-dynamic-config-in-the-dynamic-config-file)
   - [1.4 Finding which constraints and values a dynamic config accepts](#14-finding-which-constraints-and-values-a-dynamic-config-accepts)
   - [1.5 How the server handles errors in the dynamic config file](#15-how-the-server-handles-errors-in-the-dynamic-config-file)
   - [1.6 Checking for errors before the server loads the dynamic config file](#16-checking-for-errors-before-the-server-loads-the-dynamic-config-file)
2. [Choosing the baseline dynamic config YAML file for your server release](#2-choosing-the-baseline-dynamic-config-yaml-file-for-your-server-release)
   - [2.1 Why each minor release has its own baseline dynamic config YAML file](#21-why-each-minor-release-has-its-own-baseline-dynamic-config-yaml-file)
   - [2.2 Dynamic configs that need a later patch release](#22-dynamic-configs-that-need-a-later-patch-release)
3. [Dynamic configs that set limits](#3-dynamic-configs-that-set-limits)
   - [3.1 How per-pod, service-wide and per-namespace limits work together](#31-how-per-pod-service-wide-and-per-namespace-limits-work-together)
   - [3.2 Why a production cluster needs service-wide, per-pod and per-namespace limits](#32-why-a-production-cluster-needs-service-wide-per-pod-and-per-namespace-limits)
   - [3.3 Request rate limits](#33-request-rate-limits)
   - [3.4 Persistence limits](#34-persistence-limits)
   - [3.5 History task processing limits](#35-history-task-processing-limits)
   - [3.6 Adaptive backoff](#36-adaptive-backoff)
   - [3.7 Visibility persistence limits](#37-visibility-persistence-limits)
   - [3.8 Archival limit](#38-archival-limit)
   - [3.9 Workflow ID reuse throttling](#39-workflow-id-reuse-throttling)
   - [3.10 Batch operations](#310-batch-operations)
   - [3.11 Schedules](#311-schedules)
   - [3.12 Worker versioning](#312-worker-versioning)
   - [3.13 Workflow size and count limits](#313-workflow-size-and-count-limits)
4. [Other dynamic configs that the baseline covers for a production cluster](#4-other-dynamic-configs-that-the-baseline-covers-for-a-production-cluster)
   - [4.1 Server features](#41-server-features)
   - [4.2 Cluster scaling and restarts](#42-cluster-scaling-and-restarts)
   - [4.3 Cluster background work](#43-cluster-background-work)
   - [4.4 Metric labels](#44-metric-labels)
   - [4.5 Task queue partitions in the matching service](#45-task-queue-partitions-in-the-matching-service)
   - [4.6 Namespace deletion protection](#46-namespace-deletion-protection)
   - [4.7 Multi-cluster replication](#47-multi-cluster-replication)
   - [4.8 Dual visibility](#48-dual-visibility)
   - [4.9 Troubleshooting](#49-troubleshooting)
5. [Dynamic configs never to change](#5-dynamic-configs-never-to-change)
6. [Applying the baseline and confirming it is in force](#6-applying-the-baseline-and-confirming-it-is-in-force)
   - [6.1 Comparing your dynamic config file with the baseline file](#61-comparing-your-dynamic-config-file-with-the-baseline-file)
   - [6.2 Applying the baseline file to a cluster](#62-applying-the-baseline-file-to-a-cluster)
   - [6.3 Confirming that the cluster uses the new dynamic config values](#63-confirming-that-the-cluster-uses-the-new-dynamic-config-values)
7. [Keeping the baseline right across upgrades](#7-keeping-the-baseline-right-across-upgrades)
   - [7.1 Building the dynamic config file for the next minor release](#71-building-the-dynamic-config-file-for-the-next-minor-release)
   - [7.2 Switching to the new dynamic config file during a rolling upgrade](#72-switching-to-the-new-dynamic-config-file-during-a-rolling-upgrade)
   - [7.3 Confirming the dynamic config values after a server upgrade](#73-confirming-the-dynamic-config-values-after-a-server-upgrade)
8. [Using a custom dynamic config client](#8-using-a-custom-dynamic-config-client)

---

## 1. How dynamic config works

The server reads dynamic configs through a **dynamic config client**, the part of the server that
loads the dynamic config values and keeps them for every service to use. The dynamic config
client that comes with the server is the **file-based dynamic config client**.

The file-based dynamic config client reads dynamic configs from one YAML file, the dynamic config
file, and every Temporal service reads that same file. Each service uses only the dynamic configs
that apply to that service, and ignores the others.

A custom dynamic config client can read dynamic configs from somewhere else, such as etcd or a
Kubernetes ConfigMap ([section 8](#8-using-a-custom-dynamic-config-client)).

This section describes the file-based dynamic config client, in six parts:

- [1.1 How the server finds and reads the dynamic config file](#11-how-the-server-finds-and-reads-the-dynamic-config-file)
- [1.2 How dynamic configs are named](#12-how-dynamic-configs-are-named)
- [1.3 Writing a dynamic config in the dynamic config file](#13-writing-a-dynamic-config-in-the-dynamic-config-file)
- [1.4 Finding which constraints and values a dynamic config accepts](#14-finding-which-constraints-and-values-a-dynamic-config-accepts)
- [1.5 How the server handles errors in the dynamic config file](#15-how-the-server-handles-errors-in-the-dynamic-config-file)
- [1.6 Checking for errors before the server loads the dynamic config file](#16-checking-for-errors-before-the-server-loads-the-dynamic-config-file)

### 1.1 How the server finds and reads the dynamic config file

The server finds the dynamic config file through its **static config**, the config file that the
server reads once, when the server starts. The static config value `dynamicConfigClient.filepath`
holds the path to the dynamic config file. The file-based dynamic config client reads only the
dynamic config file at that path, and ignores every other dynamic config file.

**The Temporal server image comes with its own static config**, so you do not write a static config
to run the image:

- Images before v1.30.0 create the static config file `/etc/temporal/config/docker.yaml` each time
  the container starts.
- Images from v1.30.0 have no static config file. The static config is built into the
  `temporal-server` binary, and the server fills it in from environment variables when the server
  starts.

In every Temporal server image, the static config sets `dynamicConfigClient.filepath` to the value
of the environment variable `DYNAMIC_CONFIG_FILE_PATH`. When `DYNAMIC_CONFIG_FILE_PATH` is not set,
the path is `/etc/temporal/config/dynamicconfig/docker.yaml`.

**Making the server use a baseline file.** With the Temporal server image, use one of two ways:

- **Put the baseline file at `/etc/temporal/config/dynamicconfig/docker.yaml`**, for example by
  mounting the baseline file there.
- **Put the baseline file at any path, and set `DYNAMIC_CONFIG_FILE_PATH` to that path.**

A baseline file put in `/etc/temporal/config/dynamicconfig/` under its own name, such as
`baseline-v1.32.yaml`, changes nothing when `DYNAMIC_CONFIG_FILE_PATH` is not set, because the path
still ends in `docker.yaml`.

With a static config that you write yourself, set `dynamicConfigClient.filepath` to the path of the
baseline file. Only the static config of the Temporal server image reads `DYNAMIC_CONFIG_FILE_PATH`.

**Which dynamic config values the server uses in each setup.** Whether the server starts, and
which dynamic config values the server uses, depends on the static config and on what is at the
path in `dynamicConfigClient.filepath`:

| Setup | Does the server start? | Dynamic config values the server uses |
|---|---|---|
| The baseline file is at the path in `dynamicConfigClient.filepath` | Yes | The values in the baseline file |
| No dynamic config file is at the path, such as with an image from v1.30.0 and nothing put at the path | No, on every server release | None |
| Another dynamic config file is at the path, such as the empty dynamic config file that images before v1.30.0 have at `/etc/temporal/config/dynamicconfig/docker.yaml` | Yes | The values in the dynamic config file at the path. Every dynamic config that the dynamic config file at the path does not set keeps its default value, and nothing from the baseline file applies |
| The static config has no `dynamicConfigClient` values | Yes. The server logs one message at log level INFO, which is `Dynamic config client is not configured. Using noop client.` on v1.26.x to v1.30.x, and `Dynamic config client is not configured. Using default values.` from v1.31.0 | The default value of every dynamic config, from the Temporal server source code |

[Section 6.3](#63-confirming-that-the-cluster-uses-the-new-dynamic-config-values) covers how to
confirm in the server log that every pod uses the values of the baseline file.

> <a id="rec-dynamic-config-client-values"></a>**Recommendation:** make sure every pod reads the
> baseline file for the server release of the cluster:
>
> - **With the Temporal server image, set `DYNAMIC_CONFIG_FILE_PATH`** to the path of the baseline
>   file, for example `/etc/temporal/config/dynamicconfig/baseline-v1.32.yaml`. The name of the
>   baseline file then shows, in the environment variables of each pod, which server release the
>   baseline file is for.
> - **With a static config that you write yourself, set the `dynamicConfigClient` values** to the
>   path of the baseline file, for example:
>
>   ```yaml
>   dynamicConfigClient:
>     filepath: "/etc/temporal/config/dynamicconfig/baseline-v1.32.yaml"
>     pollInterval: "10s"
>   ```
>
> - **Give every pod of every service the same dynamic config file.** Each pod reads the dynamic
>   config file from its own disk, at the path in the static config value
>   `dynamicConfigClient.filepath`. Put the same dynamic config file at that path in every pod, for
>   example by mounting one shared dynamic config file into every pod, and make sure every change to
>   the dynamic config file reaches every pod. A custom dynamic config client can read from one
>   shared place instead ([section 8](#8-using-a-custom-dynamic-config-client)).
>
> The [recommendation for `dynamicConfigClient.pollInterval`](#rec-dynamic-config-client) explains
> why the example uses `10s`.

**When each pod reads the dynamic config file.** The static config value
`dynamicConfigClient.pollInterval` sets how often each pod checks the dynamic config file for
changes. `dynamicConfigClient.pollInterval` must be at least `5s`, or the pod does not start.

A pod reads the dynamic config file at two times:

- **When the pod starts.** If the dynamic config file has an error that makes the server ignore the
  whole dynamic config file, the pod does not start
  ([section 1.5](#15-how-the-server-handles-errors-in-the-dynamic-config-file)).
- **While the pod runs.** Every `dynamicConfigClient.pollInterval`, the pod checks whether the
  dynamic config file has changed. If the dynamic config file has changed, the pod reads the dynamic
  config file again.

A change to the dynamic config file therefore reaches every running pod within one
`dynamicConfigClient.pollInterval`.

Dynamic configs that set a rate limit, such as `frontend.rps` or `history.persistenceMaxQPS`, can
take up to one more minute to use a new value. No dynamic config shortens that minute.

> <a id="rec-dynamic-config-client"></a>**Recommendation:** set `dynamicConfigClient.pollInterval`
> to `10s`. Checking for changes is cheap, because the pod reads the whole dynamic config file only
> when the dynamic config file has changed. A long `dynamicConfigClient.pollInterval` only delays
> every change, including changes made to fix a problem while the problem is happening. The static
> config of the Temporal server image always uses `60s`, so `10s` needs a static config that you
> write yourself.

### 1.2 How dynamic configs are named

Every dynamic config name starts with a prefix followed by a dot. In `history.persistenceMaxQPS`, for
example, the prefix is `history`. The prefix shows which part of the server the dynamic config
belongs to:

| Prefix | What the dynamic configs with the prefix cover | Number in v1.32.2 |
|---|---|---|
| `history.` | The history service | 279 |
| `frontend.` | The frontend service | 87 |
| `matching.` | The matching service | 85 |
| `worker.` | The worker service, which runs the server's own background work, such as clean-up and namespace deletion | 52 |
| `system.` | Dynamic configs not tied to one service, such as switches that turn server features on or off | 77 |
| `limit.` | Size and count limits, such as the largest payload or the longest workflow history the server accepts | 37 |
| 11 smaller prefixes, such as `nexusoperation.`, `scheduler.` and `metrics.` | Smaller areas, such as Nexus operations, schedules and metrics | 67 |

The prefix names an area of the server, not always the service that reads the dynamic config. For
example, the history service reads the `worker.ESProcessor…` dynamic configs, which set how
workflow records are written to Elasticsearch. Server releases before v1.8.0 had the worker service
write those records, and the names kept the `worker` prefix.

### 1.3 Writing a dynamic config in the dynamic config file

The dynamic config file is YAML. In it, each dynamic config is written as its name followed by a
**list of entries**. Each entry in the list has a `value`, and can also have `constraints` that apply
the entry to one namespace, one task queue or one task type only:

```yaml
history.persistencePerShardNamespaceMaxQPS:
  - value: 500                  # every namespace
  - value: 250                  # except this one
    constraints:
      namespace: 'your-namespace'
```

When more than one entry in the list applies, the server uses the entry with the narrowest
constraints. In the example, `your-namespace` gets `250`, because the entry for `your-namespace` is
narrower than the entry for every namespace. Every other namespace gets `500`.

For a dynamic config that can be set per task queue, the server checks the entries in this order,
and uses the first entry that matches:

1. an entry with `namespace`, `taskQueueName` and `taskType`;
2. an entry with `namespace` and `taskQueueName`;
3. an entry with `taskQueueName` only;
4. an entry with `namespace` only;
5. the entry with no `constraints`.

An entry applies only when the constraints of the entry are exactly one of the five combinations in
the numbered list. An entry with `namespace` and `taskType` but no `taskQueueName`, for example,
never applies, and the server logs nothing about the entry. The server skips that entry and uses the
next of the five combinations that matches. When no entry matches, the dynamic config keeps its
default value from the Temporal server source code.

The Temporal server issue
[temporalio/temporal#13397](https://github.com/temporalio/temporal/issues/13397) asks for a warning
when an entry has constraints that are not one of the five combinations. The fix,
[temporalio/temporal#13399](https://github.com/temporalio/temporal/pull/13399), is not in a server
release yet. Check the issue to see which server release has the fix.

The order of the entries in the list does not matter.

Writing the same dynamic config twice is different. The server does not use the last one written.
The server treats the duplicate as an error
([section 1.5](#15-how-the-server-handles-errors-in-the-dynamic-config-file)).

A dynamic config is always written as a list, even when it has only one value. Writing the value
straight after the name is an error:

```yaml
# Error: the value is not in a list
history.persistencePerShardNamespaceMaxQPS: 500

# Correct
history.persistencePerShardNamespaceMaxQPS:
  - value: 500
```

### 1.4 Finding which constraints and values a dynamic config accepts

Not every dynamic config accepts every constraint. Each dynamic config also takes one type of value,
such as a whole number or `true` and `false`. The definition of the dynamic config in the Temporal
server source code shows both. To find the definition of a dynamic config, search the Temporal
server source code for the name of the dynamic config in quotes:

```go
HistoryPersistencePerShardNamespaceMaxQPS = NewNamespaceIntSetting(
	"history.persistencePerShardNamespaceMaxQPS",
	0,
	`HistoryPersistencePerShardNamespaceMaxQPS is the max qps each namespace on a shard can query DB`,
)
```

The definition holds the name of the dynamic config, its default value (`0` here) and a short
description. The function name in front of the definition, `NewNamespaceIntSetting` here, shows
which constraints the dynamic config accepts and how to write its value:

- **`Namespace` is the scope.** The scope decides which constraints the dynamic config accepts.
- **`Int` is the value type.** The value type decides how to write the value.

Some function names end in `WithConstrainedDefault`, such as `NewTaskQueueIntSettingWithConstrainedDefault`.
The scope and the value type are read the same way.

| Scope in the function name | Constraints the dynamic config accepts |
|---|---|
| `Global` | None. One value applies to the whole cluster. |
| `Namespace` | `namespace` |
| `TaskQueue` | `namespace`, `taskQueueName` and `taskType` (`Workflow`, `Activity` or `Nexus`) |
| `ShardID` | `shardID`, the number of a history shard |
| `Destination` | `namespace` and `destination` |
| `TaskType` | `historyTaskType` |
| `NamespaceID` | `namespaceID` |
| `ChasmTaskType` | `chasmTaskType` |

Most dynamic configs have the scope `Global` or `Namespace`. An entry with a constraint that the
scope does not accept never applies. A `namespace` constraint on a dynamic config with the scope
`Global`, for example, never changes anything.
[Section 1.5](#15-how-the-server-handles-errors-in-the-dynamic-config-file) shows what the server
logs for such an entry.

| Value type in the function name | How to write the value | What else to know |
|---|---|---|
| `Bool` | `true` or `false` | `True`, `TRUE` and `"true"` in quotes also work. |
| `Int` | A whole number without quotes, such as `500` | A number in quotes, such as `"500"`, is the wrong type. |
| `Float` | A number without quotes, such as `0.5` or `2` | A number in quotes is the wrong type. |
| `Duration` | A number and a unit, in quotes, such as `"10s"` or `"5m"` | A number without a unit is read as seconds, so `30` is 30 seconds. |
| `String` | Text, such as `"off"` | |
| `Map` or `Typed` | A YAML map of fields, such as the fields of `history.persistenceDynamicRateLimitingParams` | The description in the definition, or the playbook that covers the dynamic config, names the fields. |

A dynamic config value of the wrong type does not stop the dynamic config file from loading. Where
the entry with the wrong type matches, the dynamic config uses its default value from the Temporal
server source code, not another entry in the list.
[Section 1.5](#15-how-the-server-handles-errors-in-the-dynamic-config-file) shows what the server
logs for a value of the wrong type.

### 1.5 How the server handles errors in the dynamic config file

Some errors in the dynamic config file affect only the dynamic config they are in. Other errors make
the server ignore the whole dynamic config file.

| Error in the dynamic config file | What the server does |
|---|---|
| A dynamic config the server does not know, such as a misspelt name or a dynamic config from another server release | Logs the message `dynamic config warning` (with `unregistered key`) at log level WARN, and ignores that dynamic config. Every other dynamic config still applies. |
| A dynamic config value of the wrong type | Logs the message `dynamic config warning` (with `validation failed`) at log level WARN. Where the entry matches, the dynamic config uses its default value from the Temporal server source code, not another entry. |
| A constraint the scope of the dynamic config does not accept ([section 1.4](#14-finding-which-constraints-and-values-a-dynamic-config-accepts)) | Logs the message `dynamic config warning` (with `isn't valid for dynamic config key`) at log level WARN. The entry never applies. The next entry that matches, or the default value, is used. |
| Constraints that are not one of the allowed combinations ([section 1.3](#13-writing-a-dynamic-config-in-the-dynamic-config-file)) | Logs nothing. The entry never applies. The next entry that matches, or the default value, is used. |
| The same dynamic config written twice, a misspelt constraint name, or YAML that does not parse | Logs the message `dynamic config error` and ignores the whole dynamic config file. A pod that is starting does not start. A pod that is already running keeps the values it loaded before. |

The message `dynamic config error` is logged at log level WARN up to v1.30.x, and at log level ERROR
from v1.31.0.

For every error that does not make the server ignore the whole dynamic config file, every other
entry in the dynamic config file still applies. For a value of the wrong type, the server also logs
the message `Failed to convert value, using default` at log level WARN when a service reads that
dynamic config.

**A dynamic config the server does not know does nothing, and only a warning shows it.** A dynamic
config file written for one server release can therefore hold dynamic configs that do nothing on
another release. For that reason the baseline comes as
[one dynamic config file per minor server release](#the-baseline-files-and-what-each-file-contains),
and each baseline file holds only dynamic configs that exist in every release the baseline file
covers.

The whole dynamic config file is ignored when a dynamic config is written twice, so the baseline
never writes a dynamic config twice. Where a baseline file shows how to change a dynamic config the
baseline file already sets, the comment says to replace the entry, never to add a second one.

> <a id="rec-alert-dynamic-config-load-failure"></a>**Recommendation:** alert when a pod fails to
> load the dynamic config file. None of the changes in a dynamic config file that fails to load
> apply, and nothing else in the cluster shows it.
>
> - **From v1.31.0, with the dynamic config file read by the server itself:** provision
>   [alert 96, Dynamic Config File Failed to Load](../observability/alerts/server/runbooks/96-dynamic-config-load-failure.md).
>   The **[Dynamic Config Load Failures by Pod](../observability/dashboards/server/temporal-server-readme.md#27-dynamic-config)**
>   panel in the **Dynamic Config** row of the
>   [Temporal Server dashboard](../observability/dashboards/server/temporal-server-readme.md)
>   (v2.41.0 and later) shows the load failures of each pod.
> - **Before v1.31.0:** the panel stays empty and alert 96 never fires. Alert on the log message
>   `Unable to update dynamic config.`, which every release logs at log level ERROR each time a pod
>   fails to load the dynamic config file.
> - **With a custom dynamic config client:** the panel stays empty and alert 96 never fires, and the
>   server does not log `Unable to update dynamic config.` either. Alert on the ERROR log messages of
>   the custom dynamic config client ([section 8](#8-using-a-custom-dynamic-config-client)).
>
> **The metric behind the panel, `dynamic_config_update_failure`, shows a broken dynamic config file
> only briefly.** Each pod reads the dynamic config file every `dynamicConfigClient.pollInterval`
> ([section 1.1](#11-how-the-server-finds-and-reads-the-dynamic-config-file)):
>
> - **A broken dynamic config file** sets the metric to `1` until the pod reads the dynamic config
>   file again, and then back to `0`.
> - **A missing dynamic config file** keeps the metric at `1` until the dynamic config file is back.
> - **The panel and alert 96 hold a `1` for 10 minutes.** Alert 96 resolves by itself about 10
>   minutes later, even while the dynamic config file is still broken. Look in the pod log for the
>   message `Updated dynamic config` to confirm that a fixed dynamic config file loaded.
> - **Keep the Prometheus scrape interval shorter than `dynamicConfigClient.pollInterval`**, or the
>   `1` can fall between two scrapes.
>
> The alert covers only the errors that make the server ignore the whole dynamic config file, the
> last row of the errors table in this section. Warnings never show on the panel.
> [Section 1.6](#16-checking-for-errors-before-the-server-loads-the-dynamic-config-file) shows how to
> find both the warnings and the errors before a change to the dynamic config file reaches the
> cluster. A pod that does not start because of a broken dynamic config file sends no metric.

### 1.6 Checking for errors before the server loads the dynamic config file

`validate-dynamic-config` is a command of `temporal-server`, the same Temporal server binary that
runs the Temporal services. The command checks a dynamic config file with the same code the server
uses to load the dynamic config file, and prints every warning and error described in
[section 1.5](#15-how-the-server-handles-errors-in-the-dynamic-config-file):

```bash
temporal-server validate-dynamic-config path/to/dynamic-config-file.yaml
```

The command always prints the name of the dynamic config file first, and then one line for each
error and warning. When nothing is printed below the name, the dynamic config file has no errors and
no warnings. For example, a dynamic config file that writes `history.persistenceMaxQPS` twice
prints:

```text
dynamic-config-file.yaml
  error: decode error: yaml: unmarshal errors:
  line 3: mapping key "history.persistenceMaxQPS" already defined at line 1
```

The command always ends with exit code `0`, even when the command prints an error, so read the
printed output rather than the exit code. The Temporal server issue
[temporalio/temporal#13405](https://github.com/temporalio/temporal/issues/13405) covers the exit
code. The fix, [temporalio/temporal#13406](https://github.com/temporalio/temporal/pull/13406), is not
in a server release yet. Check the issue to see which server release has the fix.

The `validate-dynamic-config` command exists from v1.25.0, so every server release the baseline
covers has the command. From v1.30.0, the Temporal server image has the `temporal-server` binary at
`/usr/local/bin/temporal-server`.

To check a dynamic config file before the dynamic config file reaches the cluster, send the dynamic
config file to the command on standard input, and give `/dev/stdin` as the name of the dynamic config
file. The output then shows `/dev/stdin` as the name of the dynamic config file. The command only
reads the dynamic config file and changes nothing. The command can run in two places:

- **On Kubernetes**, run the command in a running pod of any Temporal service of your cluster. The
  pod already has the `temporal-server` binary of the release your cluster runs:

  ```bash
  kubectl exec -i <temporal-pod> -- \
    temporal-server validate-dynamic-config /dev/stdin < dynamic-config-file.yaml
  ```

- **With Docker**, run the command in the Temporal server image of your release, such as
  `temporalio/server:1.31.0`:

  ```bash
  docker run --rm -i <temporal-server-image-of-your-release> \
    temporal-server validate-dynamic-config /dev/stdin < dynamic-config-file.yaml
  ```

The `validate-dynamic-config` check also does not report an entry whose constraints are not one of
the allowed combinations, until the fix in
[temporalio/temporal#13399](https://github.com/temporalio/temporal/pull/13399) is in your server
release ([section 1.3](#13-writing-a-dynamic-config-in-the-dynamic-config-file)).

The `validate-dynamic-config` check also does not catch every wrong value. On v1.32.x and earlier,
for example, the `validate-dynamic-config` check accepts any text for
`system.secondaryVisibilityWritingMode`, and a misspelt value stops every visibility write
([Dual Visibility Operations playbook](./dual-visibility.md#a-typo-in-this-setting-stops-all-visibility-writes)).

This repository has a second check for a dynamic config file, the
[validate-unsafe-dynamic-config tool](../dynamic-config/validate-unsafe-dynamic-config/README.md).
The tool checks a dynamic config file for the values that
[section 5](#5-dynamic-configs-never-to-change) says never to set, such as `0` for
`matching.updateAckInterval`. The `validate-dynamic-config` check accepts such values, because such
values have the right type. Run the tool after the `validate-dynamic-config` check, from the folder
of the tool, with the server release your cluster runs:

```bash
go run . --release 1.31 path/to/dynamic-config-file.yaml
```

The [README of the tool](../dynamic-config/validate-unsafe-dynamic-config/README.md) explains what
the tool prints, and which server releases the tool covers.

> <a id="rec-validate-dynamic-config"></a>**Recommendation:**
>
> - **Run `validate-dynamic-config` on the dynamic config file before every change to the dynamic
>   config file reaches the cluster**, including changes to the baseline files. Most errors in the
>   dynamic config file show only as a warning in the server log, and the server keeps running with the old value or the
>   default value of the dynamic config with the error.
> - **Run `validate-dynamic-config` with the `temporal-server` binary of the same release as your
>   cluster.** Whether a dynamic config is known depends on the server release. A binary of another
>   release reports dynamic configs that your release knows as unknown, and misses dynamic configs
>   that your release does not know.
> - **Then run the validate-unsafe-dynamic-config tool on the same dynamic config file**, with the
>   server release your cluster runs.

**How dynamic config works is now covered.**
[Section 2](#2-choosing-the-baseline-dynamic-config-yaml-file-for-your-server-release) explains how
to pick the baseline file for your server release, and why each minor release has its own file.

## 2. Choosing the baseline dynamic config YAML file for your server release

A Temporal server version has three numbers in the major.minor.patch format of
[Semantic Versioning](https://semver.org). In v1.31.4, 1 is the major number, 31 is the minor
number and 4 is the patch number. A **minor release** is every version with the same major and
minor numbers, such as v1.31. A **patch release** is one version within a minor release, such as
v1.31.0 or v1.31.4.

Use the baseline file that matches the minor release your cluster runs. The patch number does not
matter. A cluster on v1.31.0 and a cluster on v1.31.4 both use `baseline-v1.31.yaml`.
[The baseline files and what each file contains](#the-baseline-files-and-what-each-file-contains)
lists the baseline file for each minor release.

### 2.1 Why each minor release has its own baseline dynamic config YAML file

**New server releases add new dynamic configs**, for example for a new feature or a new limit. An
older server release ignores the new dynamic configs, and `validate-dynamic-config`
([section 1.6](#16-checking-for-errors-before-the-server-loads-the-dynamic-config-file)) prints
`warning: unregistered key` for each of them. Each baseline file therefore sets only the dynamic
configs that its server release has.

Most dynamic configs in the baseline exist in every release from v1.26.0 on. Each dynamic config
that first exists in a later release is in the baseline file for that minor release and in every
baseline file after it. [Section 2.2](#22-dynamic-configs-that-need-a-later-patch-release) covers
the dynamic configs that need a later patch release, such as v1.26.2. The dynamic configs that first
exist after v1.26.0 are:

| First server release | Dynamic configs |
|---|---|
| v1.26.2 | `matching.getUserDataRefresh`, `matching.nexusEndpointsRefreshInterval` |
| v1.27.0 | `history.alignMembershipChange`, `history.allowResetWithPendingChildren`, `system.enableDeploymentVersions`, `matching.maxDeployments`, `matching.maxVersionsInDeployment`, `matching.maxTaskQueuesInDeployment`, `matching.maxTaskQueuesInDeploymentVersion`, `worker.protectedNamespaces` |
| v1.28.0 | `frontend.WorkerHeartbeatsEnabled`, `frontend.workflowRulesAPIsEnabled`, `matching.useNewMatcher`, `system.enableNamespaceHandoverWait` |
| v1.29.0 | `frontend.WorkerCommandsEnabled`, `matching.enableFairness` |
| v1.30.0 | `activity.enableStandalone`, `frontend.WorkflowPauseEnabled`, `matching.maxVersionsInTaskQueue` |
| v1.30.2 | `matching.backlogMetricsEmitInterval` |
| v1.31.0 | `frontend.enableCancelWorkerPollsOnShutdown`, `frontend.globalNamespaceWorkerDeploymentReadRPS`, `history.enableDeleteWorkflowExecutionReplication` |
| v1.32.0 | `history.namespaceRPS`, `matching.namespaceRPS`, `frontend.enableBatchOperationsForStandaloneActivities`, `history.enableStandaloneActivityOperatorCommands`, `nexusoperation.enableStandalone`, `matching.partitionScaler` |

Some of the dynamic configs that first exist after v1.26.0 need a note:

- **Commented out in the baseline files:** `worker.protectedNamespaces`, `matching.partitionScaler`
  and the multi-cluster dynamic configs
  ([section 4.7](#47-multi-cluster-replication)).
- **Gone again in a later release:** `system.enableNamespaceHandoverWait` exists from v1.28.0 to
  v1.31.x, and `history.enableDeleteWorkflowExecutionReplication` exists only in v1.31. Neither
  dynamic config exists from v1.32.0 ([section 4.7](#47-multi-cluster-replication)).
- **`matching.maxTaskQueuesInDeployment` also exists in v1.26.2 and v1.26.3**, for an earlier
  pre-release form of worker deployments. The baseline file for v1.26 leaves
  `matching.maxTaskQueuesInDeployment` out
  ([section 3.12](#312-worker-versioning)).

**Each baseline file uses the default values of its own server release, with one exception.** Some
default values change between server releases. `system.namespaceCacheRefreshInterval`, for example:

- defaults to `10s` up to v1.26.x, so `baseline-v1.26.yaml` sets `10s`.
- defaults to `2s` from v1.27.0, so every baseline file from `baseline-v1.27.yaml` on sets `2s`.

The exception is `system.enableActivityEagerExecution`, which turns eager activities on. It defaults
to `false` up to v1.31.x and to `true` from v1.32.0, and every baseline file sets `true`
([section 4.1](#41-server-features)).

Where a default value differs from the previous minor release, the baseline file says so in a
comment above the dynamic config. In `baseline-v1.27.yaml`, for example:

```yaml
# Default changed in v1.27.0: 10s in v1.26.x, 2s from v1.27.0.
system.namespaceCacheRefreshInterval:
  - value: 2s
```

### 2.2 Dynamic configs that need a later patch release

Three dynamic configs need a later patch release, not only the minor release. Each of the three is
commented out in its baseline file:

| Dynamic config | Needs | Commented out in |
|---|---|---|
| `matching.getUserDataRefresh` | v1.26.2 or later | `baseline-v1.26.yaml` |
| `matching.nexusEndpointsRefreshInterval` | v1.26.2 or later | `baseline-v1.26.yaml` |
| `matching.backlogMetricsEmitInterval` | v1.30.2 or later | `baseline-v1.30.yaml` |

If your cluster runs the patch release in the "Needs" column or a later one, remove the comment
marks. Later baseline files set these dynamic configs like any other.

[Section 7](#7-keeping-the-baseline-right-across-upgrades) covers what to do with the baseline
file when you upgrade the server to a new minor release.

**Which baseline file to use is now covered.** Next is the first part of every baseline file:
[section 3](#3-dynamic-configs-that-set-limits) explains the dynamic configs that set limits, and
why a production cluster needs each of them.

## 3. Dynamic configs that set limits

The first part of every baseline file sets limits. A **limit** caps how much work a Temporal service
takes on each second, such as calls that the service accepts and operations that the service sends
to the primary persistence store and the visibility store. Work above a limit is rejected or has to
wait.

**What the baseline files turn on that the default values leave off.** With the default dynamic
config values, several limits that a production cluster needs are off, or let one namespace use a
whole limit:

- **Limits shared by all pods of a service are off**, including the history persistence limit for all
  history pods together. Each pod has only its own limit, so the total that a service accepts grows
  with every pod you add.
- **Most limits for each namespace give one namespace the whole limit.** One busy namespace can use
  up a limit and leave nothing for the other namespaces.
- **The history task processing limits and adaptive backoff are off.**
- **Workflow ID reuse throttling is off.** One workflow ID started over and over can overload a
  history shard.

The baseline files turn on each protection in this list. Each group of limits has its own
subsection:

- [3.3 Request rate limits](#33-request-rate-limits)
- [3.4 Persistence limits](#34-persistence-limits)
- [3.5 History task processing limits](#35-history-task-processing-limits)
- [3.6 Adaptive backoff](#36-adaptive-backoff)
- [3.7 Visibility persistence limits](#37-visibility-persistence-limits)
- [3.8 Archival limit](#38-archival-limit)
- [3.9 Workflow ID reuse throttling](#39-workflow-id-reuse-throttling)
- [3.10 Batch operations](#310-batch-operations)
- [3.11 Schedules](#311-schedules)
- [3.12 Worker versioning](#312-worker-versioning)
- [3.13 Workflow size and count limits](#313-workflow-size-and-count-limits)

**Which limits the baseline files do not set.** Temporal has more limits, for single features and
for the server's own background work. A limit for one feature matters only when a cluster uses
that feature, so the baseline files leave these limits at their default values. Your cluster may
still need values other than the defaults for the features it uses. These playbooks cover the
limits:

- **Multi-cluster replication:** [Namespace Failover — Graceful Handover](./namespace-failover-graceful-handover.md)
- **Archival outages:** [Archival Backend Outage — Detection & Recovery](./detecting-recovering-archival-outage.md)
- **Nexus and callbacks:** [History Task Processing — Tuning and Troubleshooting](./history-task-processing-tuning.md)
- **Namespace deletion:** [Namespace Deletion — System Workflow](./namespace-deletion.md)
- **Task queue partitions:** [Changing Task Queue Partitions](./change-task-queue-partitions.md)
- **Background work, such as the background scans:** [Idle Cluster Resource Utilization — Baseline](./idle-cluster-resource-utilization.md)

> <a id="rec-limits-not-in-baseline"></a>**Recommendation:** read each playbook in the list that
> applies to your cluster, and set the limits it recommends in your dynamic config file, next to the
> values from the baseline file.

**The baseline values are a starting point, not values for your cluster.** The right values depend
on the number of pods, the persistence store and the workload of your cluster.

> <a id="rec-replace-example-values"></a>**Recommendation:** The limits shared by all pods of a
> service and the history persistence limit are set for an example cluster. The example cluster has
> 3 frontend, 3 history, 3 matching and 2 worker pods, and a persistence store that handles 27,000
> persistence operations per second from the history pods. Before you use a baseline file:
>
> - **Work these limits out again with the number of pods of your cluster.** A limit shared by all
>   pods of a service is split among the pods. On a cluster with more pods, each pod gets less than
>   on the example cluster. With 6 frontend pods, for example, the `frontend.globalRPS` of 7200
>   gives each frontend pod 1200 calls per second instead of 2400. The **What the baseline files
>   set** column in the tables of [section 3.3](#33-request-rate-limits) to
>   [section 3.8](#38-archival-limit) gives the rule for each limit.
> - **Start from the persistence operations per second your history pods can send before your
>   persistence store slows down.** Your cluster sends part of these operations even with no workload
>   on it. The [Idle Cluster Resource Utilization](./idle-cluster-resource-utilization.md) playbook measures or calculates that part.
> - **Load test the new values with your workload** before production. In production, each
>   subsection of this section, except [section 3.12](#312-worker-versioning) on worker versioning,
>   says where to see what its limits reject.

**The limits in this section take effect without a restart of a Temporal service.** Each dynamic
config in the baseline files that sets a limit applies while the pods run. A pod uses the new value of
a limit at most one minute after the pod reads the changed dynamic config file
([section 1.1](#11-how-the-server-finds-and-reads-the-dynamic-config-file)). During a load test, you can
change a limit and see the effect on the cluster within about a minute.

The batch operation limits are the exception. A batch operation that is already running can keep the
batch operation limits it started with, as [section 3.10](#310-batch-operations) explains.

**The limits are the same in the baseline file for every release.** From `baseline-v1.26.yaml` to
`baseline-v1.32.yaml`, every baseline file sets the same dynamic configs for the limits in this
section, to the same values. Each of these dynamic configs exists from v1.26.0 on, with the same
default value. The exceptions are:

- **`history.namespaceRPS` and `matching.namespaceRPS`**, which first exist in v1.32.0, so only
  `baseline-v1.32.yaml` sets them.
- **The worker versioning limits** of [section 3.12](#312-worker-versioning), which first exist in
  v1.27.0, v1.30.0 and v1.31.0. Each baseline file sets the worker versioning limits that its
  release has, and `baseline-v1.26.yaml` sets none.

Before the subsections for each group,
[section 3.1](#31-how-per-pod-service-wide-and-per-namespace-limits-work-together) explains how the
limits for one pod, for all pods of a service and for each namespace work together.

### 3.1 How per-pod, service-wide and per-namespace limits work together

Each limit in this section is set service-wide, per pod or per namespace, and each of the three
protects a different part of the cluster. The terms service, pod and namespace explain which part:

- **Service:** frontend, internal-frontend, history, matching or worker, the Temporal services that
  make up a cluster. Every service handles the work of every namespace on the cluster. A
  **service-wide limit** is one limit that all pods of a service share. Adding pods does not raise
  the total that a service-wide limit allows.
- **Pod:** one running copy of a service. You scale a service by running more pods of the service.
  A cluster with 3 frontend pods has one frontend service that runs on 3 pods. A **per-pod limit**
  applies to each pod on its own, so the total for the service grows with every pod you add.
- **Namespace:** a named group of workflows on a cluster, with its own settings, such as how long
  closed workflows are kept. One cluster can have many namespaces, for example one for each use
  case. The load in each namespace can be very different, such as short bursts in one namespace and
  a steady high volume in another. A **per-namespace limit** gives each namespace its own limit,
  service-wide or per pod. One busy namespace then cannot use up the limit that all namespaces
  share, which protects the other namespaces.

The frontend request rate limits show how service-wide, per-pod and per-namespace limits combine.
In the name of a dynamic config, `global` means service-wide and `namespace` means per namespace. A
name with neither is a per-pod limit for all namespaces together.

| Dynamic config | Pods | Namespaces |
|---|---|---|
| `frontend.globalRPS` | service-wide | all together |
| `frontend.rps` | per pod | all together |
| `frontend.globalNamespaceRPS` | service-wide | each separately |
| `frontend.namespaceRPS` | per pod | each separately |

The frontend request rate limits are only an example. The tables in sections
[3.3](#33-request-rate-limits), [3.4](#34-persistence-limits), [3.5](#35-history-task-processing-limits),
[3.7](#37-visibility-persistence-limits) and [3.8](#38-archival-limit) show the limits of those
sections with the same **Pods** and **Namespaces** columns. Not every limit can be set service-wide, per pod and per
namespace. One history persistence limit, `history.persistencePerShardNamespaceMaxQPS`, is set per
shard instead of per pod. [Section 3.4](#34-persistence-limits) explains shards and the per-shard
limit. The recommendations in [section 3.2](#32-why-a-production-cluster-needs-service-wide-per-pod-and-per-namespace-limits) apply to every limit, not only to the frontend request
rate limits.

**Per-pod, service-wide and per-namespace limits are now covered.**
[Section 3.2](#32-why-a-production-cluster-needs-service-wide-per-pod-and-per-namespace-limits)
explains why a production cluster needs each kind of limit.

### 3.2 Why a production cluster needs service-wide, per-pod and per-namespace limits

A production cluster needs service-wide, per-pod and per-namespace limits.
[Why set a service-wide limit](#why-set-a-service-wide-limit),
[Why keep a per-pod limit next to the service-wide limit](#why-keep-a-per-pod-limit-next-to-the-service-wide-limit)
and [Why set a per-namespace limit](#why-set-a-per-namespace-limit) each explain why a production
cluster needs one kind of limit.

#### Why set a service-wide limit

As the workload on a cluster grows, you scale a service by adding pods. The persistence store and the
other services behind the pods do not grow with the pods. With only per-pod limits, every pod you
add raises how much work the pods send to the persistence store and the other services. A
service-wide limit keeps that total the same however many pods you run. Raise the service-wide limit
only once the persistence store can take more.

#### Why keep a per-pod limit next to the service-wide limit

While a service-wide limit is set, each pod uses its part of the service-wide limit instead of its
per-pod limit. The per-pod limit is still used in three cases:

- **The service-wide limit is `0`.** `0` is the server default and turns the service-wide limit
  off, so each pod uses its per-pod limit and the total grows with every pod you add. The baseline
  files set every service-wide limit above `0`, except the two service-wide namespace limits of the
  internal-frontend service ([section 3.3](#33-request-rate-limits)). This case then comes up only
  on internal-frontend pods, or if a service-wide limit is set back to `0`.
- **A pod has just started.** A pod reads its limits when it starts, and again once a minute. When
  a pod starts, it may not yet know how many pods its service has, and then cannot work out its part
  of the service-wide limit. The pod then uses its per-pod limit for its first minute, until it reads
  its limits again. In a rolling restart of a Temporal service, every restarted pod goes through this
  first minute.
- **Each history pod reads its own history tasks.** History tasks are the work that the history
  service queues for itself, such as the tasks that fire workflow timers. Each history pod reads its
  history tasks at a speed set by its per-pod persistence limit, not by the service-wide limit
  ([History Task Processing playbook, section 2.1](./history-task-processing-tuning.md#21-loading--the-queue-readers)).

> <a id="rec-per-pod-and-service-wide"></a>**Recommendation:** for every limit that you can set
> both per pod and service-wide, set both:
>
> - **Set the service-wide limit**, such as `frontend.globalRPS` or `history.persistenceGlobalMaxQPS`,
>   to what all pods of the service should accept together, so that the total stays the same when you
>   add pods.
> - **Set the per-pod limit**, such as `frontend.rps` or `history.persistenceMaxQPS`, to the
>   service-wide limit ÷ the number of pods. A pod then works at about the same limit in the three
>   cases where the pod uses its per-pod limit.
>
> The baseline files set both:
>
> - **For most limits**, each service-wide limit is its per-pod limit × the number of pods. The pods
>   of a service then allow the same total as with the per-pod limits alone, and the total no longer
>   grows when you add pods.
> - **For the history persistence limit and the history task processing limits**, the baseline
>   files start from how many persistence operations per second the history pods can send before
>   your persistence store slows down ([section 3.4](#34-persistence-limits),
>   [section 3.5](#35-history-task-processing-limits)).

#### Why set a per-namespace limit

Per-pod and service-wide limits count the work of all namespaces together, because every pod
handles the work of every namespace. A per-namespace limit gives each namespace its own limit, so
that one busy namespace cannot take all of a limit that all namespaces share.

Every cluster has at least two namespaces. Besides the namespaces you create, the server creates
`temporal-system`, where it runs its own background workflows, such as the cleanup of old task
queues and history.

> <a id="rec-per-namespace-limits"></a>**Recommendation:** on every cluster, for every limit that
> you can set per namespace, set both the service-wide and the per-pod per-namespace limit:
>
> - **Set the service-wide per-namespace limit**, such as `frontend.globalNamespaceRPS` or
>   `history.persistenceGlobalNamespaceMaxQPS`, to the most that one namespace may send to all pods of
>   the service together.
> - **Set the per-pod per-namespace limit**, such as `frontend.namespaceRPS` or
>   `history.persistenceNamespaceMaxQPS`, to the service-wide per-namespace limit ÷ the number of
>   pods. A pod then keeps about the same per-namespace limit when the service-wide one is `0` or the
>   pod has just started.
> - **Keep each per-namespace limit below its shared limit**, such as `frontend.namespaceRPS` below
>   `frontend.rps`, or `history.persistenceNamespaceMaxQPS` below `history.persistenceMaxQPS`. 75% of
>   the shared limit is a starting point. Raise or lower the share to match how much of each limit
>   your busiest namespace needs.
> - **Never set a per-namespace limit to the same value as its shared limit**, such as
>   `frontend.namespaceRPS` equal to `frontend.rps`, or `history.persistenceNamespaceMaxQPS` equal to
>   `history.persistenceMaxQPS`. With both equal:
>   - the per-namespace limit protects no namespace, because one namespace can still use the whole
>     shared limit;
>   - when you later raise the shared limit, every namespace is still held to the old per-namespace
>     limit until you also raise the per-namespace limit.
>
>   The [History Persistence QPS Limits playbook, section 2.4](./history-persistence-qps-limits.md#24-do-not-set-the-per-namespace-limit-equal-to-the-per-pod-limit)
>   shows this measured on a test cluster.
>
> The baseline files set both.

**Why the baseline files use 75% for the per-namespace limits.** At 75%, one busy namespace can use
most of a shared limit, and at least a quarter always stays free for the other namespaces. A lower
share holds back a busy namespace while the rest of the limit sits unused. A share of 100% or more
protects no namespace at all. The quarter left free also keeps room for the server's own work in
`temporal-system`, and for any namespace you add later.

The next subsections cover each group of limits. [Section 3.3](#33-request-rate-limits) starts with
the request rate limits, which cap the calls that each Temporal service accepts.

### 3.3 Request rate limits

Request rate limits cap how many calls per second a Temporal service accepts, for each pod or for
all pods together. Request rate limits protect the pods from more calls than the pods can handle. The frontend
service accepts calls from clients and workers. The history and matching services accept calls from
the other Temporal services.

**What the frontend request rate limits count.** The frontend service has three groups of request
rate limits:

- `frontend.rps`, `frontend.globalRPS`, `frontend.namespaceRPS` and `frontend.globalNamespaceRPS`
  count the calls that start, signal, update and poll workflows, and most other calls. Visibility
  calls have their own `.visibility` limits.
- The `.visibility` limits count the calls that read from the visibility store, such as listing or
  counting workflows and schedules. The default is 10 calls per second for each namespace on each
  pod, much lower than the 2400 of `frontend.namespaceRPS`.
- `frontend.namespaceCount` and `frontend.globalNamespaceCount` limit how many calls one namespace
  holds open at the same time, for each API separately, such as workers waiting for tasks (long
  polls). The long-poll limits count how many are open, not how many arrive each second.

**Frontend request rate limits.** The table lists each frontend request rate limit, its default
value, and what the baseline files set. The **Pods** and **Namespaces** columns show what each
limit applies to, as in [section 3.1](#31-how-per-pod-service-wide-and-per-namespace-limits-work-together).

| Dynamic config (frontend service) | Pods | Namespaces | Default | What the baseline files set |
|---|---|---|---|---|
| `frontend.rps` | per pod | all together | 2400 | Keeps the default |
| `frontend.globalRPS` | service-wide | all together | 0 (off) | `frontend.rps` × frontend pods |
| `frontend.namespaceRPS` | per pod | each separately | 2400 | 75% of `frontend.rps` |
| `frontend.globalNamespaceRPS` | service-wide | each separately | 0 (off) | `frontend.namespaceRPS` × frontend pods |
| `frontend.namespaceRPS.visibility` | per pod | each separately | 10 | Keeps the default |
| `frontend.globalNamespaceRPS.visibility` | service-wide | each separately | 0 (off) | `frontend.namespaceRPS.visibility` × frontend pods |
| `frontend.namespaceCount` | per pod | each separately | 1200 | Keeps the default |
| `frontend.globalNamespaceCount` | service-wide | each separately | 0 (off) | `frontend.namespaceCount` × frontend pods |

**How the frontend limits apply to the internal-frontend service.** The internal-frontend service
is a second frontend service that only the other Temporal services call, such as the worker
service. The internal-frontend service reads the frontend dynamic configs for its limits. Most
frontend limits that the baseline files set therefore also apply to the internal-frontend pods,
including the frontend persistence limits in [section 3.4](#34-persistence-limits).

The two service-wide namespace limits are different. The internal-frontend service uses
`internal-frontend.globalNamespaceRPS` and `internal-frontend.globalNamespaceRPS.visibility`
instead of `frontend.globalNamespaceRPS` and `frontend.globalNamespaceRPS.visibility`. Both
internal-frontend dynamic configs are off by default, and the baseline files keep both off. Each
internal-frontend pod then limits each namespace with the per-pod `frontend.namespaceRPS` and
`frontend.namespaceRPS.visibility`.

> <a id="rec-internal-frontend"></a>**Recommendation:** run an internal-frontend service, and let
> only the other Temporal services, such as the worker service, call the internal-frontend
> service. The calls of the worker service, such as the API calls of batch operations, then do not
> share the namespace's frontend request rate limits with the calls of clients and workers.

**History and matching request rate limits.** The history and matching services have no
service-wide request rate limits, so each pod has its own limit. The history and matching table uses
the same columns as the frontend table.

| Dynamic config (history and matching services) | Pods | Namespaces | Default | What the baseline files set |
|---|---|---|---|---|
| `history.rps` | per pod | all together | 3000 | Keeps the default |
| `history.namespaceRPS` (v1.32.0+) | per pod | each separately | 0 (uses `history.rps`) | 75% of `history.rps` |
| `matching.rps` | per pod | all together | 1200 | Keeps the default |
| `matching.namespaceRPS` (v1.32.0+) | per pod | each separately | 0 (uses `matching.rps`) | 75% of `matching.rps` |

**Why the baseline files keep most per-pod request rate limits at their defaults.** No playbook
sizes the request rate limits yet, so every per-pod request rate limit keeps its default value,
except `frontend.namespaceRPS`, `history.namespaceRPS` and `matching.namespaceRPS`. The other values
follow the recommendations for
[per-pod and service-wide limits](#rec-per-pod-and-service-wide) and
[per-namespace limits](#rec-per-namespace-limits).

**How to see that a request rate limit is too low.** Calls that a request rate limit rejects show on
the **[Resource Exhausted with Cause](../observability/dashboards/server/temporal-server-readme.md#6-throttling-and-limits)** panel of the
[Temporal Server dashboard](../observability/dashboards/server/temporal-server-readme.md), with cause `RpsLimit`. Long polls that a long-poll limit rejects
show there with cause `ConcurrentLimit`.

**History and matching per-namespace limits from v1.32.0 on.** Only `baseline-v1.32.yaml` sets
`history.namespaceRPS` and `matching.namespaceRPS`. Calls that the two per-namespace limits
reject show on the same
**[Resource Exhausted with Cause](../observability/dashboards/server/temporal-server-readme.md#6-throttling-and-limits)** panel for the history or matching
service, with cause `RpsLimit` and scope `Namespace`. The frontend service passes these refusals on
to the client without retrying them. Before v1.32.0, only `history.rps` and `matching.rps` rejected
these calls, with scope `System`, and the frontend service retried them first. After an upgrade to
v1.32.0, clients can therefore see refusals that the frontend service used to retry.

Request rate limits protect the pods. [Section 3.4](#34-persistence-limits) covers the persistence limits,
which protect the primary persistence store behind the pods.

### 3.4 Persistence limits

Persistence limits cap how many operations per second each Temporal service sends to the cluster's
primary persistence store, reads and writes alike. Operations on the visibility store have their own
limits, covered in [section 3.7](#37-visibility-persistence-limits).

Persistence limits protect the primary persistence store from more operations than it can handle.
Every Temporal service has its own persistence limits. The history service sends most of the
persistence operations, and
[the History Persistence QPS Limits playbook](./history-persistence-qps-limits.md) covers its
persistence limits in depth.

**History persistence limits.** The table lists each history persistence limit, its default value,
and what the baseline files set. The **Pods** and **Namespaces** columns show what each limit
applies to, as in [section 3.1](#31-how-per-pod-service-wide-and-per-namespace-limits-work-together).

| Dynamic config (history service) | Pods | Namespaces | Default | What the baseline files set |
|---|---|---|---|---|
| `history.persistenceMaxQPS` | per pod | all together | 9000 | `history.persistenceGlobalMaxQPS` ÷ history pods |
| `history.persistenceGlobalMaxQPS` | service-wide | all together | 0 (off) | Persistence operations per second the history pods can send before your persistence store slows down |
| `history.persistenceNamespaceMaxQPS` | per pod | each separately | 0 (uses `history.persistenceMaxQPS`) | 75% of `history.persistenceMaxQPS` |
| `history.persistenceGlobalNamespaceMaxQPS` | service-wide | each separately | 0 (off) | 75% of `history.persistenceGlobalMaxQPS` |
| `history.persistencePerShardNamespaceMaxQPS` | per shard | each separately | 0 (uses the per-pod limit) | 500 |

**The per-shard limit.** Each history pod owns many shards, and each shard processes workflow
executions and their history tasks. Shards are not assigned to namespaces, so one shard processes
executions of many namespaces, as the
[History Task Processing playbook](./history-task-processing-tuning.md) describes. One namespace
with a burst of work on one shard can slow down every other namespace on that shard, even while the
namespace stays under its per-namespace limit for the pod.

`history.persistencePerShardNamespaceMaxQPS` caps how many persistence operations one namespace
sends on one shard. The baseline files set it to 500, the starting point from the
[Hot Shard playbook](./hot-shard-detection-remediation.md#limit-the-impact-first), which also covers
how to tune the per-shard limit. Only the history service has a per-shard limit.

> <a id="rec-persistence-limits"></a>**Recommendation:**
>
> - **Set the service-wide history persistence limit from how many persistence operations per second
>   the history pods can send before your persistence store slows down**, not from the default value
>   of the per-pod limit. To find that number, raise the limit in steps during a load test, and
>   stop when the latency of persistence operations starts to climb. The
>   [History Persistence QPS Limits playbook, check 2](./history-persistence-qps-limits.md#check-2--was-the-database-struggling)
>   describes how.
> - **Never set a per-pod persistence limit to `0`.** While the service-wide limit, such as
>   `history.persistenceGlobalMaxQPS`, is not set, what a per-pod limit of `0` does depends on when
>   the pod reads the `0`:
>   - **A running pod refuses every persistence operation**, within about a minute after the pod
>     reads the changed dynamic config file.
>   - **A pod that starts with `0` has no persistence limit at all.** For the history service, that
>     includes the per-namespace and per-shard limits
>     ([History Persistence QPS Limits playbook, section 2.6](./history-persistence-qps-limits.md#26-what-each-setting-does-when-set-to-0)).
>
>   To stop a persistence limit from rejecting operations, raise the limit instead.
>
> The baseline files set `history.persistenceGlobalMaxQPS` to 27,000, the number for the
> [example cluster](#rec-replace-example-values). `history.persistenceMaxQPS` is 27,000 ÷ the number
> of history pods, and the per-namespace limits are 75% of their shared limits.

**Persistence limits of the matching, frontend and worker services.** The matching, frontend and
worker services have the same four persistence limits as the history service, with their own prefix,
such as `matching.persistenceGlobalMaxQPS`:

- The per-pod defaults are 3000 for matching, 2000 for frontend and 500 for worker.
- No playbook sizes them yet, so the baseline files set them by the same rules as the request rate
  limits in [section 3.3](#33-request-rate-limits).
- The worker persistence limits also cap the persistence operations of the background scans that the
  worker service runs, such as the cleanup of old task queues. The
  [History and task queue scans, twice a day](./idle-cluster-resource-utilization.md#62-history-and-task-queue-scans-twice-a-day)
  in the [Idle Cluster Resource Utilization](./idle-cluster-resource-utilization.md) playbook
  covers the scans.

**How to see that a persistence limit is too low.** The
[History Persistence QPS Limits playbook, section 4](./history-persistence-qps-limits.md#4-seeing-what-is-going-on)
shows how to see which history persistence limit rejects persistence operations, and what to change.
When the rejected operations are writes of history tasks, the
[History Task Processing playbook, section 3](./history-task-processing-tuning.md#3-what-happens-when-the-persistence-limit-refuses-a-tasks-write)
covers what follows.

Persistence limits protect the primary persistence store.
[Section 3.5](#35-history-task-processing-limits) covers the history task processing limits, which
hold back a history task before the history task runs. A persistence limit refuses the write of a
history task only after the history task has run.

### 3.5 History task processing limits

By default, only the history persistence limits from [section 3.4](#34-persistence-limits) hold
back history tasks, such as the tasks that fire workflow timers. The history persistence limits
cover every persistence operation of the history service, not only history tasks. The history task
processing limits cap history tasks on their own, and hold back a history task before the history
task runs, instead of refusing its write afterwards. The
[History Task Processing playbook, section 1](./history-task-processing-tuning.md#1-the-defaults-and-when-they-stop-being-enough)
explains when the history persistence limits alone are not enough.

A production cluster needs the history task processing limits turned on, but the numbers must be
sized for your cluster. The baseline files therefore turn the limits on in shadow mode. In shadow
mode, the limits hold back no history tasks, and only count the history tasks they would hold back.
The
[History Task Processing playbook, section 5](./history-task-processing-tuning.md#5-sizing-the-limits-and-turning-them-on)
shows how to measure your cluster in shadow mode, set the numbers, and then turn shadow mode off.

The table lists the two switches and the four limits of history task processing, their default
values, and what the baseline files set. The **Pods** and **Namespaces** columns show what each
of the four limits applies to, as in [section 3.1](#31-how-per-pod-service-wide-and-per-namespace-limits-work-together).
The [History Task Processing playbook, section 4](./history-task-processing-tuning.md#4-the-task-schedulers-rate-limits)
covers what each switch and limit does.

| Dynamic config | Pods | Namespaces | Default | What the baseline files set |
|---|---|---|---|---|
| `history.taskSchedulerEnableRateLimiter` | — | — | `false` | `true`, which turns the limits on |
| `history.taskSchedulerEnableRateLimiterShadowMode` | — | — | `true` | `true`, which keeps the limits in shadow mode |
| `history.taskSchedulerMaxQPS` | per pod | all together | 0 (uses the history persistence limit) | `history.taskSchedulerGlobalMaxQPS` ÷ history pods |
| `history.taskSchedulerGlobalMaxQPS` | service-wide | all together | 0 (uses `history.taskSchedulerMaxQPS`) | `history.persistenceGlobalMaxQPS` ÷ persistence operations per history task |
| `history.taskSchedulerNamespaceMaxQPS` | per pod | each separately | 0 (uses the per-namespace history persistence limit) | 75% of `history.taskSchedulerMaxQPS` |
| `history.taskSchedulerGlobalNamespaceMaxQPS` | service-wide | each separately | 0 (uses `history.taskSchedulerNamespaceMaxQPS`) | 75% of `history.taskSchedulerGlobalMaxQPS` |

> <a id="rec-task-processing-limits"></a>**Recommendation:** keep shadow mode on until you have
> sized the history task processing limits for your cluster, then turn shadow mode off. After that,
> the [History Task Processing playbook, section 5.4](./history-task-processing-tuning.md#54-step-4--adjust)
> shows how to see that a history task processing limit is too low or too high.

The history task processing limits hold back history tasks.
[Section 3.6](#36-adaptive-backoff) covers adaptive backoff, which lowers the history persistence
limit while the primary persistence store struggles.

### 3.6 Adaptive backoff

**Adaptive backoff** lowers the persistence limit of each history pod while the primary persistence
store is slow or its operations time out. When the persistence store recovers, adaptive backoff
raises the persistence limit of each history pod again, step by step. The persistence limit of a
history pod is its share of `history.persistenceGlobalMaxQPS`, which the baseline files set, as
[Why keep a per-pod limit next to the service-wide limit](#why-keep-a-per-pod-limit-next-to-the-service-wide-limit)
describes.

Adaptive backoff does not change the per-namespace history persistence limits, such as
`history.persistenceGlobalNamespaceMaxQPS`, or the per-shard limit
`history.persistencePerShardNamespaceMaxQPS`. [Section 3.4](#34-persistence-limits) covers both.

Adaptive backoff is off by default, and the baseline files turn adaptive backoff on for the history
service:

```yaml
history.persistenceDynamicRateLimitingParams:
  - value:
      enabled: true
      latencyThreshold: 200.0
      errorThreshold: 0.05
      rateMultiMin: 0.2
```

**Adaptive backoff fields.** The table lists the fields that the baseline files set, their default
values, and what each field does. The fields that the baseline files do not set keep their default
values.

| Field | Default | What the baseline files set | What the field does |
|---|---|---|---|
| `enabled` | `false` | `true` | Turns adaptive backoff on. With `enabled: true` and both thresholds at `0`, adaptive backoff never lowers the persistence limit of the pod. |
| `latencyThreshold` | `0` (off) | `200.0`, an example | The average latency, in milliseconds, of the pod's most recent persistence operations, not a p99. Above `latencyThreshold`, adaptive backoff lowers the persistence limit of the pod. |
| `errorThreshold` | `0` (off) | `0.05`, an example | The share of the pod's most recent persistence operations that time out, `0.05` being 5%. Other errors do not count. Above `errorThreshold`, adaptive backoff lowers the persistence limit of the pod. |
| `rateMultiMin` | `0.8` | `0.2` | How far adaptive backoff can lower the persistence limit of the pod. At `0.8`, the persistence limit goes down to 80% of its value at the lowest. At `0.2`, the persistence limit can go down to 20%. |

**How to choose the adaptive backoff thresholds and `rateMultiMin`.** The `latencyThreshold` and
`errorThreshold` values in the baseline files are examples. Set the thresholds from the latency and
the timeouts your primary persistence store shows when it is struggling. The default `rateMultiMin`
of `0.8` lets adaptive backoff lower the persistence limit only to 80%, which is too little to
protect a persistence store that is struggling. The
[History Persistence QPS Limits playbook, section 7.3](./history-persistence-qps-limits.md#73-adaptive-backoff)
covers every field of adaptive backoff for the history service.

The frontend, matching and worker services have their own adaptive backoff dynamic configs, such as
`matching.persistenceDynamicRateLimitingParams`, with the same fields and default values. Each of
them lowers the persistence limit of the pods of its own service, in the same way as the history
version. The baseline files turn on only the history version, because the history service sends most
of the persistence operations. The frontend, matching and worker versions are in the baseline files,
commented out, with the same values as the history version.

> <a id="rec-adaptive-backoff-other-services"></a>**Recommendation:** to turn adaptive backoff on for
> the frontend, matching or worker service, remove the `#` in front of the lines of its version in
> the baseline file, and set its thresholds in the same way as for the history service.

**How to see that adaptive backoff lowers the persistence limit of a pod.** The
[History Persistence QPS Limits playbook, check 2](./history-persistence-qps-limits.md#check-2--was-the-database-struggling)
shows how to see when adaptive backoff lowers the persistence limit of a history pod, and what to do
next.

Adaptive backoff protects the primary persistence store while the store struggles.
[Section 3.7](#37-visibility-persistence-limits) covers the visibility persistence limits, which
protect the visibility store.

### 3.7 Visibility persistence limits

Visibility persistence limits limit how many operations per second each pod sends to the visibility
store. The visibility store holds the workflow records that API calls such as
`ListWorkflowExecutions` and `CountWorkflowExecutions` read. The history service writes those
records when workflows start, change and close. Visibility reads and visibility writes each have
their own limit, in operations per second.

The table lists the read limit and the write limit, their default values, and what the baseline
files set. The **Pods** and **Namespaces** columns show what the read limit and the write limit
apply to, as in [section 3.1](#31-how-per-pod-service-wide-and-per-namespace-limits-work-together).

| Dynamic config | Pods | Namespaces | Default | What the baseline files set |
|---|---|---|---|---|
| `system.visibilityPersistenceMaxReadQPS` | per pod | all together | 9000 | Keeps the default |
| `system.visibilityPersistenceMaxWriteQPS` | per pod | all together | 9000 | Keeps the default |

The visibility persistence limits have no service-wide or per-namespace version. Each pod of each
Temporal service counts its own operations against the full limits, so a visibility store can
receive up to the limit × the number of pods. A cluster with two visibility stores, as the
[Dual Visibility playbook](./dual-visibility.md) describes, counts the operations of each store
separately against the same limits.

**Which Temporal services perform visibility reads and writes.** Each Temporal service sends
different operations to the visibility store:

- **History pods perform all writes.** For each workflow run, the history service writes a
  record when the run starts, when the run closes, and when the run is deleted at the end of its
  retention period. Each change to the search attributes or memo of the run adds one more write.
- **Frontend pods perform most reads**, for API calls such as `ListWorkflowExecutions`,
  `CountWorkflowExecutions` and `ListSchedules`. Each visibility API call makes one read.
- **Worker and matching pods perform a few reads** for the server's own work, such as deleting a
  namespace or worker versioning.

**What the default values mean for a cluster.** The
[example cluster](#rec-replace-example-values) has 3 history pods and 3 frontend pods:

- The history service can send up to 27,000 writes per second to each visibility store (3 history
  pods × the `system.visibilityPersistenceMaxWriteQPS` default of 9000). At three writes per
  workflow run, 27,000 writes per second is about 9,000 workflow runs per second.
- Clients can make up to 30 visibility API calls per second for each namespace (3 frontend pods ×
  the `frontend.namespaceRPS.visibility` default of 10, [section 3.3](#33-request-rate-limits)),
  far below the read limit.

The default write limit protects the visibility store only if the visibility store can handle
27,000 writes per second.

> <a id="rec-visibility-persistence-limits"></a>**Recommendation:**
>
> - **Set `system.visibilityPersistenceMaxWriteQPS` to the writes per second your visibility store
>   can handle before it slows down, ÷ the number of history pods.** Only history pods write, so
>   the write limit does not change anything on the other pods.
> - **Keep `system.visibilityPersistenceMaxReadQPS` at its default value.** The frontend request
>   rate limits already cap the reads that clients make.
>
> The baseline files keep both default values, because how many writes per second a visibility store
> can handle depends on the store type, a SQL database or Elasticsearch, and on the size of the
> store. The visibility persistence limits work the same way for both store types. Two panels help
> you choose the write limit:
>
> - The
>   **[Visibility Write Request Rate per Store](../observability/dashboards/server/temporal-server-readme.md#16-visibility)**
>   panel shows how many writes each visibility store receives today.
> - The
>   **[Visibility Write Latency per Store](../observability/dashboards/server/temporal-server-readme.md#16-visibility)**
>   panel shows when a visibility store slows down.

**How to see that a visibility persistence limit is too low.** Persistence operations that a
visibility persistence limit rejects show on the
**[Visibility Rate Limit Rejections per Store](../observability/dashboards/server/temporal-server-readme.md#16-visibility)**
panel of the [Temporal Server dashboard](../observability/dashboards/server/temporal-server-readme.md),
with cause `PersistenceLimit`. The history service retries rejected writes, so a write limit that is
too low makes workflow records show up late in list results, on the
**[Visibility Task End-to-End Latencies](../observability/dashboards/server/temporal-server-readme.md#16-visibility)**
panel. Rejections with cause `PersistenceLimit` and late records show the same way for a SQL and an
Elasticsearch visibility store. Only cause `PersistenceLimit` comes from a visibility persistence
limit. The panel description explains the other causes that the panel can show.

With two visibility stores, while one store is down, the healthy store receives the same writes
again and again, and the write limit can reject writes to the healthy store. Fix the failing store
before you raise `system.visibilityPersistenceMaxWriteQPS`. The
[Dual Visibility playbook](./dual-visibility.md#should-you-raise-the-write-rate-limit) explains why.

Visibility persistence limits protect the visibility store. [Section 3.8](#38-archival-limit) covers
the archival limit, which protects the archival store.

### 3.8 Archival limit

The archival limit caps how many archive requests per second each history pod sends to the archival
store, such as an S3 bucket. The archival limit matters only when archival is turned on.

Temporal has two archival types, and each is turned on separately. History archival saves the event
history of each workflow that closes, and visibility archival saves its visibility record. The
archival limit counts one archive request for each archival type that is turned on. With both
archival types turned on, each workflow that closes uses two archive requests.

The table lists the archival limit, its default value, and what the baseline files set. The **Pods**
and **Namespaces** columns show what the archival limit applies to,
as in [section 3.1](#31-how-per-pod-service-wide-and-per-namespace-limits-work-together).

| Dynamic config (history service) | Pods | Namespaces | Default | What the baseline files set |
|---|---|---|---|---|
| `history.archivalBackendMaxRPS` | per pod | all together | 10000 | Keeps the default |

The archival limit has no service-wide version, so the total for the cluster grows with every
history pod you add.

> <a id="rec-archival-limit"></a>**Recommendation:** set `history.archivalBackendMaxRPS` to the
> archive requests per second that your archival store can handle ÷ the number of history pods.
> Never set `history.archivalBackendMaxRPS` below the number of archival types turned on, which is 2
> with history archival and visibility archival, and never set it to `0`. Below that number, no
> archive request can go through, and archival stops completely. The baseline files keep the
> default, because how many archive requests per second an archival store can handle depends on the
> store.

**How to see that the archival limit is too low.** Archive requests over the archival limit wait, so
an archival limit that is too low makes archiving slow, on the
**[Archive Time per History Pod](../observability/dashboards/server/temporal-server-readme.md#21-archival-health)**
panel of the [Temporal Server dashboard](../observability/dashboards/server/temporal-server-readme.md).
[Section 3, Detection](./detecting-recovering-archival-outage.md#3-detection), of the
[Archival Backend Outage — Detection & Recovery](./detecting-recovering-archival-outage.md) playbook
explains how the archival limit shows on the dashboard, including when archival stops completely.

The archival limit protects the archival store.
[Section 3.9](#39-workflow-id-reuse-throttling) covers workflow ID reuse throttling, the only limit
in the baseline files that counts the starts of one workflow ID instead of the work of a service or
a namespace.

### 3.9 Workflow ID reuse throttling

**Why a production cluster needs limits on the runs of one workflow ID.** The history service
splits its work into shards. Temporal picks the shard of each workflow from the workflow's namespace
and workflow ID. Workflows with different workflow IDs are therefore spread across all the shards,
and no single shard carries much more work than the others.

Every run of the same workflow ID in the same namespace, however, goes to the same shard. A workload
that gives one workflow ID many runs in a short time puts all of that load on one shard, and the
shard can become a **hot shard**. A hot shard is a shard with much more work than the other shards.
A hot shard slows down every other workflow on the shard, including workflows of other namespaces on
the cluster.

One workflow ID gets many runs in a short time in two ways:

- **A client starts the workflow ID over and over**, especially with the `TerminateIfRunning`
  workflow ID reuse policy. A client start is a start, signal-with-start or update-with-start call.
- **The workflow starts its own next run over and over.** The workflow calls continue-as-new after
  very little work, or fails fast and retries with a workflow retry policy.

[Section 2, Detect](./hot-shard-detection-remediation.md#2-detect), of the
[Hot Shard — Detection & Remediation](./hot-shard-detection-remediation.md) playbook shows how to
confirm a hot shard and find the workflow ID behind the hot shard.
[Kind 2 — a single hot workflow ID](./hot-shard-detection-remediation.md#kind-2--a-single-hot-workflow-id),
in the same playbook, covers how to change a workload that gives one workflow ID many runs.

**The dynamic configs for the runs of one workflow ID.**
`history.workflowIdReuseMinimalInterval` covers a workflow that starts its own next run over and
over. `history.enableWorkflowIdReuseStartTimeValidation` covers a client that starts the workflow ID
over and over. The baseline files also set `worker.historyScannerDataMinAge`, which cleans up after
refused client starts. The table lists the three dynamic configs, what each dynamic config does,
their default values, and what the baseline files set.

| Dynamic config | What the dynamic config does | Default | What the baseline files set |
|---|---|---|---|
| `history.workflowIdReuseMinimalInterval` | Sets the shortest time between the starts of two runs of one workflow ID. Holds back a continue-as-new run or a workflow retry | `1s`, in effect by default | Keeps the default `1s` |
| `history.enableWorkflowIdReuseStartTimeValidation` | Turns on workflow ID reuse throttling, which refuses a client start that comes sooner than `history.workflowIdReuseMinimalInterval` | `false` | `true` |
| `worker.historyScannerDataMinAge` | Sets how old leftover history must be before the history scavenger removes the leftover history | 60 days | `1h` |

**How `history.workflowIdReuseMinimalInterval` holds back continue-as-new and workflow retries.**
`history.workflowIdReuseMinimalInterval` is in effect by default, with nothing to turn on. Temporal
never refuses a new run from continue-as-new or a workflow retry. Temporal holds the new run back
instead, until `history.workflowIdReuseMinimalInterval` has passed since the previous run started.

For example, a workflow run starts and calls continue-as-new 200 ms later. With the default `1s`,
the next run starts 1 second after the previous run started, not right away. A workflow that
continues-as-new in a loop therefore starts at most one run per second.

A larger `history.workflowIdReuseMinimalInterval` holds back every continue-as-new run and workflow
retry for longer. A `history.workflowIdReuseMinimalInterval` of `0` removes the hold.

> <a id="rec-workflow-id-reuse-interval"></a>**Recommendation:** keep
> `history.workflowIdReuseMinimalInterval` at the default `1s`. Do not set
> `history.workflowIdReuseMinimalInterval` to `0`, because `0` lets a workflow that continues-as-new
> or retries in a loop start new runs with no pause.

**How `history.enableWorkflowIdReuseStartTimeValidation` refuses client starts that come too soon.**
Temporal never holds back a client start. Without workflow ID reuse throttling, Temporal accepts
every client start, however soon the client start comes after the previous run started.
`history.enableWorkflowIdReuseStartTimeValidation` turns workflow ID reuse throttling on. Workflow ID
reuse throttling refuses a client start of a workflow ID whose current run started less than
`history.workflowIdReuseMinimalInterval` ago. The client gets `RESOURCE_EXHAUSTED` with the cause
`BusyWorkflow`. With `history.workflowIdReuseMinimalInterval` at `0`, workflow ID reuse throttling
refuses no client start.

For example, a client starts the workflow ID `order-123` ten times within one second, with the
`TerminateIfRunning` workflow ID reuse policy. With workflow ID reuse throttling off, each start
terminates the previous run and starts a new run, so one shard gets ten runs. With workflow ID reuse
throttling on and the default `1s`, the first start succeeds and the other nine starts are refused.

The baseline files turn workflow ID reuse throttling on for every namespace, as a safe starting
point. `history.enableWorkflowIdReuseStartTimeValidation` can also be set for each namespace, so
workflow ID reuse throttling can be on for some namespaces and off for others.

> <a id="rec-workflow-id-reuse-per-namespace"></a>**Recommendation:** decide for each namespace
> whether workflow ID reuse throttling should be on or off.

To turn workflow ID reuse throttling off for one namespace, and keep workflow ID reuse throttling on
for every other namespace, add an entry for that namespace:

```yaml
history.enableWorkflowIdReuseStartTimeValidation:
  - value: true
  - value: false
    constraints:
      namespace: 'namespace-a'
```

To turn workflow ID reuse throttling on only for one or two namespaces, replace the entry with one
entry for each namespace. The other namespaces keep the default `false`:

```yaml
history.enableWorkflowIdReuseStartTimeValidation:
  - value: true
    constraints:
      namespace: 'namespace-a'
  - value: true
    constraints:
      namespace: 'namespace-b'
```

**Why the baseline files lower `worker.historyScannerDataMinAge` to `1h`.** Each refused client
start still adds a small piece of history that no workflow uses, called leftover history, so many
refused starts make the persistence store grow. The history scavenger removes leftover history, but
by default only leftover history older than 60 days. With `1h`, the history scavenger removes
leftover history at its next run, about every 12 hours. The
[History Growth from Duplicate Workflow Starts playbook](./history-growth-duplicate-workflow-starts.md#server-side-start-limits-and-what-each-does-to-leftover-history)
covers the leftover history.

`history.workflowIdReuseMinimalInterval`, `history.enableWorkflowIdReuseStartTimeValidation` and
`worker.historyScannerDataMinAge` take effect without a restart of a Temporal service.

Workflow ID reuse throttling limits the starts of one workflow ID.
[Section 3.10](#310-batch-operations) covers batch operations, which run one action on many
workflows, and the limits that Temporal sets on batch operations by default.

### 3.10 Batch operations

**What a batch operation is.** A batch operation takes a visibility query and runs one action on
every workflow that matches the query, which can be thousands of workflows. On every release that
this playbook covers, the actions are terminate, cancel, signal, reset, delete and update workflow
options. From v1.27.0 on, releases also add actions on activities. Each batch operation runs as an
internal workflow on the worker service.

For example, this Temporal CLI command starts a batch signal to every workflow of the type
`OrderWorkflow`:

```bash
temporal workflow signal \
    --namespace your-namespace \
    --query "WorkflowType='OrderWorkflow'" \
    --name YourSignal \
    --input '{"YourInputKey": "YourInputValue"}' \
    --reason "Notify all running orders"
```

If thousands of `OrderWorkflow` workflows are running, the batch signal sends one API call to each
of them. From v1.27.0 on, Temporal adds `ExecutionStatus='Running'` to the query of a batch signal,
terminate, cancel or update of workflow options, so the query does not need it. On v1.26, the batch
signal also sends one API call to every closed `OrderWorkflow`, which adds API calls but changes
nothing.

**Why Temporal limits batch operations by default.** A batch operation over thousands of workflows
puts load on the cluster for as long as the batch operation runs. Temporal keeps the default batch
operation limits low, so that the load from one batch operation stays small.

**Where the batch API calls count against limits on the frontend service.** The worker service
sends the batch API calls to the frontend service:

- Without an internal-frontend service, the batch API calls go to the same frontend pods as the
  clients and workers of the namespace, and count against the same namespace request rate limit
  ([section 3.3](#33-request-rate-limits)). A batch operation that uses up the namespace request
  rate limit gets the API calls of the namespace's clients and workers refused or delayed.
- With an internal-frontend service, as [section 3.3](#rec-internal-frontend) recommends, the batch
  API calls go to the internal-frontend pods and get a namespace request rate limit of their own.

**Where the batch API calls count against limits on the history service.** The history service
handles each batch API call the same way as the API call that a client sends to signal, cancel,
terminate, delete or reset one workflow. On the history service, the batch API calls count against
the same limits as the API calls of other workflows:

- `history.rps` on each history pod, which all namespaces share
  ([section 3.3](#33-request-rate-limits)).
- From v1.32.0 on, `history.namespaceRPS`, which all workflows of the namespace share.
- The history task processing limits ([section 3.5](#35-history-task-processing-limits)), because
  each signal, cancel or terminate also creates history tasks.

A batch operation with a high rate of API calls per second can therefore slow down other workflows,
or get the API calls of other workflows refused, for as long as the batch operation runs. The batch
operation limits are the only limits that count the batch API calls on their own.

**What the baseline files set for batch operations.** Every baseline file keeps the batch operation
limits at their default values. Each batch operation limit can be set for each namespace:

| Dynamic config | What the limit caps | Default | What the baseline files set |
|---|---|---|---|
| `frontend.MaxConcurrentBatchOperationPerNamespace` | Batch operations running at the same time in one namespace | 1 | Keeps the default |
| `worker.batcherRPS` | API calls per second that one batch operation sends | 50 | Keeps the default |
| `worker.batcherConcurrency` | API calls that one batch operation sends at the same time | 5 | Keeps the default |

**What the default batch operation limits mean for a large batch operation.** With the default
values:

- Each namespace runs one batch operation at a time. A second batch operation in the same namespace
  is refused while the first batch operation runs.
- One batch operation sends at most 50 API calls per second. When API calls are slow to finish, the
  batch operation sends fewer, because it waits for each answer and has at most 5 API calls waiting
  at the same time. At 200 milliseconds for each API call, for example, 5 API calls at the same time
  allow at most 25 API calls per second.
- A batch operation over 1,000,000 workflows takes at least 5.5 hours (1,000,000 API calls ÷ 50
  API calls per second), and longer when API calls are slow to finish.
- On v1.26 to v1.28, the `--rps` option of a Temporal CLI batch command, such as
  `temporal workflow cancel --query '…' --rps 10`, sets a lower rate for that one batch operation,
  up to `worker.batcherRPS`. From v1.29.0 on, the server ignores `--rps`, and every batch operation
  gets `worker.batcherRPS`.

**Why the baseline files keep the default batch operation limits.** The baseline files keep the
default values, so that batch operations add little load to the cluster. Raising the batch
operation limits makes a batch operation finish sooner, and adds load to the cluster:

- Each batch operation that runs at the same time sends up to its own `worker.batcherRPS`. With
  `frontend.MaxConcurrentBatchOperationPerNamespace` at 3, for example, one namespace can send up to
  3 × `worker.batcherRPS` batch API calls per second.
- Raising `worker.batcherRPS` alone does not make a batch operation faster when API calls are slow,
  because `worker.batcherConcurrency` caps the API calls waiting at the same time.

> <a id="rec-batch-operation-limits"></a>**Recommendation:** raise the batch operation limits only
> for a batch operation that must finish fast, such as a batch reset of many workflows after a bad
> deployment. Raise `worker.batcherRPS` and `worker.batcherConcurrency` together, and only for the
> namespace that needs them. A starting point is `worker.batcherConcurrency` =
> `worker.batcherRPS` ÷ 10, which assumes that each API call takes about 100 milliseconds. After the
> batch operation finishes, set `worker.batcherRPS` and `worker.batcherConcurrency` back to their
> default values.

**When a new value of a batch operation dynamic config applies.** None of the batch operation
dynamic configs needs a restart of a Temporal service. After you change a batch operation dynamic
config in the dynamic config file, the new value applies as follows:

- A new value of `frontend.MaxConcurrentBatchOperationPerNamespace` applies to the next batch
  operation that starts.
- A new value of `worker.batcherConcurrency` applies to batch operations that start after the
  worker pods read the changed dynamic config file. A batch operation that is already running keeps the old
  value until the batch operation restarts on a worker pod, for example after the worker pod that
  runs the batch operation restarts.
- From v1.32.0 on, a new value of `worker.batcherRPS` reaches a batch operation that is already
  running within about a minute. Before v1.32.0, a batch operation that is already running keeps the old
  value of `worker.batcherRPS` until the batch operation restarts on a worker pod, as with
  `worker.batcherConcurrency`.

**How to see a refused batch operation.** A refused batch operation shows on the
**[Resource Exhausted with Cause](../observability/dashboards/server/temporal-server-readme.md#6-throttling-and-limits)**
panel of the [Temporal Server dashboard](../observability/dashboards/server/temporal-server-readme.md),
for the frontend service with the operation `StartBatchOperation` and the cause `ConcurrentLimit`.
The cause `ConcurrentLimit` on other operations means refused long polls, as
[section 3.3](#33-request-rate-limits) explains.

From v1.26.2 on, the server does not log a refused batch operation by default. Setting
`system.logAllReqErrors` to `true` for the namespace makes the frontend service log every failed API
call of the namespace with the message `service failures` at log level ERROR. On v1.26.0 and
v1.26.1, the frontend service logs a refused batch operation with the same message at log level
ERROR by default.

> <a id="rec-log-all-req-errors"></a>**Recommendation:** turn `system.logAllReqErrors` on for one
> namespace only while you investigate, and turn `system.logAllReqErrors` off afterwards.
> `system.logAllReqErrors` logs every failed API call of the namespace, not only refused batch
> operations.

The baseline files carry the `system.logAllReqErrors` entry commented out, with the dynamic configs
for troubleshooting ([section 4.9](#49-troubleshooting)). To turn `system.logAllReqErrors` on for one
namespace, remove the comment marks and put your namespace name in the entry. Every other namespace
keeps the default `false`:

```yaml
system.logAllReqErrors:
  - value: true
    constraints:
      namespace: 'your-namespace'
```

To turn `system.logAllReqErrors` off again, put the comment marks back.

**How to turn batch operations off for one namespace.** `frontend.enableBatcher` turns batch
operations on or off for each namespace, and is `true` by default. With `frontend.enableBatcher`
set to `false` for a namespace, the frontend service refuses every new batch operation of the
namespace with a "permission denied" error. The frontend service also refuses the Temporal CLI
commands that list, describe and stop batch operations of the namespace. A batch operation that is
already running keeps running.

> <a id="rec-turn-off-batch-operations"></a>**Recommendation:** before you set
> `frontend.enableBatcher` to `false` for a namespace, look for batch operations of the namespace
> that are still running, with the Temporal CLI command `temporal batch list`. Stop each running
> batch operation with the Temporal CLI command `temporal batch terminate`, or let each running
> batch operation finish. Then set `frontend.enableBatcher` to `false`.

The baseline files set `frontend.enableBatcher` to `true` for every namespace. To turn batch
operations off for one namespace, add an entry for the namespace under the existing
`frontend.enableBatcher` in your dynamic config file. Every other namespace keeps `true`:

```yaml
frontend.enableBatcher:
  - value: true
  - value: false
    constraints:
      namespace: 'your-namespace'
```

To turn batch operations on again, remove the entry for the namespace from your dynamic config
file.

**Batch operations are now covered.** Schedules also run as internal workflows on the worker
service and put load on the cluster. [Section 3.11](#311-schedules) covers schedules, which start
workflows at set times, and the limit that Temporal sets on how fast schedules start workflows.

### 3.11 Schedules

**What a schedule is.** A schedule starts a workflow at set times, for example every hour. The
Temporal CLI command `temporal schedule create` creates a schedule, such as the `hourly-report`
schedule that starts a `ReportWorkflow` workflow every hour:

```bash
temporal schedule create \
    --namespace your-namespace \
    --schedule-id hourly-report \
    --interval 1h \
    --workflow-id hourly-report-run \
    --task-queue your-task-queue \
    --type ReportWorkflow
```

The workflows that a schedule starts are ordinary workflows in your namespace, and your own workers
run the workflows. Your workers that poll `your-task-queue` run every `ReportWorkflow` workflow that
the `hourly-report` schedule starts.

**Which implementation of schedules this section covers.** Temporal has two implementations of
schedules, the classic implementation and the newer CHASM implementation. CHASM is a newer framework
inside the Temporal server. On every release up to v1.32, the classic implementation runs every
schedule by default, and this section covers the classic implementation.

> <a id="rec-schedule-classic-implementation"></a>**Recommendation:** run every schedule on the
> classic implementation. From v1.30.0, keep `history.enableCHASMSchedulerCreation` and
> `history.enableCHASMSchedulerMigration` at their default value `false`. Releases before v1.30.0
> have only the classic implementation.

**Dynamic configs for schedules.** Three dynamic configs control how fast the schedules of a
namespace start workflows, and how many pods of the Temporal worker service run the schedules. Each
schedule dynamic config can be set for each namespace.

| Dynamic config | Default | What the baseline files set |
|---|---|---|
| `worker.schedulerNamespaceStartWorkflowRPS` | 30 | Keeps the default |
| `worker.perNamespaceWorkerCount` | 1 | Keeps the default |
| `worker.perNamespaceWorkerOptions` | A default for each option, listed in the [table of worker options](#schedule-worker-options) | Not set, so every option keeps the default |

- `worker.schedulerNamespaceStartWorkflowRPS` is the most workflows per second that the schedules of
  one namespace start together. The start limit delays starts above the limit:
  - **A delayed start still happens.**
  - **A delayed schedule can skip its next starts.** While a schedule waits for the start limit, the
    schedule starts nothing else. Each schedule has a catch-up window, a setting of the schedule
    that says how late a start can still happen. A start that is already later than the catch-up
    window when the wait ends is skipped.

  A start can also fail for other reasons, such as errors from the cluster. The
  **[Schedule Starts Missed, Dropped or Failed](../observability/dashboards/server/temporal-server-readme.md#26-schedules)**
  panel shows skipped and failed starts.
- `worker.perNamespaceWorkerCount` is the number of workers that run the schedules of one
  namespace. The server spreads the workers over the worker pods. At the default of 1, one worker
  runs every schedule of the namespace.
- `worker.perNamespaceWorkerOptions` is a set of worker options, such as the number of pollers, for
  the workers that run the schedules of one namespace. The
  [table of worker options](#schedule-worker-options) lists the options.

<a id="schedule-worker-options"></a>
`worker.perNamespaceWorkerOptions` sets options only for the internal workers of the worker
service, not for your own SDK workers. Each option is a per-worker value, not a total across all
workers. Raising `worker.perNamespaceWorkerCount` adds workers, and each added worker gets the same
values. `worker.perNamespaceWorkerOptions` takes Go SDK worker options, but Temporal reads only
eight options and ignores every other option without a warning:

| Option in `worker.perNamespaceWorkerOptions` | What the option sets, for each worker | Default |
|---|---|---|
| `MaxConcurrentWorkflowTaskPollers` | Maximum number of workflow task pollers | 2, and a lower value is raised to 2 |
| `MaxConcurrentActivityTaskPollers` | Maximum number of activity task pollers | 2, and a lower value is raised to 2 |
| `MaxConcurrentWorkflowTaskExecutionSize` | Maximum number of workflow tasks that run concurrently | 1000 |
| `MaxConcurrentActivityExecutionSize` | Maximum number of activities that run concurrently | 1000 |
| `MaxConcurrentLocalActivityExecutionSize` | Maximum number of local activities that run concurrently | 1000 |
| `WorkerActivitiesPerSecond` | Maximum number of activities started per second | 100,000, the Go SDK default |
| `WorkerLocalActivitiesPerSecond` | Maximum number of local activities started per second | 100,000, the Go SDK default |
| `StickyScheduleToStartTimeout` | How long a workflow task waits for the worker that last ran the workflow, before any worker can pick up the workflow task | 5 seconds, the Go SDK default |

**When to raise the schedule dynamic configs.** The start limit counts how many workflows the
schedules of a namespace start in each second, not how many schedules the namespace has:

- A namespace with many schedules that fire at different times stays under the start limit.
- A namespace with many schedules that fire at the same moment, such as at the top of every hour,
  goes over the start limit at that moment. The workflows above the start limit start late, one
  second later for every 30 workflows at the default start limit. The
  **[Schedule Start Delay by Namespace](../observability/dashboards/server/temporal-server-readme.md#26-schedules)**
  panel shows how late the workflows start.

> <a id="rec-schedule-jitter"></a>**Recommendation:** where your use case allows a workflow to start
> a little later or at a different minute, consider spreading the start times of schedules that
> fire at the same moment before you raise any schedule dynamic config. A start that the start
> limit delays for more than 5 seconds (1 second before v1.28.0) puts more load on the cluster than
> a start without a delay. Schedules have two ways to spread the start times:
>
> - Jitter, the `--jitter` option of the Temporal CLI command `temporal schedule create`, delays
>   each start by a random time between zero and the value of the option, and never past the next
>   start time of the schedule. Each schedule gets its own random delays.
> - Offsets, the part after the slash in the `--interval` option, move a schedule to a fixed minute.
>   An offset spreads the start times only when the schedules get different offsets. For example,
>   hourly schedules with `--interval 60m/15m` start at 15 minutes past each hour, and hourly
>   schedules with `--interval 60m/30m` start at half past each hour.

To add jitter or an offset to a schedule that already exists, use the Temporal CLI command
`temporal schedule update`, or the schedule update call of your SDK client. The Temporal CLI command
`temporal schedule update` replaces the whole schedule, and resets every option you leave out to
the option's default. Run the Temporal CLI command `temporal schedule describe` first, and pass
every option of the schedule again together with the new `--jitter` or `--interval`.

> <a id="rec-schedule-start-limit"></a>**Recommendation:** for a namespace whose schedules must start
> more than 30 workflows per second, raise all three schedule dynamic configs together, for that
> namespace only:
>
> - `worker.schedulerNamespaceStartWorkflowRPS` to the number of schedule starts per second that the
>   namespace needs.
> - `worker.perNamespaceWorkerCount` to the number of worker pods, so that every worker pod runs a
>   share of the schedules.
> - `MaxConcurrentWorkflowTaskPollers` in `worker.perNamespaceWorkerOptions` to about one poller for
>   every 4 starts per second, counting all worker pods together. The Temporal team that wrote the
>   scheduler gives this rule of thumb, and says that more pollers do little harm.
>
> For example, 400 starts per second on 4 worker pods is a start limit of 400, a worker count of 4,
> and 25 pollers on each worker pod, 100 pollers in all. On a multi-cluster setup, set the same
> values on every cluster.

The YAML for the example of 400 starts per second on 4 worker pods sets the values for one
namespace, `your-namespace`, and every other namespace keeps the default values. The YAML replaces
the entries for `worker.schedulerNamespaceStartWorkflowRPS` and `worker.perNamespaceWorkerCount` in
the baseline file:

```yaml
worker.schedulerNamespaceStartWorkflowRPS:
  - value: 30
  - value: 400
    constraints:
      namespace: 'your-namespace'
worker.perNamespaceWorkerCount:
  - value: 1
  - value: 4
    constraints:
      namespace: 'your-namespace'
worker.perNamespaceWorkerOptions:
  - value:
      MaxConcurrentWorkflowTaskPollers: 25
    constraints:
      namespace: 'your-namespace'
```

**When a changed schedule dynamic config applies.** None of the schedule dynamic configs needs a
restart of a Temporal service. From v1.26.2, each worker pod uses a changed schedule dynamic config
as soon as the pod reads the changed dynamic config file
([section 1.1](#11-how-the-server-finds-and-reads-the-dynamic-config-file)). On v1.26.0 and v1.26.1, a worker
pod uses a changed `worker.schedulerNamespaceStartWorkflowRPS` up to one minute later, and a changed
`worker.perNamespaceWorkerCount` or `worker.perNamespaceWorkerOptions` up to 10 minutes later.

**How to monitor the schedule starts of each namespace.** The
**[Schedules](../observability/dashboards/server/temporal-server-readme.md#26-schedules)** row of
the [Temporal Server dashboard](../observability/dashboards/server/temporal-server-readme.md)
(v2.40.0 and later) splits every panel by namespace:

- **[Schedule Starts per Second by Namespace](../observability/dashboards/server/temporal-server-readme.md#26-schedules)** stays at about the start limit while the start
  limit delays starts.
- **[Schedule Start Delay by Namespace](../observability/dashboards/server/temporal-server-readme.md#26-schedules)** shows how late schedules start their workflows.
- **[Schedule Starts Delayed by the Start Limit](../observability/dashboards/server/temporal-server-readme.md#26-schedules)** shows starts that the start limit delayed for more
  than 5 seconds (1 second before v1.28.0).
- **[Schedule Starts Missed, Dropped or Failed](../observability/dashboards/server/temporal-server-readme.md#26-schedules)** shows schedule starts that never happened, such as
  starts that a schedule skipped because the schedule was too late.

**Namespaces that never use schedules.** The Temporal worker service runs an internal worker for
every namespace. The internal worker runs the schedules, batch operations and worker deployments of
the namespace, and keeps polling the namespace even when the namespace has no schedules, batch
operations or worker deployments.
`worker.perNamespaceWorkerCount` sets how many internal workers each namespace gets, and `0` turns
the internal worker off for a namespace.

> <a id="rec-per-namespace-worker-off"></a>**Recommendation:** for a namespace that will never use
> schedules, batch operations or worker deployments, set `worker.perNamespaceWorkerCount` to `0` for
> that namespace only. `0` removes the load that the polling of the internal worker puts on the
> cluster, as
> [The per-namespace worker and its polls](./idle-cluster-resource-utilization.md#52-the-per-namespace-worker-and-its-polls)
> in the [Idle Cluster Resource Utilization](./idle-cluster-resource-utilization.md) playbook
> explains.
> With `0`, schedules, batch operations and worker deployments stop working in that namespace.

The YAML that turns the internal worker off for one namespace, `namespace-without-schedules`,
replaces the entry for `worker.perNamespaceWorkerCount` in the baseline file:

```yaml
worker.perNamespaceWorkerCount:
  - value: 1
  - value: 0
    constraints:
      namespace: 'namespace-without-schedules'
```

**Schedules are now covered.** [Section 3.12](#312-worker-versioning) covers the limits of worker
versioning, which the baseline files set to their default values.

### 3.12 Worker versioning

**What worker versioning is.** With worker versioning, each build of your workers is a version of a
worker deployment. The server keeps a list of the versions of each worker deployment, and of the
task queues that each version polls. Worker versioning with worker deployments is on by default from
v1.28.0 ([section 4.1](#41-server-features)). v1.26 does not have worker versioning with worker
deployments, and the baseline file for v1.27 keeps worker versioning off, the default of v1.27.

> <a id="rec-worker-versioning-before-v128"></a>**Recommendation:** on v1.26 and v1.27, keep
> changing workflow code safely with the versioning APIs of your SDK, such as patching. Consider
> worker versioning in addition, once you upgrade to v1.28 or later.

**Dynamic configs for worker versioning.** Six dynamic configs limit worker versioning in each
namespace. Each baseline file keeps the default of every worker versioning dynamic config that its
server release has. `baseline-v1.26.yaml` sets none, because worker versioning with worker
deployments starts in v1.27.0:

| Dynamic config | What the dynamic config limits, for one namespace | Release where the dynamic config was added | Default | What the baseline files set |
|---|---|---|---|---|
| `matching.maxDeployments` | Worker deployments | v1.27.0 | 100 | Keeps the default |
| `matching.maxVersionsInDeployment` | Versions in one worker deployment | v1.27.0 | 100 | Keeps the default |
| `matching.maxTaskQueuesInDeployment` | Task queues in one worker deployment | v1.27.0 (also in v1.26.2 and v1.26.3, see [section 2.1](#21-why-each-minor-release-has-its-own-baseline-dynamic-config-yaml-file)) | 1,000 | Keeps the default |
| `matching.maxTaskQueuesInDeploymentVersion` | Task queues in one version | v1.27.0 | 100 | Keeps the default |
| `matching.maxVersionsInTaskQueue` | Versions on one task queue | v1.30.0 | 200 | Keeps the default |
| `frontend.globalNamespaceWorkerDeploymentReadRPS` | Calls per second that describe a worker deployment or a version, for all frontend pods together | v1.31.0 | 50 | Keeps the default |

**When a changed worker versioning dynamic config applies.** None of the worker versioning dynamic
configs needs a restart of a Temporal service. Each pod uses a changed worker versioning dynamic
config as soon as the pod reads the changed dynamic config file
([section 1.1](#11-how-the-server-finds-and-reads-the-dynamic-config-file)).

**Worker versioning dynamic configs are now covered.**
[Section 3.13](#313-workflow-size-and-count-limits) covers the limits that cap one workflow, such as
the size of its event history.

### 3.13 Workflow size and count limits

**What a workflow size or count limit is.** Most limits in [sections 3.3](#33-request-rate-limits)
to [3.12](#312-worker-versioning) cap the work of a Temporal service or of a namespace. The limits in
this section cap one workflow instead. Each
limit caps the size or the count of something in one workflow, such as the size of its event
history or the number of its activities that have not finished. Most workflow size and count limits
can be set for each namespace.

**What the server does when a workflow reaches a workflow size or count limit.** The server
refuses the call, fails the workflow task, or terminates the workflow, depending on the limit:

| Dynamic config | What the dynamic config limits, for one workflow | Default | What happens when a workflow reaches the limit |
|---|---|---|---|
| `limit.blobSize.error` | The size of one payload, such as the input of a workflow, an activity or a signal | 2 MiB | The server refuses a call with a larger payload. A larger payload in a command from the workflow terminates the workflow. |
| `limit.memoSize.error` | The size of the memo | 2 MiB | The server refuses a start call with a larger memo. A larger memo in a command from the workflow terminates the workflow. |
| `limit.historySize.error` | The size of the event history | 50 MiB | The server terminates the workflow. |
| `limit.historyCount.error` | Events in the event history | 51,200 | The server terminates the workflow. |
| `limit.mutableStateSize.error` | The size of the state that the server stores for the workflow. One value applies to all namespaces. | 8 MiB | The server terminates the workflow. |
| `limit.numPendingActivities.error`, `limit.numPendingChildExecutions.error`, `limit.numPendingSignals.error`, `limit.numPendingCancelRequests.error` | Activities, child workflows, signals sent to other workflows and cancel requests sent to other workflows that have not finished yet | 2,000 each | The workflow task that would add one more fails. |
| `history.maximumSignalsPerExecution` | Signals received by one workflow run | 10,000 | The server refuses every further signal. |
| `history.maxInFlightUpdates` | Updates that the server has received and that have not completed yet | 10 | The server refuses a new update with `RESOURCE_EXHAUSTED`. |
| `history.maxInFlightUpdatePayloads` | The size of the payloads of all updates that have not completed yet, from v1.27.0 | 20 MiB | The server refuses a new update with `RESOURCE_EXHAUSTED`. |
| `history.maxTotalUpdates` | Updates received by one workflow run | 2,000 | The server refuses a new update. |

**Warning and continue-as-new dynamic configs below the workflow size and count limits.** Five of the
workflow size and count limits also have a lower warning value. When a workflow passes a warning value,
the server only writes a warning to the server log. Three more dynamic configs set when the server
suggests to the workflow that the workflow continue as new. The eight warning and continue-as-new
dynamic configs are:

| Dynamic config | Default | What the server does when a workflow passes the value |
|---|---|---|
| `limit.blobSize.warn` | 512 KiB | Writes a warning to the server log |
| `limit.memoSize.warn` | 2 KiB | Writes a warning to the server log |
| `limit.historySize.warn` | 10 MiB | Writes a warning to the server log |
| `limit.historyCount.warn` | 10,240 events | Writes a warning to the server log |
| `limit.mutableStateSize.warn` | 1 MiB | Writes a warning to the server log |
| `limit.historySize.suggestContinueAsNew` | 4 MiB | Suggests to the workflow that the workflow continue as new |
| `limit.historyCount.suggestContinueAsNew` | 4,096 events | Suggests to the workflow that the workflow continue as new |
| `history.maxTotalUpdates.suggestContinueAsNewThreshold` | `0.9`, from v1.27.0 | Suggests continue-as-new once one workflow run has received 90% of `history.maxTotalUpdates` updates |

> <a id="rec-keep-warning-and-continue-as-new-defaults"></a>**Recommendation:** keep the default of
> all eight warning and continue-as-new dynamic configs. Each warning value is lower
> than its limit, so a warning in the server log shows that a workflow is getting close to the
> limit. Treat that warning as a sign that the workflow code needs a change, and do not raise the
> warning value to stop the warnings. Each continue-as-new value is also lower than its limit, so
> workflows are told to continue as new well before they reach the limit.

**The workflow size and count limits are the same on every release.** Each default of a workflow size and count limit,
and of a warning and continue-as-new dynamic config, is the same on every release from v1.26 to v1.32 that has the dynamic config. Like most limits in [sections 3.3](#33-request-rate-limits) to
[3.12](#312-worker-versioning), a changed value applies
without a restart of a Temporal service, at most one minute after the pods read the changed dynamic
config file ([section 1.1](#11-how-the-server-finds-and-reads-the-dynamic-config-file)).

> <a id="rec-keep-workflow-limit-defaults"></a>**Recommendation:** keep the default of every workflow
> size and count limit on a production cluster, above all the payload, event history size and event
> history count limits. A workflow that reaches one of these limits needs a change in the workflow
> code, such as smaller payloads or continue-as-new. A higher limit only lets the workflow grow
> further.

**The one workflow size and count limit that the baseline files set.** The baseline files leave
every workflow size and count limit out, except `history.maxInFlightUpdates`. The baseline files
set `history.maxInFlightUpdates` to its default of 10, so the entry to change is already in the
file. When the workers of a namespace are slow to complete updates, one workflow can reach 10
updates that have not completed yet. The server then refuses new updates to that workflow with
`RESOURCE_EXHAUSTED`.

> <a id="rec-max-in-flight-updates"></a>**Recommendation:**
>
> - **Fix the workers first.**
> - **Raise `history.maxInFlightUpdates` only for the namespace that needs the raise**, with a
>   namespace constraint ([section 1.3](#13-writing-a-dynamic-config-in-the-dynamic-config-file)).
>   Never raise `history.maxInFlightUpdates` for every namespace.
> - **Set `history.maxInFlightUpdates` back to 10 once the workers are fixed.** Keep a raise only
>   for a use case whose workflows need more than 10 updates in flight, and then no higher than 30.
>
> Temporal engineers have raised this limit for a short time in the same way, while the workers of a
> namespace were being fixed.

**Dynamic configs that set limits are now covered.**
[Section 4](#4-other-dynamic-configs-that-the-baseline-covers-for-a-production-cluster) covers the
other dynamic configs in the baseline files, starting with which server features are on.

## 4. Other dynamic configs that the baseline covers for a production cluster

Limits are the most important part of the dynamic config of a production cluster, and
[section 3](#3-dynamic-configs-that-set-limits) covers them. The baseline files also cover other
dynamic configs that a production cluster needs, such as the server features to turn on, the
dynamic configs for pod stops and starts, the cluster background work, and metric labels. [Section 4.1](#41-server-features)
starts with the server features.

### 4.1 Server features

Many APIs and server features have a dynamic config that turns the API or feature on or off. Every
baseline file sets each on/off dynamic config for an API or feature explicitly, for every cluster,
for two reasons:

- You can see at a glance which APIs and features are on and which are off.
- A server upgrade that changes a default does not change your cluster without you noticing.
  [Section 7](#7-keeping-the-baseline-right-across-upgrades) covers moving to the baseline file of a
  new server release.

Each baseline file sets the defaults of its own server release. The one exception is eager
activities. Every baseline file turns eager activities on, while the server default on v1.26 to
v1.31 is off.

| Dynamic config | What the dynamic config turns on | Default on v1.32 | Release where the default changed |
|---|---|---|---|
| `frontend.enableUpdateWorkflowExecution` | Workflow updates | `true` | No change |
| `frontend.enableUpdateWorkflowExecutionAsyncAccepted` | Workflow updates that return as soon as the workflow accepts the update | `true` | No change |
| `frontend.enableSchedules` | API calls for schedules | `true` | No change |
| `worker.enableScheduler` | The internal workers that run schedules ([section 3.11](#311-schedules)) | `true` | No change |
| `frontend.enableBatcher` | API calls for batch operations ([section 3.10](#310-batch-operations)) | `true` | No change |
| `worker.enableNamespaceBatcher` | The internal workers that run batch operations | `true` | No change |
| `activity.enableStandalone` | Standalone activities, which run without a workflow (v1.30.0 and later) | `true` | `true` from v1.32.0 |
| `system.enableDeploymentVersions` | Worker versioning with worker deployments (v1.27.0 and later) | `true` | `true` from v1.28.0 |
| `frontend.WorkerHeartbeatsEnabled` | Heartbeats that workers send to the server about themselves (v1.28.0 and later) | `true` | `true` from v1.30.0 |
| `system.enableEagerWorkflowStart` | Eager workflow start | `true` | `true` from v1.29.0 |
| `system.enableActivityEagerExecution` | Eager activities | `true` | `true` from v1.32.0 |
| `history.enableParentClosePolicy` | The parent close policy of child workflows | `true` | No change |
| `history.allowResetWithPendingChildren` | Resetting a workflow that has running child workflows (v1.27.0 and later) | `true` | No change |
| `history.enableWorkflowExecutionTimeoutTimer` | A newer way of enforcing the workflow execution timeout | `true` | `true` from v1.28.0 |
| `history.enableTransitionHistory` | Recording of each state change of a workflow | `true` | `true` from v1.30.0 |
| `matching.useNewMatcher` | The newer task matcher of the matching service, which supports task priorities (v1.28.0 and later) | `true` | `true` from v1.31.0 |
| `system.disallowQuery` | Refusing workflow queries | `false` | No change |
| `frontend.WorkerCommandsEnabled` | Commands that clients send to workers (v1.29.0 and later) | `false` | No change |
| `frontend.WorkflowPauseEnabled` | Pausing and unpausing workflows (v1.30.0 and later) | `false` | No change |
| `frontend.workflowRulesAPIsEnabled` | API calls for workflow rules (v1.28.0 and later) | `false` | No change |
| `nexusoperation.enableStandalone` | Standalone Nexus operations (v1.32.0 and later) | `false` | No change |
| `frontend.enableBatchOperationsForStandaloneActivities` | Batch cancel, terminate and delete of standalone activities (v1.32.0 and later) | `false` | No change |
| `history.enableStandaloneActivityOperatorCommands` | Reset, pause, unpause and update-options commands for standalone activities (v1.32.0 and later) | `false` | No change |
| `frontend.enableCancelWorkerPollsOnShutdown` | When an SDK worker shuts down, the server cancels the open polls of that SDK worker, so that no task goes to an SDK worker that is stopping (v1.31.0 and later) | `false` | No change |
| `matching.enableFairness` | Fair dispatch of the tasks of a task queue across the fairness keys that workflows set. Also turns on the newer task matcher (v1.29.0 and later) | `false` | No change |

**Eager activities are on in every baseline file, also on v1.26 to v1.31.** With eager activities,
the server hands a new activity straight to the worker that completed the workflow task, instead of
putting the activity on the task queue. The baseline files turn eager activities on for two
reasons:

- The SDKs ask the server for eager activities by default. An SDK stops asking only when the worker
  turns eager activities off, or sets a rate limit for the activities of the worker's task queue.
- A server with `system.enableActivityEagerExecution` set to `false` turns down the SDK's request for
  eager activities, without an error or a log message.

> <a id="rec-eager-activities"></a>**Recommendation:** keep `system.enableActivityEagerExecution` set
> to `true`, so that the server hands activities to workers eagerly whenever the SDK asks for it.

The
**[Eager Activity Dispatch](../observability/dashboards/server/task-queue-partitions-readme.md#row-4--rule-outs-is-matching-actually-the-bottleneck)**
panel of the
[Task Queue Partitions dashboard](../observability/dashboards/server/task-queue-partitions-readme.md)
shows how many activities the server hands to workers eagerly, for each task queue. The panel needs
the task queue metric labels that [section 4.4](#44-metric-labels) covers.

**Eager workflow start keeps the default of each release.** Unlike eager activities, the SDKs do not
ask for eager workflow start by default. A client asks for eager workflow start only when the client
starts a workflow with eager workflow start turned on. So each baseline file keeps the default of
`system.enableEagerWorkflowStart` for its own release, which is `false` before v1.29.0.

**How to turn a feature on or off for one namespace.** Add an entry for the namespace under the
dynamic config that is already in your baseline file. Every other namespace keeps the value of the
baseline file. For example, to allow pausing workflows only in `your-namespace` (v1.30.0 and
later):

```yaml
frontend.WorkflowPauseEnabled:
  - value: false
  - value: true
    constraints:
      namespace: 'your-namespace'
```

To go back to the value of the baseline file, remove the entry for the namespace.

**Turning batch operations off needs one more step.** With `frontend.enableBatcher` set to `false`,
the batch operations that are already running in the namespace keep running, and the namespace can
no longer list or stop them. So stop the running batch operations, or let them finish, before you set
`frontend.enableBatcher` to `false`. [Section 3.10](#rec-turn-off-batch-operations) shows the steps.

Two server feature dynamic configs cannot always be set for one namespace:

- `history.enableWorkflowExecutionTimeoutTimer` applies only to the whole cluster, on every release.
- `history.enableTransitionHistory` applies only to the whole cluster on v1.26 to v1.29. From
  v1.30.0, `history.enableTransitionHistory` can be set for one namespace.

**When a new value of a server feature dynamic config applies.** No restart of a Temporal service is
needed:

- A new value of `worker.enableScheduler` or `worker.enableNamespaceBatcher` applies within 10
  minutes.
- A new value of `matching.useNewMatcher` or `matching.enableFairness` makes the matching service
  unload each task queue partition that the new value applies to. The task queue partition loads
  again with the new value.
- The server checks every other server feature dynamic config each time the feature is used, for
  example each time a client sends a workflow update. A new value of any other server feature
  dynamic config applies from the next use of the feature, once the pod has read the changed dynamic
  config file ([section 1.1](#11-how-the-server-finds-and-reads-the-dynamic-config-file)).

**Features never to turn off.** Never set `worker.enableNamespaceBatcher` or
`history.enableParentClosePolicy` to `false`. With `false`, batch operations are accepted but never
run, and child workflows no longer follow their parent close policy. To turn batch operations off,
use `frontend.enableBatcher` instead.
[Section 5](#5-dynamic-configs-never-to-change) lists the other dynamic configs never to change.

**Which server features are on is now covered.** [Section 4.2](#42-cluster-scaling-and-restarts)
covers what the baseline files set for the moments when pods start and stop, during scaling,
restarts and server upgrades.

### 4.2 Cluster scaling and restarts

Scaling the cluster, upgrading the server and restarting pods all stop and start pods, and
workflows can be slower while pods stop and start. Temporal has dynamic configs that control what a
pod does when the pod stops or starts, so that fewer workflows are slowed down.

A pod can also stop unexpectedly, for example after a crash. A crashed pod skips its normal
shutdown, so the dynamic configs for stopping pods do not help. The dynamic configs for starting
pods still help when the crashed pod starts again.

How a stop or start of a pod affects workflows depends on the service:

- **History service.** When a history pod stops, the other history pods take over its shards
  ([section 3.4](#34-persistence-limits) explains shards). When a history pod starts, it takes some
  shards from the other history pods. Workflows on those shards can be slower for a short time. The
  **[Shard Movement](../observability/dashboards/server/temporal-server-readme.md#8-shard-movement)**
  row of the [Temporal Server dashboard](../observability/dashboards/server/temporal-server-readme.md)
  shows when shards change owner.
- **Matching service.** When a matching pod stops, the other matching pods take over its task queue
  partitions
  ([What Are Task Queue Partitions?](./change-task-queue-partitions.md#what-are-task-queue-partitions)
  in the [Changing Task Queue Partitions](./change-task-queue-partitions.md) playbook explains
  partitions). When a matching pod starts, it takes some partitions from the other matching pods.
  Workflow tasks and activity tasks on those partitions can be slower for a short time.
- **Frontend service.** A stopping frontend pod refuses new requests from SDK workers and clients, and
  cuts off requests still running after 1 second by default.

**What the baseline files set for pod stops and starts.** The baseline files set one dynamic config
for history pods and one for matching pods. The baseline files also set
`history.alignMembershipChange` to its default on purpose, and recommend one dynamic config for
frontend pods behind some load balancers:

| Dynamic config | What the dynamic config does | Default | What the baseline files set |
|---|---|---|---|
| `history.startupMembershipJoinDelay` | A starting history pod waits this long before it takes any shards | `0s` (off) | `5s` |
| `history.alignMembershipChange` (v1.27.0 and later) | When a history pod stops or starts, every history pod moves shards at the same time, at the next multiple of the dynamic config's value on the clock | `0s` (off) | `0s`, because `history.alignMembershipChange` makes workflows fail while the service-wide history persistence limits are set |
| `matching.alignMembershipChange` | When a matching pod stops or starts, every matching pod moves task queue partitions at the same time, at the next multiple of the dynamic config's value on the clock | `0s` (off) | `10s` |
| `frontend.shutdownFailHealthCheckDuration` | A stopping frontend pod keeps answering new requests this long after it reports itself unhealthy | `0s` | Keeps the default, because `10s` helps only behind a load balancer that checks the gRPC health of each frontend pod ([recommendation](#rec-frontend-fail-health-check)) |

The [History service](#history-service), [Matching service](#matching-service) and
[Frontend service](#frontend-service) parts of this subsection cover each dynamic config for pod
stops and starts, including the dynamic configs that the baseline files keep at their defaults.

#### History service

The history service has three dynamic configs for pod stops and starts.

##### 1. `history.startupMembershipJoinDelay`

- **Effect:** a starting history pod waits for `history.startupMembershipJoinDelay` before it takes
  any shards. A rolling upgrade of the history service replaces the history pods one at a time, so
  one history pod stops while another history pod starts. Without the wait, the two shard moves
  happen at the same time. With `5s`, the two shard moves happen one after the other.
- **Default:** `0s` (off).
- **Baseline files:** set `5s`, because the wait delays fewer workflows when a history pod
  starts.

##### 2. `history.alignMembershipChange`

- **Effect:** decides when the other history pods start using a history pod that starts, or stop
  using a history pod that stops.
  - **With `history.alignMembershipChange` off:** the other history pods notice the starting or
    stopping history pod one after another, within a few seconds. Until every history pod has
    noticed it, two history pods can disagree about which history pod owns a shard.
  - **With `history.alignMembershipChange` set to `10s`:** the starting or stopping history pod tells
    the other history pods to start or stop using it at the next multiple of 10 seconds on the clock
    (:00, :10, :20 and so on). All history pods move shards at that moment.
- **Default:** `0s` (off). Available in v1.27.0 and later.
- **Baseline files:** set `0s` on purpose, because the baseline files also set the service-wide
  history persistence limits of [section 3.4](#34-persistence-limits), which do not go together
  with `history.alignMembershipChange`
  ([recommendation for `history.alignMembershipChange`](#rec-history-align-off)).

> <a id="rec-history-align-off"></a>**Recommendation:** keep `history.alignMembershipChange` at `0s`
> while `history.persistenceGlobalMaxQPS` or `history.persistenceGlobalNamespaceMaxQPS` is set,
> because together they make the workflows on the shards of a restarted history pod fail for about
> 1 minute.

##### 3. `history.shutdownDrainDuration`

- **Effect:** a stopping history pod waits for `history.shutdownDrainDuration` after the other
  history pods start taking its shards, then shuts down. `history.shutdownDrainDuration` applies
  only while `history.alignMembershipChange` is off.
- **Default:** `0s`.
- **Baseline files:** keep the default, because almost all the delay of a history restart comes
  when the history pod starts again, not when the history pod stops. A longer wait at the stop does
  not help, and delays more workflows.

**The history service is now covered.** The [matching service](#matching-service) comes next.

#### Matching service

The matching service has three dynamic configs for pod stops and starts.

##### 1. `matching.alignMembershipChange`

- **Effect:** decides when the other matching pods start using a matching pod that starts, or stop
  using a matching pod that stops.
  - **With `matching.alignMembershipChange` off:** the other matching pods notice the starting or
    stopping matching pod one after another, within a few seconds. Until every matching pod has
    noticed it, two matching pods can disagree about which matching pod owns a task queue partition.
  - **With `matching.alignMembershipChange` set to `10s`:** the starting or stopping matching pod
    tells the other matching pods to start or stop using it at the next multiple of 10 seconds on
    the clock (:00, :10, :20 and so on). All matching pods move task queue partitions at that moment.
- **Default:** `0s` (off).
- **Baseline files:** set `10s`, because `matching.alignMembershipChange` shortens the longest delays
  when a matching pod stops or starts.
- **When `matching.alignMembershipChange` helps:** with planned stops and starts, such as scaling
  the matching service up or down and upgrading the server.

> <a id="rec-grace-period-above-aligned-wait"></a>**Recommendation:** keep the shutdown grace period
> of matching pods above 20 seconds. The shutdown grace period is the time your platform gives a pod
> to shut down before killing the pod.
>
> - With `matching.alignMembershipChange` at `10s`, a stopping matching pod takes about 8 to 20
>   seconds longer to shut down.
> - On Kubernetes, the shutdown grace period is `terminationGracePeriodSeconds`, 30 seconds by
>   default.
> - If the platform kills a matching pod before the matching pod has handed over its task queue
>   partitions, the benefit of `matching.alignMembershipChange` is lost. Some workflows are then
>   delayed by several seconds.

> <a id="rec-matching-align-at-most-10s"></a>**Recommendation:** keep `matching.alignMembershipChange`
> at `10s` or lower. The server never plans a move of task queue partitions 15 seconds or more ahead,
> and adds about 3 seconds for the other matching pods to learn about the move. `11s` and `12s` still
> fit within the 15 seconds, but leave little or no room. With `13s` or more, the next multiple is
> sometimes too far ahead. The stopping or starting matching pod then does not wait for the next
> multiple, as if `matching.alignMembershipChange` were off.

##### 2. `matching.shutdownDrainDuration`

- **Effect:** a stopping matching pod waits for `matching.shutdownDrainDuration`, then shuts down. If
  the wait that `matching.alignMembershipChange` adds is longer, the matching pod waits for that
  instead.
- **Default:** `0s`.
- **Baseline files:** keep the default, because a longer drain only makes each matching shutdown
  longer.

##### 3. `matching.membershipUnloadDelay`

- **Effect:** after a matching pod stops or starts, each matching pod lets go of the task queue
  partitions that another matching pod now owns. Each matching pod first waits
  `matching.membershipUnloadDelay` and checks again that the task queue partition really moved, so
  that a task queue partition does not bounce between matching pods. With `0s`, a matching pod does
  not let go of task queue partitions when another matching pod stops or starts.
- **Default:** `500ms`.
- **Baseline files:** keep the default. Both `0s` and a much longer wait, such as `5s`, delay many
  more workflows when a matching pod stops or starts.

**The matching service is now covered.** The [frontend service](#frontend-service) comes next.

#### Frontend service

The frontend service has two dynamic configs for pod stops.

##### 1. `frontend.shutdownFailHealthCheckDuration`

- **Effect:** a stopping frontend pod keeps answering new requests for
  `frontend.shutdownFailHealthCheckDuration` after it reports itself unhealthy on its gRPC health
  check. A load balancer that checks gRPC health can use that time to stop sending requests to
  the frontend pod.
- **Default:** `0s`.
- **Baseline files:** keep the default, with `10s` as a commented-out example. The
  [recommendation for `frontend.shutdownFailHealthCheckDuration`](#rec-frontend-fail-health-check)
  says when to set `10s`.
- **When `frontend.shutdownFailHealthCheckDuration` helps** depends on the load balancer in front of
  the frontend pods:
  - **Behind a load balancer that checks the gRPC health of each frontend pod.** During the wait,
    the load balancer sees the stopping frontend pod as unhealthy and moves new requests to the
    other frontend pods. The stopping frontend pod still answers the requests that reach it during
    the wait, so those requests do not fail.
  - **Behind a load balancer that splits requests between frontend pods by a fixed share.** The load
    balancer keeps sending requests to the stopping frontend pod, whatever its health. The wait
    does not help workflows, and makes each frontend stop longer.

> <a id="rec-frontend-fail-health-check"></a>**Recommendation:** if the load balancer in front of the
> frontend pods checks the gRPC health of each frontend pod, for the service
> `temporal.api.workflowservice.v1.WorkflowService`, set `frontend.shutdownFailHealthCheckDuration` to
> `10s`. Behind any other load balancer, keep the default.
>
> - Keep `frontend.shutdownFailHealthCheckDuration` longer than the time the load balancer needs to
>   mark a frontend pod unhealthy.
> - Keep the shutdown grace period of frontend pods above `frontend.shutdownFailHealthCheckDuration`
>   plus `frontend.shutdownDrainDuration`, counting a `frontend.shutdownDrainDuration` below `1s` as
>   `1s`. With `10s`, a stop of a frontend pod takes about 11 seconds, well under the Kubernetes
>   default of 30 seconds.

##### 2. `frontend.shutdownDrainDuration`

- **Effect:** a stopping frontend pod gives requests still running up to
  `frontend.shutdownDrainDuration` to finish, then cuts them off.
- **Default:** `0s`, which works as `1s`.
- **Baseline files:** keep the default, because a longer `frontend.shutdownDrainDuration` does not
  help workflows and can make each frontend stop longer.

**The frontend service is now covered.**
[When new dynamic config values for pod stops and starts apply](#when-new-dynamic-config-values-for-pod-stops-and-starts-apply)
is the last part of this subsection.

#### When new dynamic config values for pod stops and starts apply

None of the dynamic configs in this subsection needs a restart of a Temporal service. A pod uses the
value that the pod has read from the dynamic config file
([section 1.1](#11-how-the-server-finds-and-reads-the-dynamic-config-file)) at the moment the pod stops or
starts.

**Cluster scaling and restarts are now covered.** [Section 4.3](#43-cluster-background-work) covers
cluster background work, the intervals at which the server does its own periodic work.

### 4.3 Cluster background work

The server does some work on a fixed schedule, even when no workflow is running. For example, each
history shard checks for timer tasks that are due, and every pod reads the list of namespaces from
the database. A dynamic config sets how often each piece of this background work runs.
[Background work a Temporal server always runs](./idle-cluster-resource-utilization.md#background-work-a-temporal-server-always-runs)
in the [Idle Cluster Resource Utilization](./idle-cluster-resource-utilization.md) playbook explains
each piece of the background work.

**What the baseline files set for cluster background work.** Every baseline file sets each
background work dynamic config explicitly, to the default value of its own server release. The
exceptions are three matching dynamic configs that need a later patch release, which are commented
out in the baseline files for v1.26 and v1.30
([section 2.2](#22-dynamic-configs-that-need-a-later-patch-release)). When a
cluster moves to the baseline file, each background work dynamic config that was changed on that
cluster goes back to its default value.
[Section 2.1](#21-why-each-minor-release-has-its-own-baseline-dynamic-config-yaml-file) covers the
defaults that differ between server releases.

| Service | Dynamic config | What the dynamic config sets | Default on v1.32 |
|---|---|---|---|
| History | `history.timerProcessorMaxPollInterval` | How often each history shard checks its timer tasks when no new timer task arrives | `5m` |
| History | `history.archivalProcessorMaxPollInterval` | How often each history shard checks its archival tasks when no new archival task arrives | `5m` |
| History | `history.transferProcessorMaxPollInterval` | How often each history shard checks its transfer tasks when no new transfer task arrives | `1m` |
| History | `history.visibilityProcessorMaxPollInterval` | How often each history shard checks its visibility tasks when no new visibility task arrives | `1m` |
| History | `history.outboundProcessorMaxPollInterval` | How often each history shard checks its outbound tasks when no new outbound task arrives | `1m` |
| History | `history.shardUpdateMinInterval` | The usual time between two writes of the state of each history shard to the database | `5m` |
| History | `history.timerProcessorUpdateAckInterval` | How often each history shard records which timer tasks are done, and deletes them | `30s` |
| History | `history.transferProcessorUpdateAckInterval` | How often each history shard records which transfer tasks are done, and deletes them | `30s` |
| History | `history.visibilityProcessorUpdateAckInterval` | How often each history shard records which visibility tasks are done, and deletes them | `30s` |
| History | `history.archivalProcessorUpdateAckInterval` | How often each history shard records which archival tasks are done, and deletes them | `30s` |
| History | `history.outboundProcessorUpdateAckInterval` | How often each history shard records which outbound tasks are done, and deletes them | `30s` |
| Matching | `matching.getUserDataRefresh` (v1.26.2 and later) | How often the matching service reads the settings of each task queue | `5m` |
| Matching | `matching.updateAckInterval` | How often each loaded task queue partition writes its state to the database | `1m`, and `5m` for the task queue of the per-namespace worker. Every baseline file sets `1m` with no task queue named, which leaves the `5m` in place |
| Matching | `matching.nexusEndpointsRefreshInterval` (v1.26.2 and later) | How often one matching pod reads the list of Nexus endpoints from the database | `10s` |
| Matching | `matching.backlogMetricsEmitInterval` (v1.30.2 and later) | How often the matching service reports the backlog of each task queue partition to metrics | `1m` |
| Every service | `system.namespaceCacheRefreshInterval` | How often every pod reads the list of namespaces from the database | `2s` |
| Every service | `system.clusterMetadataRefreshInterval` | How often every pod reads the cluster metadata from the database, such as the addresses of other clusters | `1m` |

> <a id="rec-background-never-lower"></a>**Recommendation:** never lower the background work dynamic
> configs. A shorter interval makes every history shard, task queue partition or pod do its
> background work more often, all the time, even with no workflow running.
> [Settings for how often each shard reads and writes](./idle-cluster-resource-utilization.md#44-settings-for-how-often-each-shard-reads-and-writes),
> in the [Idle Cluster Resource Utilization](./idle-cluster-resource-utilization.md) playbook, shows how many database calls a shorter interval adds. The
> **[Resting Load](../observability/dashboards/server/temporal-server-readme.md#24-resting-load-idle-baseline)**
> row of the [Temporal Server dashboard](../observability/dashboards/server/temporal-server-readme.md)
> shows the database calls of a cluster with no workflow running.

> <a id="rec-background-never-zero"></a>**Recommendation:** never set the background work dynamic
> configs to `0`. A `0` does not turn the background work off. A `0` makes the background work run
> far more often, or without any pause. With `system.clusterMetadataRefreshInterval` at `0`, no pod
> of the cluster can start.
>
> The [Idle Cluster Resource Utilization](./idle-cluster-resource-utilization.md) playbook lists what
> `0` does for each dynamic config, in three sections:
>
> - [Settings for service instance and cluster-wide database calls at rest](./idle-cluster-resource-utilization.md#33-settings-for-service-instance-and-cluster-wide-database-calls-at-rest)
> - [Settings for how often each shard reads and writes](./idle-cluster-resource-utilization.md#44-settings-for-how-often-each-shard-reads-and-writes)
> - [Settings for the per-namespace work](./idle-cluster-resource-utilization.md#57-settings-for-the-per-namespace-work)
>
> For `matching.backlogMetricsEmitInterval`,
> [Backlog panels update about once a minute](./change-task-queue-partitions.md#backlog-panels-update-about-once-a-minute)
> in the [Changing Task Queue Partitions](./change-task-queue-partitions.md) playbook explains what
> `0` does.

**When raising a background work dynamic config helps.** On a cluster with many namespaces, a
higher `system.namespaceCacheRefreshInterval` means fewer reads of the namespace list, but a change
to a namespace takes longer to reach every pod.
[Settings for the per-namespace work](./idle-cluster-resource-utilization.md#57-settings-for-the-per-namespace-work),
in the [Idle Cluster Resource Utilization](./idle-cluster-resource-utilization.md) playbook, covers `system.namespaceCacheRefreshInterval` together with the
other dynamic configs for per-namespace work.

**When new values of the background work dynamic configs apply.** No restart of a Temporal service
is needed, except for `system.clusterMetadataRefreshInterval`. A pod reads
`system.clusterMetadataRefreshInterval` only when the pod starts, so a new value applies only after
a restart of every pod. Every other dynamic config in this subsection applies from the next time the
background work runs, once the pod has read the changed dynamic config file
([section 1.1](#11-how-the-server-finds-and-reads-the-dynamic-config-file)).

**Cluster background work is now covered.** [Section 4.4](#44-metric-labels) covers the metric labels
that the baseline files turn off, and what the dashboards show without them.

### 4.4 Metric labels

By default, the server reports some metrics separately for each task queue, using metric labels:

- The matching service labels metrics such as the task queue backlog with the task queue name, the
  task queue partition and the worker version.
- The history service labels metrics such as the activity ScheduleToStart latency with the task
  queue name.

Every task queue name, partition and worker version adds its own metric series to the monitoring
stack, such as Prometheus. The number of separate metric series is the cardinality of the metrics.
[Metric series each namespace adds](./idle-cluster-resource-utilization.md#55-metric-series-each-namespace-adds)
in the [Idle Cluster Resource Utilization](./idle-cluster-resource-utilization.md) playbook shows
how many metric series each namespace adds.

**What the baseline files set for metric labels.** Every baseline file turns off three metric
labels. With a metric label off, the server reports one shared value in that metric label for every
task queue, instead of the real value:

| Dynamic config | Metric label | Default | Baseline files | Value with the metric label off |
|---|---|---|---|---|
| `metrics.breakdownByTaskQueue` | Task queue name | `true` | `false` | `__omitted__` |
| `metrics.breakdownByPartition` | Task queue partition | `true` | `false` | `__normal__` (sticky task queues always show `__sticky__`) |
| `metrics.breakdownByBuildID` | Worker version | `true` | `false` | `__versioned__` (tasks with no worker version always show `__unversioned__`) |

**What happens to backlog metrics with the metric labels off.** The matching service stops
reporting some or all backlog metrics, such as `approximate_backlog_count`, depending on which
metric label is off:

- With `metrics.breakdownByTaskQueue` or `metrics.breakdownByPartition` off, the matching service
  reports no backlog for any task queue. The
  **[Approximate Task Backlog](../observability/dashboards/server/temporal-server-readme.md#14-sdk-workers-info)**
  panel of the [Temporal Server dashboard](../observability/dashboards/server/temporal-server-readme.md)
  and every panel of the
  [Task Queue Partitions dashboard](../observability/dashboards/server/task-queue-partitions-readme.md)
  are empty.
- With `metrics.breakdownByBuildID` off, the matching service reports no backlog for each worker
  version. The backlog of tasks with no worker version is still reported.

**Why the baseline files turn the metric labels off.** With the metric labels off for the whole
cluster, a task queue whose metrics nobody reads adds no metric series of its own. The baseline
files follow the recommendation in
[Metric series each namespace adds](./idle-cluster-resource-utilization.md#55-metric-series-each-namespace-adds)
in the [Idle Cluster Resource Utilization](./idle-cluster-resource-utilization.md) playbook, which
is to turn the metric labels off for the whole cluster and back on only where their metrics are
read.

> <a id="rec-metric-labels-where-watched"></a>**Recommendation:** turn
> `metrics.breakdownByTaskQueue` and `metrics.breakdownByPartition` on together for each namespace
> or task queue whose backlog you watch. For a namespace that uses worker versioning
> ([section 3.12](#312-worker-versioning)), turn `metrics.breakdownByBuildID` on as well. For
> example, to turn all three metric labels on for `your-namespace`, a namespace that uses worker
> versioning, replace their entries in the baseline file with:
>
> ```yaml
> metrics.breakdownByTaskQueue:
>   - value: false
>   - value: true
>     constraints:
>       namespace: 'your-namespace'
> metrics.breakdownByPartition:
>   - value: false
>   - value: true
>     constraints:
>       namespace: 'your-namespace'
> metrics.breakdownByBuildID:
>   - value: false
>   - value: true
>     constraints:
>       namespace: 'your-namespace'
> ```

**What the dashboards show with the metric labels on.** This knowledge base ships Grafana
dashboards for the Temporal server, listed in the
[Temporal Server Dashboards readme](../observability/dashboards/server/README.md). The dashboards
need no change when you turn the metric labels on. With the task queue name and partition labels
on, the dashboards show the backlog of the task queues where those metric labels are on:

- The
  **[Approximate Task Backlog](../observability/dashboards/server/temporal-server-readme.md#14-sdk-workers-info)**
  panel of the [Temporal Server dashboard](../observability/dashboards/server/temporal-server-readme.md)
  shows the total backlog of each namespace, counting only the task queues where the metric labels
  are on.
- The [Task Queue Partitions dashboard](../observability/dashboards/server/task-queue-partitions-readme.md)
  shows the backlog of each task queue and each partition.

[Using the Dashboard with This Playbook](./change-task-queue-partitions.md#using-the-dashboard-with-this-playbook)
in the [Changing Task Queue Partitions](./change-task-queue-partitions.md) playbook shows how to
turn the task queue name and partition labels on for one task queue.

**When a change to the metric labels takes effect.** A change to any of the three metric label
dynamic configs needs a rolling restart of the matching service, one pod at a time.
[Matching service](#matching-service) in [section 4.2](#42-cluster-scaling-and-restarts) covers
the dynamic configs for that rolling restart. Until each matching pod has restarted, the
**[Approximate Task Backlog](../observability/dashboards/server/temporal-server-readme.md#14-sdk-workers-info)**
panel of the [Temporal Server dashboard](../observability/dashboards/server/temporal-server-readme.md)
and the
[Task Queue Partitions dashboard](../observability/dashboards/server/task-queue-partitions-readme.md)
show:

- After the metric labels are turned off, a flat line at the last backlog value, which no longer
  changes.
- After the metric labels are turned on, the backlog under `__omitted__` and `__normal__` instead
  of the task queue name and partition, in one line shared by the task queues on the same matching
  pod.

The history service uses a new value of `metrics.breakdownByTaskQueue` without any restart, as
soon as each history pod reads the changed dynamic config file
([section 1.1](#11-how-the-server-finds-and-reads-the-dynamic-config-file)). A running cluster that starts
using a baseline file also needs the rolling restart of the matching service, because the baseline
files turn all three metric labels off.

**Metric labels are now covered.** [Section 4.5](#45-task-queue-partitions-in-the-matching-service)
covers task queue partitions in the matching service.

### 4.5 Task queue partitions in the matching service

The matching service splits each task queue into parts called partitions. Each partition holds its
own share of the task queue's tasks, and the matching service can place the partitions of one task
queue on different matching pods. A busy task queue is then not limited to what one matching pod
can handle. A task queue that your workflows and activities use has 4 partitions by default.
[What Are Task Queue Partitions?](./change-task-queue-partitions.md#what-are-task-queue-partitions)
in the [Changing Task Queue Partitions](./change-task-queue-partitions.md) playbook explains
partitions in more detail.

**What the baseline files set for task queue partitions.** Every baseline file keeps the default of
4 partitions for every task queue. Each partition adds load on the matching pods, so only a task
queue that needs more or fewer partitions should get a different number. Every baseline file has a
commented-out example that changes the number of partitions of one task queue. From v1.32.0, the
baseline file also has a commented-out example that lets the matching service choose the number of
partitions of one task queue by itself.

**Changing the number of partitions of one task queue.** Two dynamic configs set the number of
partitions. `matching.numTaskqueueReadPartitions` sets how many partitions SDK workers poll, and
`matching.numTaskqueueWritePartitions` sets how many partitions new tasks go to. Set both for one
task queue with the `namespace` and `taskQueueName` constraints. Add the `taskType` constraint to
change only the workflow task queue or only the activity task queue of that name. A new value
applies without a restart of any service.

**How many partitions a task queue needs.**
[Defaults and Sizing](./change-task-queue-partitions.md#defaults-and-sizing) in the
[Changing Task Queue Partitions](./change-task-queue-partitions.md) playbook plans for about 500
tasks per second on each partition. For example, a task queue that gets 3,000 tasks per second
needs about 6 partitions.

> <a id="rec-change-partitions-in-order"></a>**Recommendation:** keep the write count at or below
> the read count at every moment of a change:
>
> - To raise the number of partitions, raise the read count first. Wait at least one
>   `dynamicConfigClient.pollInterval`
>   ([section 1.1](#11-how-the-server-finds-and-reads-the-dynamic-config-file)), then raise the write count.
> - To lower the number of partitions, lower the write count first. Wait until the removed
>   partitions are empty, then lower the read count.
>
> [The Rule for Changing Partition Counts](./change-task-queue-partitions.md#the-rule-for-changing-partition-counts)
> explains why the order matters.
> [How to Increase Partitions](./change-task-queue-partitions.md#how-to-increase-partitions) and
> [How to Decrease Partitions](./change-task-queue-partitions.md#how-to-decrease-partitions) give
> the steps.

**Letting the matching service choose the number of partitions (v1.32.0 and later).** From v1.32.0,
the matching service can choose the number of partitions of a task queue by itself, from how many
tasks the task queue gets each second. The part of the matching service that does this is the
partition scaler:

- The partition scaler is off by default. `matching.partitionScaler` turns the partition scaler on
  for one namespace, task queue or task type.
- While the partition scaler manages a task queue, the matching service does not use the read and
  write counts for that task queue. The matching service changes the number of partitions in the
  safe order by itself.

> <a id="rec-partition-scaler-settings"></a>**Recommendation:** when you turn the partition scaler
> on for a task queue:
>
> - **Write every field of `matching.partitionScaler` in one entry.** A field left out is 0, not a
>   default. An invalid field, such as a `Window` under 100 milliseconds or a `TargetRate` under 1,
>   makes the server ignore the whole entry, and the partition scaler stays off for that task
>   queue.
> - **Leave `BacklogCap` at 0.**
>   [Routing by Backlog with `BacklogCap`](./change-task-queue-partitions.md#routing-by-backlog-with-backlogcap)
>   explains why `BacklogCap` can make tasks wait while SDK workers sit idle.
>
> [Turning On the Partition Scaler](./change-task-queue-partitions.md#turning-on-the-partition-scaler)
> in the [Changing Task Queue Partitions](./change-task-queue-partitions.md) playbook shows an
> example for one task queue.
> [Turning the Partition Scaler Off](./change-task-queue-partitions.md#turning-the-partition-scaler-off)
> explains how to turn the partition scaler off without leaving tasks behind.

**Watching a change of partitions on the dashboards.** The baseline files turn off the task queue
name and partition metric labels. With those two metric labels off, the
[Task Queue Partitions dashboard](../observability/dashboards/server/task-queue-partitions-readme.md)
is empty. Before changing the number of partitions of a task queue, turn both metric labels back on
for that task queue, and do the rolling restart of the matching service that
[section 4.4](#44-metric-labels) describes.

**Task queue partitions are now covered.**
[Section 4.6](#46-namespace-deletion-protection) covers a dynamic config that stops a production
namespace from being deleted by mistake.

### 4.6 Namespace deletion protection

One API call, `DeleteNamespace`, deletes a namespace and terminates every running workflow in the
namespace. A namespace deletion cannot be paused or undone once it has started. From v1.27.0,
`worker.protectedNamespaces` lists the namespace names that the server refuses to delete. A
`DeleteNamespace` request for a name on the list fails with the error
`namespace <name> is protected from deletion`, and nothing in the namespace changes.
The [Namespace Deletion — System Workflow](./namespace-deletion.md) playbook explains how a
namespace deletion runs.

**What the baseline files set for namespace deletion protection.** The list of protected namespaces
is empty by default. The baseline files keep the list empty, because the namespace names are
different on every cluster. From v1.27.0, each baseline file has a commented-out example that
protects one namespace.

> <a id="rec-protect-production-namespaces"></a>**Recommendation:** put every production namespace
> in `worker.protectedNamespaces`:
>
> - **Write each name exactly as the namespace is registered.** The server matches whole names
>   only, with no patterns and no namespace IDs.
> - **On a multi-cluster setup, put the list in the dynamic config of every cluster.** A namespace
>   deletion runs on the cluster that received the `DeleteNamespace` request, and that cluster
>   checks only its own list.
> - **To delete a protected namespace on purpose, take its name off the list first.** A new value
>   applies without a restart of any service.
>
> [Protected namespaces are the one check an operator sets up in advance](./namespace-deletion.md#protected-namespaces-are-the-one-check-an-operator-sets-up-in-advance),
> in the [Namespace Deletion — System Workflow](./namespace-deletion.md) playbook, explains what
> the list does and does not cover.

**Namespace deletion protection is now covered.**
[Section 4.7](#47-multi-cluster-replication) covers the dynamic configs for clusters that replicate
namespaces to each other.

### 4.7 Multi-cluster replication

Temporal clusters can replicate namespaces to each other. Each replicated namespace is active on one
cluster and standby on the other clusters, and a handover moves the active side to another cluster.
Some dynamic configs change how replication works, and some have to be the same on every cluster.
The baseline files carry the multi-cluster dynamic configs commented out, because a single cluster
does not need them.
[Dynamic config](./namespace-failover-graceful-handover.md#dynamic-config) in the
[Namespace Failover — Graceful Handover](./namespace-failover-graceful-handover.md) playbook lists
the dynamic configs to set before the first handover.

**What the baseline files set for multi-cluster replication.** The commented-out multi-cluster
dynamic configs differ by server release:

| Dynamic config | What the dynamic config does | Default | Baseline files |
|---|---|---|---|
| `history.EnableReplicationTaskTieredProcessing` | Caps how fast each replication stream sends, and lets the standby cluster pause the active cluster when the standby cluster falls behind | `false` | `true`, in every file |
| `system.enableNamespaceHandoverWait` | During a handover, makes requests for the namespace wait instead of failing with an `Unavailable` error | `false` | `true`, in the v1.28 to v1.31 files. The dynamic config does not exist before v1.28.0. From v1.32.0 the server always waits, and the dynamic config is gone. |
| `history.enableDeleteWorkflowExecutionReplication` | Sends workflow deletions made on the active cluster to the other clusters | `false` | `true`, in the v1.31 file. The dynamic config exists only in v1.31. From v1.32.0 the server always sends workflow deletions, and the dynamic config is gone. |

**Why the baseline files set `history.EnableReplicationTaskTieredProcessing` to `true`.** With
`true`, the way replication behaves when the standby cluster falls behind is known:

- Each replication stream sends at most `history.ReplicationStreamSenderHighPriorityQPS` tasks per
  second, 100 by default. `history.ReplicationStreamSenderHighPriorityQPS` can be raised.
- When the standby cluster falls behind, the standby cluster pauses the active cluster until the
  standby cluster catches up.

With `false`, replication has no send limit and no pause.

> <a id="rec-multi-cluster-same-values"></a>**Recommendation:** give every cluster that replicates a
> namespace the same values for these dynamic configs:
>
> - **`history.EnableReplicationTaskTieredProcessing`.** A different value on two clusters makes
>   the replication stream between the two clusters restart over and over. A new value applies
>   without a restart of any service.
> - **The schedule start limit and the per-namespace worker settings**, from the
>   [Recommendation for the schedule start limit](#rec-schedule-start-limit).
> - **`worker.protectedNamespaces`**, from the
>   [Recommendation for protecting production namespaces](#rec-protect-production-namespaces).
> - **The history task processing limits** ([section 3.5](#35-history-task-processing-limits)),
>   sized on every cluster for the load that cluster would carry if its standby namespaces became
>   active.
>   [If you run more than one cluster](./history-task-processing-tuning.md#63-if-you-run-more-than-one-cluster)
>   in the
>   [History Task Processing — Tuning and Troubleshooting](./history-task-processing-tuning.md)
>   playbook explains why.

> <a id="rec-multi-cluster-keep-defaults"></a>**Recommendation:** on a multi-cluster setup, keep
> these defaults:
>
> - **Keep `system.enableNamespaceNotActiveAutoForwarding` at its default, `true`, on every
>   cluster.** With `false` for a namespace, a cluster sends no request for that namespace on to
>   the active cluster.
> - **Keep `history.standbyTaskMissingEventsDiscardDelay` at its default of 15 minutes, or higher,
>   on the standby cluster.** A lower value makes workflows more likely to get stuck after a
>   handover.
> - **For a namespace that was a local namespace before it was made global, keep
>   `frontend.keepAliveMaxConnectionAge` at its default of 5 minutes, or lower.** From v1.30.0,
>   also keep `history.ReplicationExecutableTaskErrorRetryMaxAttempts` (default 80) and
>   `history.ReplicationExecutableTaskErrorRetryExpiration` (default 10 minutes) at their defaults
>   or higher. A longer keep-alive or fewer retries makes it more likely that, after a handover,
>   the old active cluster cannot apply some replication updates for the workflows started before
>   the namespace was made global.
>
> [Recommendations](./namespace-failover-graceful-handover.md#recommendations) and
> [Replication errors on the old active cluster after the flip](./namespace-failover-graceful-handover.md#replication-errors-on-the-old-active-cluster-after-the-flip)
> in the [Namespace Failover — Graceful Handover](./namespace-failover-graceful-handover.md)
> playbook explain each default.

**Multi-cluster replication is now covered.** [Section 4.8](#48-dual-visibility) covers the
dynamic configs for a cluster with a secondary visibility store.

### 4.8 Dual visibility

A cluster can have a secondary visibility store next to its primary visibility store. The static
config names the secondary visibility store in `persistence.secondaryVisibilityStore`, and both
visibility stores must be the same type, SQL or Elasticsearch. With dual visibility on, the server
writes the visibility records of every workflow to both visibility stores. The main use of dual
visibility is moving a running cluster to another visibility store without downtime. The
[Dual Visibility Operations](./dual-visibility.md) playbook explains how dual visibility works.

**What the baseline files set for dual visibility.** Three dynamic configs decide which visibility
store receives the visibility records, and which visibility store answers visibility queries. The
baseline files keep all three at their defaults, so a secondary visibility store receives nothing:

| Dynamic config | What the dynamic config decides | Default |
|---|---|---|
| `system.secondaryVisibilityWritingMode` | Which visibility stores receive visibility records, for the whole cluster. `"off"` writes to the primary only, `"dual"` writes to the primary and the secondary, and `"on"` writes to the secondary only. | `"off"` |
| `system.enableReadFromSecondaryVisibility` | With `true`, the secondary visibility store answers visibility queries instead of the primary, for every namespace or for one namespace | `false` |
| `system.visibilityEnableShadowReadMode` | With `true`, each visibility query also goes to the visibility store that does not answer it, and the server discards that second answer | `false` |

Every baseline file has a commented-out example that sets `system.secondaryVisibilityWritingMode`
to `"dual"`. `system.enableReadFromSecondaryVisibility` and `system.visibilityEnableShadowReadMode`
are steps of a move to another visibility store, not standing values.
[Migration order](./dual-visibility.md#76-migration-order) in the
[Dual Visibility Operations](./dual-visibility.md) playbook gives the steps.

> <a id="rec-visibility-write-mode"></a>**Recommendation:** when you set
> `system.secondaryVisibilityWritingMode`:
>
> - **Use `"dual"` to write to both visibility stores.** `"on"` stops every write to the primary
>   visibility store. The visibility records of the time when `"on"` is set are missing from the
>   primary visibility store, and nothing writes them later.
> - **Write the value exactly as `"off"`, `"on"` or `"dual"`.** Any other value stops every
>   visibility write. On v1.32.x and earlier, the server loads a wrong value without a warning
>   ([section 1.5](#15-how-the-server-handles-errors-in-the-dynamic-config-file)).
> - **Never add a namespace constraint.** The server ignores an entry with a namespace constraint.
>   Without an entry that has no constraints, `system.secondaryVisibilityWritingMode` falls back to
>   `"off"`, and every write to the secondary visibility store stops.
>
> [Write mode](./dual-visibility.md#72-write-mode) in the
> [Dual Visibility Operations](./dual-visibility.md) playbook explains the three write mode values.

**Dual visibility is now covered.** [Section 4.9](#49-troubleshooting) covers the dynamic configs
to change for a short time while troubleshooting a problem, and to put back afterwards.

### 4.9 Troubleshooting

Some dynamic configs help while you troubleshoot one problem, such as an archival backend outage
or a stalled namespace deletion. Each of these dynamic configs is changed for that one problem
only. The baseline files carry these dynamic configs commented out, each with the problem the
dynamic config is for and the default to put back. A playbook, or a recommendation in this playbook, explains when to change the dynamic
config for each problem.

**The dynamic configs for troubleshooting, by problem.** Each row names one problem, the dynamic
config to change, and the default to put back:

| Problem | Dynamic config | Change | Default to put back | Playbook |
|---|---|---|---|---|
| An archival backend outage that lasts | `history.archivalProcessorMaxPollRPS` and `history.archivalProcessorSchedulerWorkerCount` | `1` and `0`, which pause archival | `20` and `512` | [Archival Backend Outage — Detection & Recovery, section 5](./detecting-recovering-archival-outage.md#5-recommended-action--pause-archival) |
| A visibility store that fails writes for more than about an hour | `history.TaskDLQUnexpectedErrorAttempts` | `500`, about 20 hours of retries | `70` | [Dual Visibility Operations, section 3.5](./dual-visibility.md#35-buying-more-time) |
| A hot shard that has fallen far behind | `history.emitShardLagLog` | `true`, which makes the history service log the shards that are far behind | `false` | [Hot Shard — Detection & Remediation, step 5](./hot-shard-detection-remediation.md#step-5--get-the-exact-shard-if-you-need-it) |
| Task cleanup that has stalled in one namespace | `history.timerProcessorSchedulerActiveRoundRobinWeights` | `preemptable: 5` for that namespace only | `high: 10`, `low: 9`, `preemptable: 1` | [History Task Table Growth — Stuck Queue Cleanup, section 5.4](./history-task-table-growth.md#54-whether-to-change-the-priority-weights) |
| A namespace deletion that makes no progress | `frontend.deleteNamespaceDeleteActivityRPS` | Lower, in steps | `100` | [History Task Table Growth — Stuck Queue Cleanup, section 6.4](./history-task-table-growth.md#64-what-to-do-instead) |
| A standby cluster that catches up too slowly, with `history.EnableReplicationTaskTieredProcessing` on | `history.ReplicationStreamSenderHighPriorityQPS` | Higher, in steps | `100` | [Namespace Failover — Graceful Handover, section 1.2](./namespace-failover-graceful-handover.md#12-is-the-replication-stream-between-clusters-healthy) |
| Failed API calls in one namespace that need investigating | `system.logAllReqErrors` | `true` for that namespace only | `false` | [Recommendation for logging failed API calls](#rec-log-all-req-errors) |

> <a id="rec-troubleshooting-dynamic-configs"></a>**Recommendation:** for each dynamic config in the
> troubleshooting table:
>
> - **Change the dynamic config only for the problem in its row**, and put the default back once
>   the problem is fixed.
> - **Change the value in steps where the table says so**, and watch the dashboard panels that the
>   playbook in its row names.
> - **Expect `history.timerProcessorSchedulerActiveRoundRobinWeights` to apply late to a busy
>   namespace.** The history service gives a namespace its weights when the first task of the
>   namespace arrives, and keeps those weights while more tasks keep arriving. A new value applies
>   after a rolling restart of the history service, after any change to the namespace, such as the
>   start of a namespace deletion, or after the namespace's tasks of that kind stop for an hour.

**Dynamic configs for troubleshooting are now covered.**
[Section 5](#5-dynamic-configs-never-to-change) covers the dynamic configs that a production
cluster keeps at their defaults.

## 5. Dynamic configs never to change

Some dynamic configs do harm when they are set to one particular value, such as `0` or `false`.
Other dynamic configs are best left at their defaults on every production cluster. The harm is one
of three kinds:

- **A Temporal service cannot start, or crashes.** With `system.clusterMetadataRefreshInterval` at
  `0`, no pod of the cluster can start. From v1.31.0, with `matching.updateAckInterval` at `0` and
  `matching.enableFairness` on, the matching service crashes.
- **A feature stops working, or a protection turns off,** while the cluster keeps running, often
  with no error.
- **The cluster does far more work,** such as calling the persistence store again and again with no
  pause.

**When a new value of a dynamic config in this section takes effect.** The **When a new value takes
effect** column of each table below uses these answers, some with a short note:

- **Live:** the new value applies while the pods run, within about a minute after the pods read the
  changed dynamic config file. Most dynamic configs in this section are live.
- **At the next pod start:** a wrong value does nothing at first. The harm comes when the pods
  restart, for example during a deploy.
- **At the next shard load:** the new value applies to each history shard that the history service
  loads after the change, for example after a history pod restarts.

The two tables below list the dynamic configs that this playbook and the other
[playbooks in this repository](./README.md) warn about. Each row of the two tables says what never to
do, what happens, when a new value takes effect, and where a playbook explains why. Leaving a dynamic config
out of the two tables does not make that dynamic config safe to change.

To check a dynamic config file against the two tables of this section, run the
[validate-unsafe-dynamic-config tool](../dynamic-config/validate-unsafe-dynamic-config/README.md)
([section 1.6](#16-checking-for-errors-before-the-server-loads-the-dynamic-config-file)).

**Dynamic configs never to change that this playbook covers.**

| Dynamic config | What never to do | What happens | When a new value takes effect | Where a playbook explains why |
|---|---|---|---|---|
| `worker.enableNamespaceBatcher` | Set to `false` | Batch operations are accepted but never run | Live, within 10 minutes | [Section 4.1](#41-server-features) |
| `history.enableParentClosePolicy` | Set to `false` | Child workflows no longer follow their parent close policy | Live | [Section 4.1](#41-server-features) |
| `history.workflowIdReuseMinimalInterval` | Set to `0` | A workflow that continues-as-new or retries in a loop starts new runs with no pause | Live | [Section 3.9](#rec-workflow-id-reuse-interval) |
| A per-pod persistence limit, such as `history.persistenceMaxQPS` | Set to `0` | A running pod refuses every persistence operation. A pod that starts with `0` has no persistence limit at all. Neither happens while the service-wide limit, such as `history.persistenceGlobalMaxQPS`, is set | Live for a running pod, and again at the next pod start | [Section 3.4](#rec-persistence-limits) |
| A per-namespace limit, such as `frontend.namespaceRPS` | Set to the same value as its shared limit, such as `frontend.rps` | The per-namespace limit protects no namespace, because one namespace can still use the whole shared limit | Live | [Section 3.2](#rec-per-namespace-limits) |
| `history.archivalBackendMaxRPS` | Set to `0`, or below `2` while history archival and visibility archival are both on | The history service refuses every archive request, and archival stops completely | Live | [Section 3.8](#rec-archival-limit) |
| The background work dynamic configs, such as `system.clusterMetadataRefreshInterval` | Set to `0` | The background work runs far more often, or without any pause. With `system.clusterMetadataRefreshInterval` at `0`, no pod of the cluster can start | Live, except `system.clusterMetadataRefreshInterval`, which applies at the next pod start | [Section 4.3](#rec-background-never-zero) |
| The `BacklogCap` field of `matching.partitionScaler` | Set above `0` | Tasks can wait while SDK workers sit idle | Live | [Section 4.5](#rec-partition-scaler-settings) |
| The workflow size and count limits, such as `limit.blobSize.error`, and their warning and continue-as-new values, except `history.maxInFlightUpdates` | Change from the default | A higher limit only lets a workflow grow further. The workflow code needs a fix instead | Live | [Section 3.13](#rec-keep-workflow-limit-defaults) |
| `history.maxInFlightUpdates` | Raise for every namespace. Leave above `10` after the workers of the namespace are fixed, unless a use case needs more updates in flight, and then never above `30` | More updates of one workflow wait for slow workers. The workers need a fix instead | Live | [Section 3.13](#rec-max-in-flight-updates) |
| `system.enableNamespaceNotActiveAutoForwarding`, `history.standbyTaskMissingEventsDiscardDelay`, `history.ReplicationExecutableTaskErrorRetryMaxAttempts`, `history.ReplicationExecutableTaskErrorRetryExpiration` | Lower from the default on a multi-cluster setup, or set `system.enableNamespaceNotActiveAutoForwarding` to `false` | Requests stop reaching the active cluster, or workflows become more likely to get stuck after a handover | Live | [Section 4.7](#rec-multi-cluster-keep-defaults) |
| `history.alignMembershipChange` (v1.27.0 and later) | Set above `0s`, which turns it on, while `history.persistenceGlobalMaxQPS` or `history.persistenceGlobalNamespaceMaxQPS` is set | Each time a history pod restarts, the workflows on its shards fail for about a minute | Live. The failures start at the next history pod restart | [Section 4.2](#rec-history-align-off) |
| `system.secondaryVisibilityWritingMode` | Set to anything other than exactly `"off"`, `"on"` or `"dual"` | Every visibility write fails | Live | [Section 4.8](#rec-visibility-write-mode) |

**Dynamic configs never to change that other playbooks cover.**

| Dynamic config | What never to do | What happens | When a new value takes effect | Where a playbook explains why |
|---|---|---|---|---|
| `history.TaskDLQEnabled` | Set to `false` | A history task that keeps failing is retried with no end. A history task that fails with an error the server cannot recover from is dropped, with only a line in the server log | Live | [Visibility and Archival Tasks in the DLQ, section 2](./visibility-archival-tasks-dlq.md#2-how-visibility-and-archival-tasks-reach-the-dlq) |
| `history.visibilityProcessorEnableCloseWorkflowCleanup` | Set to `true` | When a workflow closes, the server removes the workflow's memo and search attributes from the primary persistence store. Turning the dynamic config off again does not bring them back | Live | [Visibility and Archival Tasks in the DLQ, section 6](./visibility-archival-tasks-dlq.md#6-close-workflow-cleanup-turned-on) |
| `admin.matchingNamespaceToPartitionDispatchRate`, `admin.matchingNamespaceTaskqueueToPartitionDispatchRate` | Set to `0` | SDK workers stop receiving tasks from every task queue that the dynamic config covers | Live | [Changing Task Queue Partitions](./change-task-queue-partitions.md#where-a-task-queues-dispatch-rate-limit-comes-from) |
| `matching.updateAckInterval` | Set to `0` | Every loaded task queue partition reads or writes its task queue record with no pause. From v1.31.0, with `matching.enableFairness` on, the matching service crashes | Live. The crash comes when a matching pod next loads a task queue partition with `matching.enableFairness` on | [Idle Cluster Resource Utilization, section 3.3](./idle-cluster-resource-utilization.md#33-settings-for-service-instance-and-cluster-wide-database-calls-at-rest) |
| `system.persistenceHealthSignalMetricsEnabled`, `system.persistenceHealthSignalAggregationEnabled` | Set to `false` | Adaptive backoff can never slow down history persistence operations, and the persistence checks of the history deep health check always pass | At the next pod start | [History Persistence QPS Limits, section 7.3](./history-persistence-qps-limits.md#73-adaptive-backoff) |
| `history.taskSchedulerRateLimiterStartupDelay` | Change from the default `5s` | The history task scheduler limits apply sooner or later after the history service loads a shard | At the next shard load | [History Task Processing, section 4.1](./history-task-processing-tuning.md#41-what-each-setting-controls) |
| `history.shardIOTimeout`, `system.deadlock.Interval` | Change from the default | A lower `history.shardIOTimeout` makes shard loads and shard updates fail when the persistence store is slow. A lower `system.deadlock.Interval` runs the deadlock check on every shard more often | Live | [Shard IO Concurrency, section 6](./shard-io-concurrency.md#6-every-setting-named-in-this-playbook) |
| `history.enableBestEffortDeleteTasksOnWorkflowUpdate` (v1.30.0 and later) | Set to `true` with Cassandra persistence | The description of the dynamic config in the server source warns that `true` can create a large number of Cassandra tombstones and slow down the persistence store | Live | No playbook covers `history.enableBestEffortDeleteTasksOnWorkflowUpdate` yet |

**Dynamic configs never to change are now covered.**
[Section 6](#6-applying-the-baseline-and-confirming-it-is-in-force) covers applying a baseline file
to a cluster, and confirming that the cluster uses the values of the baseline file.

## 6. Applying the baseline and confirming it is in force

A cluster that already runs can have a dynamic config file of its own. This section covers moving
such a cluster onto the baseline file for its server release, and then confirming that every pod
uses the new values.

A cluster with no dynamic config file yet runs on the default value of every dynamic config. Moving
such a cluster onto the baseline file still changes many values, because the baseline file sets many
dynamic configs to values other than their defaults. For such a cluster, every dynamic config in the
baseline file is a dynamic config that the baseline file sets and your cluster does not
([section 6.1](#61-comparing-your-dynamic-config-file-with-the-baseline-file)), and every step of
this section applies.

This section does not repeat how the server handles errors in the dynamic config file
([section 1.5](#15-how-the-server-handles-errors-in-the-dynamic-config-file)), or how to check the
dynamic config file for errors
([section 1.6](#16-checking-for-errors-before-the-server-loads-the-dynamic-config-file)). Both
sections apply to every step below.

### 6.1 Comparing your dynamic config file with the baseline file

Compare your dynamic config file with the baseline file one dynamic config at a time. Each
difference is one of three kinds:

- **The baseline file sets a dynamic config that your dynamic config file does not set.** After the
  move, the baseline value applies instead of the default value. The subsection of
  [section 3](#3-dynamic-configs-that-set-limits) or
  [section 4](#4-other-dynamic-configs-that-the-baseline-covers-for-a-production-cluster) that
  covers the dynamic config says what the baseline value changes.
- **Both files set the dynamic config, to different values.** Decide which value to keep for each such
  dynamic config. Keep your value only when you know why your cluster needs your value.
- **Your dynamic config file sets a dynamic config that the baseline file leaves out.** First look
  for the dynamic config in the two tables of
  [section 5](#5-dynamic-configs-never-to-change). The
  [validate-unsafe-dynamic-config tool](../dynamic-config/validate-unsafe-dynamic-config/README.md)
  reports every dynamic config value in your dynamic config file that
  [section 5](#5-dynamic-configs-never-to-change) says never to set
  ([section 1.6](#16-checking-for-errors-before-the-server-loads-the-dynamic-config-file)). Keep the
  dynamic config only when the dynamic config is not in the two tables of
  [section 5](#5-dynamic-configs-never-to-change), and you know why your cluster needs the dynamic
  config.

> <a id="rec-merge-once"></a>**Recommendation:** when you merge your dynamic config file into the
> baseline file, write each dynamic config only once. To keep a value of your own for one namespace
> or one task queue, add an entry with constraints under the dynamic config that the baseline file
> already sets ([section 1.3](#13-writing-a-dynamic-config-in-the-dynamic-config-file)). A dynamic
> config written twice makes the server ignore the whole dynamic config file
> ([section 1.5](#15-how-the-server-handles-errors-in-the-dynamic-config-file)).

**Comparing the dynamic config files is now covered.**
[Section 6.2](#62-applying-the-baseline-file-to-a-cluster) covers checking the merged dynamic config
file and applying the merged dynamic config file to a cluster.

### 6.2 Applying the baseline file to a cluster

Apply the merged dynamic config file in four steps:

1. **Replace the example values of the limits** with values for your cluster. The limits shared by
   all pods of a service and the history persistence limit are set for an example cluster
   ([section 3](#rec-replace-example-values)).
2. **Check the merged dynamic config file** with the `validate-dynamic-config` command of the
   `temporal-server` binary of the release your cluster runs
   ([section 1.6](#16-checking-for-errors-before-the-server-loads-the-dynamic-config-file)):

   ```bash
   temporal-server validate-dynamic-config path/to/dynamic-config-file.yaml
   ```

   Read the printed output, not the exit code. The command ends with exit code `0` even when the
   command prints an error.

   Then run the
   [validate-unsafe-dynamic-config tool](../dynamic-config/validate-unsafe-dynamic-config/README.md)
   on the merged dynamic config file, and go through every dynamic config value that the tool
   reports ([section 1.6](#16-checking-for-errors-before-the-server-loads-the-dynamic-config-file)).
3. **Apply the merged dynamic config file to a test cluster**, and confirm the new values there
   ([section 6.3](#63-confirming-that-the-cluster-uses-the-new-dynamic-config-values)).
4. **Apply the merged dynamic config file to the production cluster**, and confirm the new values
   there too.

> <a id="rec-test-cluster-first"></a>**Recommendation:** apply the merged dynamic config file to a
> test cluster before the production cluster.
>
> - **Use a test cluster that runs the same server release as the production cluster**, so that the
>   same baseline file applies.
> - **Scale the limits to the pods and the persistence store of the test cluster**, and load test
>   the limits with your workload. The values for the production cluster then come from the
>   production cluster's own pods and persistence store, as in step 1.
> - **Expect the test cluster to catch what `validate-dynamic-config` misses.** Some wrong values
>   pass the `validate-dynamic-config` check ([section 1.6](#16-checking-for-errors-before-the-server-loads-the-dynamic-config-file)),
>   and a limit that is too low shows only under load.

**Baseline dynamic configs that need pods to restart.** Every dynamic config that the baseline files
set applies while the pods run, except the three metric label dynamic configs and
`system.clusterMetadataRefreshInterval`. A new value of one of these dynamic configs applies only
after the pods in the **What a new value needs** column restart:

| Dynamic config | What a new value needs | Where the playbook explains it |
|---|---|---|
| `metrics.breakdownByTaskQueue`, `metrics.breakdownByPartition`, `metrics.breakdownByBuildID` | A rolling restart of the matching service, one pod at a time. A running cluster that starts using a baseline file needs the rolling restart, because the baseline files turn the task queue, partition and build ID metric labels off | [Section 4.4](#44-metric-labels) |
| `system.clusterMetadataRefreshInterval` | A restart of every pod, when your dynamic config file had a value other than the baseline value of `1m` | [Section 4.3](#43-cluster-background-work) |

**Applying the baseline file is now covered.**
[Section 6.3](#63-confirming-that-the-cluster-uses-the-new-dynamic-config-values) covers confirming that every pod
uses the new values.

### 6.3 Confirming that the cluster uses the new dynamic config values

The server has no API that returns the dynamic config values a pod uses. The server log of each pod
and the dashboards show whether the new dynamic config values are in use.

**What each pod logs when the pod loads the dynamic config file.** After each successful load, a pod
logs one message at log level INFO for each dynamic config value that changed, and then logs the message
`Updated dynamic config` at log level INFO. A changed value of `history.persistenceMaxQPS`, for
example, logs:

```text
dynamic config changed for the key: history.persistencemaxqps oldValue: { constraints: {} value: 9000 } newValue: { constraints: {} value: 6000 }
```

- **The name of the dynamic config is in lower case** in the message, so search the server log
  without regard to case.
- **At pod start, every dynamic config value in the dynamic config file shows as new**, with `oldValue: nil`.
- **The messages show only at log level INFO or DEBUG.** A pod that logs only at log level WARN or
  ERROR does not log the messages.

> <a id="rec-confirm-new-values"></a>**Recommendation:** after each change to the dynamic config
> file, confirm the new values on every pod of every service:
>
> - **Find the message `Updated dynamic config` on every pod**, logged after the change reached the
>   pod. A pod without the message has not loaded the changed dynamic config file. The alert on
>   dynamic config load failures ([section 1.5](#rec-alert-dynamic-config-load-failure)) shows a pod
>   that tried and failed.
> - **Find one `dynamic config changed for the key:` message for each dynamic config value you changed**, with the
>   new value.
> - **Watch the dashboard panels that the subsections of
>   [section 3](#3-dynamic-configs-that-set-limits) and
>   [section 4](#4-other-dynamic-configs-that-the-baseline-covers-for-a-production-cluster) name**
>   for the dynamic configs you changed. A new limit, for example, shows on the panels for the calls
>   or the persistence operations that the limit refuses.

**Applying the baseline and confirming it is in force is now covered.**
[Section 7](#7-keeping-the-baseline-right-across-upgrades) covers what to do with the baseline file
when you upgrade the server to a new release.

## 7. Keeping the baseline right across upgrades

Each baseline file sets only the dynamic configs that its own minor release has. Where a baseline
file writes out a default value, it is the default value of that minor release
([section 2.1](#21-why-each-minor-release-has-its-own-baseline-dynamic-config-yaml-file)).
When you upgrade the server to the next minor release, your dynamic config file moves to the
baseline file of the next minor release too.

The [Temporal Server Version Upgrade](./server-upgrade.md) playbook covers the upgrade of the
schema and the server binary, one minor release at a time
([Plan Your Upgrade Path](./server-upgrade.md#plan-your-upgrade-path)). Build one dynamic config
file for each minor release on the way.

An upgrade to a later patch release of the same minor release keeps the same baseline file. Only
the dynamic configs in [section 2.2](#22-dynamic-configs-that-need-a-later-patch-release) can
change. Remove the comment marks of such a dynamic config when the cluster reaches the patch
release in the "Needs" column.

### 7.1 Building the dynamic config file for the next minor release

Build the dynamic config file for the next minor release in four steps:

1. **Compare the baseline file of your current minor release with the baseline file of the next
   minor release.** Each difference is one of three kinds:
   - **A dynamic config that first exists in the next minor release.** The table in
     [section 2.1](#21-why-each-minor-release-has-its-own-baseline-dynamic-config-yaml-file) lists
     these dynamic configs.
   - **A dynamic config that the next minor release no longer has.**
     `system.enableNamespaceHandoverWait`, for example, is gone from v1.32.0
     ([section 4.7](#47-multi-cluster-replication)).
   - **A dynamic config whose default value changed.** The baseline file of the next minor release
     marks such a dynamic config with a `Default changed` comment.
2. **Carry your own entries over** from your current dynamic config file into the baseline file of
   the next minor release, the same way as in
   [section 6.1](#61-comparing-your-dynamic-config-file-with-the-baseline-file). Leave out an entry
   for a dynamic config that the next minor release no longer has.
3. **Check the new dynamic config file** with `validate-dynamic-config` of the `temporal-server`
   binary of the next minor release
   ([section 1.6](#16-checking-for-errors-before-the-server-loads-the-dynamic-config-file)).
4. **Check your current dynamic config file with the `temporal-server` binary of the next minor
   release too.** The output lists two kinds of dynamic configs in your current dynamic config
   file ([section 1.5](#15-how-the-server-handles-errors-in-the-dynamic-config-file)):
   - **`unregistered key`:** a dynamic config that the next minor release does not know. Pods of
     the next minor release ignore the dynamic config.
   - **`validation failed`:** a dynamic config with a value of the wrong type for the next minor
     release. Pods of the next minor release use the default value of the dynamic config.

**Building the dynamic config file for the next minor release is now covered.**
[Section 7.2](#72-switching-to-the-new-dynamic-config-file-during-a-rolling-upgrade) covers
when to switch the cluster to the new dynamic config file during the upgrade, and why step 4
matters.

### 7.2 Switching to the new dynamic config file during a rolling upgrade

During a rolling upgrade, pods of your current minor release and pods of the next minor release run
at the same time. All the pods read the same dynamic config file.

> <a id="rec-switch-after-rollout"></a>**Recommendation:** keep your current dynamic config file
> while the server binary rolls out. Switch to the new dynamic config file only after every pod runs
> the next minor release.
>
> - **Your current dynamic config file works on pods of the next minor release.** Pods of the next
>   minor release ignore a dynamic config that the next minor release does not know, and log a
>   warning. Each dynamic config that your current dynamic config file leaves out takes the default
>   value of the next minor release, as in any upgrade.
> - **The new dynamic config file can change how pods of your current minor release behave.** A
>   dynamic config whose default value changed has the same name in both minor releases. Pods of
>   your current minor release therefore use the value that the new dynamic config file sets.
> - **A change to a dynamic config that needs pods to restart goes into your current dynamic config file,
>   just before the server binary rolls out.** The rollout restarts every pod, so every pod starts
>   with the new value, and no second restart of the pods is needed.
>   [Section 6.2](#62-applying-the-baseline-file-to-a-cluster) lists the baseline dynamic configs
>   that need pods to restart. None of the values of those dynamic configs changes between baseline files.
> - **A rollback brings back what ran before.** The
>   [Rolling Back](./server-upgrade.md#rolling-back) section of the
>   [Temporal Server Version Upgrade](./server-upgrade.md) playbook rolls the server binary back to the previous minor release. With your current dynamic
>   config file still in place, the rollback brings back both the server binary and the dynamic
>   config file that ran before the upgrade.

**`matching.useNewMatcher` in an upgrade from v1.30 to v1.31.**
`matching.useNewMatcher` defaults to `false` in v1.30 and to `true` from v1.31.0. A dynamic config
file for v1.31 that sets `matching.useNewMatcher` to `true` turns the new matcher on in the pods
that still run v1.30. Each task queue partition on the matching pods that still run v1.30 then
unloads and loads again ([section 4.1](#41-server-features)).

**When step 4 of [section 7.1](#71-building-the-dynamic-config-file-for-the-next-minor-release)
reports `validation failed`.** Pods of the next minor release use the default value of that
dynamic config until the switch to the new dynamic config file. Before the rollout starts, read
what the default value does in the subsection of [section 3](#3-dynamic-configs-that-set-limits) or
[section 4](#4-other-dynamic-configs-that-the-baseline-covers-for-a-production-cluster) that covers
the dynamic config.

**Clusters that replicate namespaces to each other.** Upgrade each cluster and switch the dynamic
config file of each cluster on its own, in the order that
[Multi-Cluster Replication](./server-upgrade.md#multi-cluster-replication) in the
[Temporal Server Version Upgrade](./server-upgrade.md) playbook gives. While the clusters run different minor releases, keep the dynamic
configs in the
[Recommendation for clusters that replicate namespaces](#rec-multi-cluster-same-values) at the same
values on every cluster.

**Switching to the new dynamic config file is now covered.**
[Section 7.3](#73-confirming-the-dynamic-config-values-after-a-server-upgrade) covers confirming the
dynamic config values on every pod after the switch.

### 7.3 Confirming the dynamic config values after a server upgrade

Each pod logs the message `dynamic config warning` at log level WARN for each warning, each time
the pod loads the dynamic config file
([section 1.5](#15-how-the-server-handles-errors-in-the-dynamic-config-file)). A pod loads the
dynamic config file when the pod starts, and again each time the dynamic config file changes.

Confirm the dynamic config values twice during a server upgrade:

1. **After the server binary rolls out, before the switch to the new dynamic config file.** Each pod
   of the next minor release logs every value of your current dynamic config file at start, with
   `oldValue: nil` ([section 6.3](#63-confirming-that-the-cluster-uses-the-new-dynamic-config-values)).
   The pods of the next minor release log the message `dynamic config warning` only for the dynamic
   configs that step 4 of
   [section 7.1](#71-building-the-dynamic-config-file-for-the-next-minor-release) listed.
2. **After the switch to the new dynamic config file.** Follow the
   [Recommendation for confirming new values](#rec-confirm-new-values) on every pod of every
   service. The pods log the message `dynamic config warning` only for the warnings that step 3 of
   [section 7.1](#71-building-the-dynamic-config-file-for-the-next-minor-release) printed.

A message `dynamic config warning` that step 3 or step 4 of
[section 7.1](#71-building-the-dynamic-config-file-for-the-next-minor-release) did not print means
that the pods read a dynamic config file other than the dynamic config file you checked.

**Keeping the baseline right across upgrades is now covered.**
[Section 8](#8-using-a-custom-dynamic-config-client) covers clusters that read dynamic config from a
custom dynamic config client instead of a dynamic config file.

## 8. Using a custom dynamic config client

A **custom dynamic config client** is Go code in your own build of the Temporal server. Your build
passes the custom dynamic config client to the server with the server option
`temporal.WithDynamicConfigClient`. The server then uses the custom dynamic config client, and
ignores the `dynamicConfigClient` values of the static config
([section 1](#1-how-dynamic-config-works)).

**What stays the same with a custom dynamic config client.** The names, constraints and values of
the dynamic configs are the same as in the dynamic config file. The baseline values therefore apply
unchanged, and only the place where the values are stored changes. A dynamic config value of the
wrong type still makes the server use the default value, and log the message
`Failed to convert value, using default` at log level WARN
([section 1.5](#15-how-the-server-handles-errors-in-the-dynamic-config-file)).

**What only the file-based dynamic config client does.** A custom dynamic config client does none
of the following, unless your code does it:

- **`validate-dynamic-config`** checks only dynamic config files
  ([section 1.6](#16-checking-for-errors-before-the-server-loads-the-dynamic-config-file)).
- **The messages `dynamic config warning`, `dynamic config changed for the key:` and
  `Updated dynamic config`** come from the file-based dynamic config client. The checks in
  [section 6.3](#63-confirming-that-the-cluster-uses-the-new-dynamic-config-values) and
  [section 7.3](#73-confirming-the-dynamic-config-values-after-a-server-upgrade) look for these
  messages.
- **The metric `dynamic_config_update_failure`** comes from the file-based dynamic config client,
  from v1.31.0. The [alert on dynamic config load failures](#rec-alert-dynamic-config-load-failure)
  uses `dynamic_config_update_failure`.
- **The message `Unable to update dynamic config.`** comes from the file-based dynamic config
  client. Before v1.31.0, the
  [alert on dynamic config load failures](#rec-alert-dynamic-config-load-failure) uses this message
  instead of `dynamic_config_update_failure`.

**How fast a changed dynamic config value reaches the server.** The file-based dynamic config
client passes each changed value to the server in the same load that reads the changed dynamic
config file ([section 1.1](#11-how-the-server-finds-and-reads-the-dynamic-config-file)). A custom dynamic config client that does not implement `Subscribe` makes
the server check the custom dynamic config client for changes every
`dynamicconfig.subscriptionPollInterval`, `1m` by default. Until the next check, dynamic configs that
the server watches for changes, such as `matching.useNewMatcher` and `matching.enableFairness`, keep
the old value.

> <a id="rec-custom-dynamic-config-client"></a>**Recommendation:** with a custom dynamic config
> client:
>
> - **Keep the baseline values in a dynamic config file**, and check the dynamic config file with
>   `validate-dynamic-config` before the values go into the store that the custom dynamic config
>   client reads.
> - **Make the custom dynamic config client log each changed value, and report each failed load**,
>   so that the checks in
>   [section 6.3](#63-confirming-that-the-cluster-uses-the-new-dynamic-config-values) and the alert
>   on dynamic config load failures still work.
> - **Make the custom dynamic config client implement `Subscribe`**, so that each changed value reaches
>   the server without waiting for `dynamicconfig.subscriptionPollInterval`.

**Two custom dynamic config clients to start from.**
[temporal-etcd-dynconfig](https://github.com/tsurdilo/temporal-etcd-dynconfig) reads dynamic configs
from etcd, and
[temporal-configmap-dynconfig](https://github.com/tsurdilo/temporal-configmap-dynconfig) reads
dynamic configs from a Kubernetes ConfigMap. How the two custom dynamic config clients pass on
changed values and report failed loads:

- **Both implement `Subscribe`**, so each changed value reaches the server without waiting for
  `dynamicconfig.subscriptionPollInterval`.
- **Both log each failed load at log level ERROR**, and emit metrics of their own, with names that
  start with `dynconfig_`.
- **Neither emits `dynamic_config_update_failure`.** With either custom dynamic config client, base
  the [alert on dynamic config load failures](#rec-alert-dynamic-config-load-failure) on the ERROR
  log messages of the custom dynamic config client instead.

**Using a custom dynamic config client is now covered, and with it the whole baseline.** The
playbook ends here.
