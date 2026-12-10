## Frontend Cannot Reach a History Pod

**Severity:** Critical
**Component:** history
**Dashboard panel:** [History Pods Frontend Cannot Reach (Health Poller)](../../../dashboards/server/history-health-dashboard-readme.md#6-history-pods-that-frontend-cannot-reach) (74), History Host Health Dashboard (`temporal-history-health-v1`)

The health poller asked the frontend to check every history pod, and the frontend could not reach
the pod in the `host` label. Every call for a workflow on that pod's shards fails while this lasts.

**Confirm it** on the same dashboard row:
[Frontend Calls to History Failing as Unavailable](../../../dashboards/server/history-health-dashboard-readme.md#6-history-pods-that-frontend-cannot-reach)
rising. Alert 94 fires for the same pod a few minutes later.

**Needs server v1.31.0 or later and the health poller** exporting its per-pod results
([poller metrics](../../../dashboards/server/history-health-dashboard-readme.md#4-per-pod-results-from-the-poller)).
Without either there is no data and this alert never fires.

➡️ **What to do:** [History Host Health playbook](../../../../playbooks/history-host-health.md)
