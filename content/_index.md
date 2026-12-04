---
title: "Cluster API Provider Virtual"
weight: 1
---

# Cluster API Provider Virtual

**Cluster API Provider Virtual (CAPVIRT)** lets you provision virtual Kubernetes
clusters using [Cluster API](https://cluster-api.sigs.k8s.io/). Instead of
running control planes on virtual machines, the control plane runs as a pod
inside your existing management cluster. This makes workload clusters cheap,
fast to create, and easy to throw away.

A virtual cluster consists of two providers:

| Provider | Role |
| --- | --- |
| **Control plane provider** (`VirtualControlPlane`) | Runs the control plane pod(s) that serve the workload cluster. |
| **Infrastructure provider** (`VirtualCluster`) | Satisfies the Cluster API contract for the infrastructure reference and mirrors the control plane status. |

The control plane is installed with a pluggable **engine**. The built-in
engine is [vcluster](https://www.vcluster.com/), which runs an entire
Kubernetes API server inside a single pod.

## Where to go next

- [Getting started]({{< relref "getting-started" >}}) — install the provider and create your first virtual cluster.
- [Cluster templates]({{< relref "topics/templates" >}}) — ready-made manifests for basic and high-availability clusters.
- [API reference]({{< relref "topics/api" >}}) — the `VirtualControlPlane` and `VirtualCluster` resources.
