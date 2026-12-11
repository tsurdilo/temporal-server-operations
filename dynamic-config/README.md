# Baseline Dynamic Config for Production Temporal Clusters

This folder holds the recommended baseline dynamic config for a production Temporal cluster, one
baseline file for each minor server release. Each baseline file sets the limits, protections and
feature switches that a production cluster needs, with the reason for each dynamic config value in the
[Production Baseline Dynamic Config](../playbooks/production-baseline-dynamic-config.md) playbook.

Dynamic config is the set of limits and switches that each Temporal service reads from the dynamic
config file while the service runs. The playbook also explains how dynamic config works.

## Baseline dynamic config files

The [baseline](./baseline/) folder holds one baseline dynamic config file for each minor server
release. Use the baseline file for the minor release your cluster runs
([section 2](../playbooks/production-baseline-dynamic-config.md#2-choosing-the-baseline-dynamic-config-yaml-file-for-your-server-release)
of the playbook):

| Server release | Baseline file |
|---|---|
| v1.26.x | [baseline-v1.26.yaml](./baseline/baseline-v1.26.yaml) |
| v1.27.x | [baseline-v1.27.yaml](./baseline/baseline-v1.27.yaml) |
| v1.28.x | [baseline-v1.28.yaml](./baseline/baseline-v1.28.yaml) |
| v1.29.x | [baseline-v1.29.yaml](./baseline/baseline-v1.29.yaml) |
| v1.30.x | [baseline-v1.30.yaml](./baseline/baseline-v1.30.yaml) |
| v1.31.x | [baseline-v1.31.yaml](./baseline/baseline-v1.31.yaml) |
| v1.32.x | [baseline-v1.32.yaml](./baseline/baseline-v1.32.yaml) |

Every dynamic config that a baseline file sets exists in every patch release of its minor release.
A dynamic config that needs a later patch release is commented out in its baseline file
([section 2.2](../playbooks/production-baseline-dynamic-config.md#22-dynamic-configs-that-need-a-later-patch-release)
of the playbook).

## Checking a dynamic config file

Check a dynamic config file in two steps before the dynamic config file reaches a cluster:

1. Run the `validate-dynamic-config` command of the `temporal-server` binary of the release your
   cluster runs. The command checks that the server can load the dynamic config file
   ([section 1.6](../playbooks/production-baseline-dynamic-config.md#16-checking-for-errors-before-the-server-loads-the-dynamic-config-file)
   of the playbook).
2. Run the
   [validate-unsafe-dynamic-config tool](./validate-unsafe-dynamic-config/README.md). The tool
   reports the dynamic config values that
   [section 5](../playbooks/production-baseline-dynamic-config.md#5-dynamic-configs-never-to-change)
   of the playbook says never to set.

## Updates for new server releases

The baseline files and the
[Production Baseline Dynamic Config](../playbooks/production-baseline-dynamic-config.md) playbook
will be updated as new Temporal server releases come out.
