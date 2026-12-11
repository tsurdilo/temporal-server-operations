# Check a Dynamic Config File for the Dynamic Configs Never to Change

`validate-unsafe-dynamic-config` reads a Temporal dynamic config file and reports every dynamic
config value that
[section 5](../../playbooks/production-baseline-dynamic-config.md#5-dynamic-configs-never-to-change)
of the
[Production Baseline Dynamic Config](../../playbooks/production-baseline-dynamic-config.md)
playbook says never to set. Each result names the dynamic config, the constraints of the entry, the
value, what the value does to a cluster, and the playbook section that explains why.

The tool does not replace `temporal-server validate-dynamic-config`. The server command checks that
the server can load the dynamic config file, with the right YAML shape, known names, and value
types. Run both, in this order:

1. `temporal-server validate-dynamic-config` of the server release your cluster runs.
2. `validate-unsafe-dynamic-config`, for the values never to set.

## Running the tool

The tool needs Go 1.26.11 or later. Go downloads the right toolchain on its own when the installed
Go is older and toolchain downloads are allowed. From this folder:

```bash
go run . --release 1.30 /path/to/dynamic-config.yaml
```

To build a binary instead:

```bash
go build -o validate-unsafe-dynamic-config .
```

The `--release` flag is required. The flag names the server release that the dynamic config file
is for, such as `1.30` or `1.30.2`. A release given without a patch number counts as the latest
patch of that minor release.

More than one dynamic config file can be given. The tool checks every dynamic config file, even
after one dynamic config file fails, and ends with the worst exit code of all the dynamic config
files. For a dynamic config file that sets no dynamic configs, such as an empty file or a file of
comments only, the tool prints a note, so that a wrong path does not look like a clean result.

## Server releases the tool covers

The tool covers the minor releases that have a baseline file in the
[baseline dynamic config folder](../baseline/), v1.26 to v1.32 today. For any other release, the
tool stops with exit code `2`:

- A release below v1.26 gets a "not supported" message.
- A release above v1.32 gets a "not supported yet" message. Support comes together with the
  baseline file for that release.

Some rules cover only some releases, because the dynamic config exists only there. For example,
`history.enableBestEffortDeleteTasksOnWorkflowUpdate` exists from v1.30.0, so the tool checks
`history.enableBestEffortDeleteTasksOnWorkflowUpdate` only for v1.30.0 and later.

## Findings and warnings in the tool output

The tool prints two kinds of results:

- **FINDING.** The value is one that the playbook says never to set. Change the value.
- **WARNING.** The value is a problem only when a condition outside the dynamic config file holds,
  such as the cluster replicating namespaces to another cluster, or the cluster using Cassandra.
  The warning names the condition. Check whether the condition holds for your cluster.

| Exit code | Meaning |
|---|---|
| `0` | No findings. Warnings can still be printed |
| `1` | At least one finding |
| `2` | The release is not covered, a dynamic config file cannot be read, or the server cannot load a dynamic config file |

An example run, on the [example dynamic config file](./testdata/example-unsafe.yaml) in this
folder:

```text
testdata/example-unsafe.yaml (server v1.30.2): 3 finding(s), 1 warning(s)

FINDING  frontend.namespaceRPS  [namespace=orders]  = 2400
    equal to frontend.rps = 2400 (its default; the file does not set it)
    The per-namespace limit protects no namespace, because one namespace can still use the whole shared limit
    See playbooks/production-baseline-dynamic-config.md#rec-per-namespace-limits

WARNING  system.enableNamespaceNotActiveAutoForwarding  [no constraints]  = false
    A problem only if the cluster replicates namespaces to or from another cluster.
    Requests stop reaching the active cluster
    See playbooks/production-baseline-dynamic-config.md#rec-multi-cluster-keep-defaults
...
```

## How the tool reads a dynamic config file

The tool reads a dynamic config file the same way the server does:

- **The server's own loader.** The tool loads the dynamic config file with the YAML loader of server
  v1.32.3. The loader reads keys, values and constraints the same way on every release from v1.26.0
  to v1.32.3. A dynamic config file that the server cannot load stops the tool with exit code `2`.
- **Names in any case.** The server ignores case in dynamic config names, so
  `History.TaskDLQEnabled` is the same dynamic config as `history.TaskDLQEnabled`.
- **Values converted like the server converts them.** For a duration, `0`, `"0"` and `0s` are the
  same value, and a number counts as seconds. For a true/false switch, `false` and `"false"` are the
  same value. The server ignores a value it cannot convert and uses the default value of the dynamic
  config, so the tool does not report such a value.
- **Only entries the server can use.** The server uses an entry only when the constraints of the
  entry fit the dynamic config. For example, a `namespace` constraint on a dynamic config that
  applies to the whole cluster is never used. An entry with `namespace` and `taskType` but no
  `taskQueueName` is never used either. The tool skips such entries.
  `temporal-server validate-dynamic-config` warns about a constraint that the dynamic config does
  not take at all, but not yet about a combination of constraints that never matches
  ([section 1.3](../../playbooks/production-baseline-dynamic-config.md#13-writing-a-dynamic-config-in-the-dynamic-config-file)
  of the playbook).
- **Default values for missing dynamic configs.** Some rules compare two dynamic configs, such as a
  per-namespace limit and its shared limit. When the dynamic config file does not set one of the
  two, the tool uses the server default value of that dynamic config, and the result says so.

## Files of the tool

| File | Contents |
|---|---|
| `rules.yaml` | One rule for each dynamic config of the [section 5](../../playbooks/production-baseline-dynamic-config.md#5-dynamic-configs-never-to-change) tables, with the default values and release ranges checked in the server source. The tool builds the rules in |
| `main.go`, `check.go`, `rules.go`, `precedence.go` | The tool |
| `check_test.go` | The tests |
| `testdata/example-unsafe.yaml` | The example dynamic config file of the example run above |
| `testdata/unsafe-all.yaml` | A test dynamic config file in which every entry must be reported |
| `testdata/safe-all.yaml` | A test dynamic config file in which no entry may be reported |
| `testdata/mixed.yaml` | A test dynamic config file with entries that must be reported and entries that must not |
| `testdata/bad-input/` | Test dynamic config files that the server cannot load, or that set no dynamic configs |

## Tests

```bash
go test ./...
```

The tests check that:

- every baseline file in the baseline dynamic config folder has no findings, and the releases the
  tool covers match the baseline files;
- every commented-out block of every baseline file, uncommented, still loads and has no findings
  and no warnings;
- every rule flags its value, with no constraints and with a constraint the server can use, and
  does not flag the value right next to it;
- each of the three test dynamic config files gives exactly the results written down for it in
  `check_test.go`, and `mixed.yaml` is also checked on older releases where some rules do not
  apply;
- values, names and constraints are read the way the server reads them;
- release ranges and exit codes work the way this README describes;
- a missing path, a folder, an unreadable file, broken YAML and a dynamic config file that sets
  nothing each give the right exit code and message;
- one bad dynamic config file among several does not hide the findings of the others;
- every dynamic config that
  [section 5](../../playbooks/production-baseline-dynamic-config.md#5-dynamic-configs-never-to-change)
  of the playbook names has a rule, and every rule links to a playbook section that exists.
