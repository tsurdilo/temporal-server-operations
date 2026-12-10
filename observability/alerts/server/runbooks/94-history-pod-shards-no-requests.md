## History Pod Has Shards but Gets No Requests

**Severity:** Critical
**Component:** history
**Dashboard panel:** [History Pods With Shards but No Requests (Last 5 Minutes)](../../../dashboards/server/history-health-dashboard-readme.md#6-history-pods-that-frontend-cannot-reach) (73), History Host Health Dashboard (`temporal-history-health-v1`)

A history pod owns shards, but no request has reached it for 5 minutes while other history pods
are getting requests. The most likely reason is that the frontend cannot reach it. Every call for a
workflow on its shards then fails, and the pod itself looks healthy.

**Confirm it** on the same dashboard row:
[Frontend Calls to History Failing as Unavailable](../../../dashboards/server/history-health-dashboard-readme.md#6-history-pods-that-frontend-cannot-reach)
rising, and, if you run the health poller, alert 95 firing for the same pod.

**May fire falsely** on a cluster with very little traffic and no health poller, where a reachable
pod can also go 5 minutes without a request. Running the poller removes that case.

➡️ **What to do:** [History Host Health playbook](../../../../playbooks/history-host-health.md)
