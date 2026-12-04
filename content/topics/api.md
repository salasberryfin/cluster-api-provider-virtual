---
title: "API reference"
weight: 3
---

# API reference

CAPVIRT defines two custom resources.

## VirtualControlPlane

Group: `controlplane.cluster.x-k8s.io/v1alpha1`

The control plane of a virtual cluster. This is the resource that provisions
the workload cluster.

### Spec

| Field | Required | Description |
| --- | --- | --- |
| `spec.version` | yes | Kubernetes version of the control plane, e.g. `v1.36.0`. |
| `spec.engine` | yes | The engine to run the control plane with (see [Engines]({{< relref "topics/engine" >}})). |
| `spec.engine.name` | yes | Engine name, e.g. `vcluster`. |
| `spec.engine.version` | no | Engine artifact version. Empty means the provider's pinned default. |
| `spec.engine.values` | no | Engine configuration as a YAML string (max 64 KB). |
| `spec.controlPlaneEndpoint` | no | Endpoint used to communicate with the control plane. |

### Status

| Field | Description |
| --- | --- |
| `status.conditions` | Standard Cluster API conditions (`Ready`, `Available`, ...). |
| `status.initialization.controlPlaneInitialized` | Whether the control plane is fully provisioned (part of the Cluster API contract). |
| `status.replicas` / `readyReplicas` / `availableReplicas` / `upToDateReplicas` | Replica counts for the control plane. |
| `status.version` | Minimum Kubernetes version reported for the control plane. |

## VirtualCluster

Group: `infrastructure.cluster.x-k8s.io/v1alpha1`

The infrastructure reference of a virtual cluster. It carries no
provisioning logic. It exists to satisfy the Cluster API contract and mirrors
the control plane's endpoint and readiness.

### Spec

| Field | Required | Description |
|---|---|---|
| `spec.controlPlaneEndpoint` | no | Endpoint of the virtual cluster's control plane. |

### Status

| Field | Description |
|---|---|
| `status.conditions` | Standard conditions, mirrored from the control plane. |
| `status.initialization` | Initialization status (part of the Cluster API contract). |

## Example

```yaml
apiVersion: controlplane.cluster.x-k8s.io/v1alpha1
kind: VirtualControlPlane
metadata:
  name: my-cluster
spec:
  version: v1.36.0
  engine:
    name: vcluster
    values: |
      controlPlane:
        statefulSet:
          highAvailability:
            replicas: 3
```
