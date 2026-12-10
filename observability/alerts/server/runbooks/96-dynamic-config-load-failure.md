## Dynamic Config File Failed to Load

**Severity:** Warning
**Component:** server
**Dashboard panel:** [Dynamic Config Load Failures by Pod](../../../dashboards/server/temporal-server-readme.md#27-dynamic-config) (3501)

### What this alert detects

A pod failed to load the dynamic config file at least once in the last 10 minutes. The pod keeps
the dynamic config values it loaded before, so none of the changes in the file apply on that pod.

### Check this first

**The alert resolving does not mean the file loaded.** A broken file sets the metric to `1` for
only one poll of the file, so the alert resolves on its own about 10 minutes later while the pod
still uses its old values. Check the pod log instead:

- `Unable to update dynamic config.` at ERROR: the load failed. With a missing or unreadable
  file the line repeats on every poll; with a broken file it appears once.
- `dynamic config error`: the error that made the pod ignore the whole file, such as a key
  written twice.
- `Updated dynamic config`: a later load succeeded.

### What to do

| Step | Section |
|---|---|
| Find the errors in the file before it reaches the cluster again | [1.6 Checking for errors before the server loads the dynamic config file](../../../../playbooks/production-baseline-dynamic-config.md#16-checking-for-errors-before-the-server-loads-the-dynamic-config-file) |
| What each kind of error does to the pods | [1.5 How the server handles errors in the dynamic config file](../../../../playbooks/production-baseline-dynamic-config.md#15-how-the-server-handles-errors-in-the-dynamic-config-file) |
| Confirm every pod uses the new values | [6.3 Confirming that the cluster uses the new dynamic config values](../../../../playbooks/production-baseline-dynamic-config.md#63-confirming-that-the-cluster-uses-the-new-dynamic-config-values) |

### What not to do

**Do not restart a pod to make it read the file while the file is still broken.** A pod that
starts with a broken dynamic config file does not start at all.
