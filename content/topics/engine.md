---
title: "Engines"
weight: 2
---

# Engines

The control plane is run by an **engine** selected in the
`VirtualControlPlane` spec:

```yaml
spec:
  version: v1.36.0
  engine:
    name: vcluster
    version: 0.38.0        # optional; empty means the provider's pinned default
    values: |              # optional; passed verbatim to the engine
      controlPlane:
        statefulSet:
          highAvailability:
            replicas: 3
```

| Field | Meaning |
| --- | --- |
| `engine.name` | Which engine to use. Currently only `vcluster` is supported. |
| `engine.version` | Version of the engine artifact (for vcluster: the Helm chart version). Leave empty to use the provider's pinned default. |
| `engine.values` | Engine-specific configuration as a YAML string. For vcluster this is passed directly to the [vcluster Helm chart](https://github.com/loft-sh/vcluster/tree/main/chart). |

## The vcluster engine

The vcluster engine installs the
[vcluster Helm chart](https://charts.loft.sh) into the management cluster.
The Helm release and its namespace are named after the workload cluster.

- **Install**: `helm upgrade --install` of the chart with your values.
- **Readiness**: vcluster writes the workload cluster's kubeconfig into a
  secret once its API server is up. The provider treats that secret as the
  signal that the cluster is ready, and reads the API endpoint from it.
- **Kubeconfig**: the provider publishes that kubeconfig through Cluster
  API's standard `<cluster-name>-kubeconfig` secret.
- **Uninstall**: deleting the cluster removes the Helm release.

> [!NOTE]
> The `values` field is plain text stored in etcd. Do not put credentials in
> it; use the mechanisms your engine provides for secrets.
