---
title: "Introduction"
weight: 10
---

# Introduction

## What is a virtual cluster?

A virtual cluster is a Kubernetes cluster whose control plane runs as a
regular pod inside another Kubernetes cluster (the **management cluster**),
rather than on dedicated virtual machines. The workload cluster's worker
nodes can be anything — VMs, bare metal, or even other virtual clusters.

This model is useful when you want to:

- Spin up many short-lived clusters for testing or CI.
- Give tenants strong isolation without paying for full VM control planes.
- Run clusters on hardware where you cannot (or do not want to) create VMs.

## How it fits into Cluster API

Cluster API expects every cluster to reference an infrastructure resource and
a control plane resource. CAPV provides both:

- `VirtualCluster` (infrastructure) — a lightweight resource that exists to
  satisfy the Cluster API contract. It mirrors the control plane endpoint and
  readiness.
- `VirtualControlPlane` (control plane) — the resource that actually does the
  work: it installs the engine (by default vcluster) into the management
  cluster and reports the workload cluster's endpoint and kubeconfig.

## The engine

The `VirtualControlPlane` spec has an `engine` field that selects what runs
the control plane. Today the only engine is **vcluster**, installed via its
Helm chart. The engine name, chart version, and chart values are all
configurable per cluster — see [Engines]({{< relref "topics/engine" >}}).
