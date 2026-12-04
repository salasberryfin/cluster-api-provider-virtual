---
title: "Cluster templates"
weight: 1
---

# Cluster templates

The `templates/` directory in the repository contains ready-to-use cluster
manifests.

## Basic cluster

`cluster-template-virtual.yaml` creates a single virtual control plane:

```shell
clusterctl generate cluster my-cluster \
  --from templates/cluster-template-virtual.yaml > my-cluster.yaml
kubectl apply -f my-cluster.yaml
```

## High-availability cluster

`cluster-template-virtual-ha.yaml` runs three control plane replicas and
syncs host nodes into the virtual cluster:

```shell
clusterctl generate cluster my-ha-cluster \
  --from templates/cluster-template-virtual-ha.yaml > my-ha-cluster.yaml
kubectl apply -f my-ha-cluster.yaml
```

The HA template pins the vcluster chart version (`0.38.0`) and sets:

```yaml
values: |
  controlPlane:
    statefulSet:
      highAvailability:
        replicas: 3
  sync:
    fromHost:
      nodes:
        enabled: true
        selector:
          all: true
```

## Customizing

Both templates are plain Cluster API manifests. Copy one, edit the
`VirtualControlPlane` spec, and apply it — see
[Engines]({{< relref "topics/engine" >}}) for the fields you can tune.
