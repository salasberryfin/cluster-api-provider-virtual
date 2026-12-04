---
title: "Installation"
weight: 1
---

# Installation

## Prerequisites

- A Kubernetes **management cluster** (any distribution) with Cluster API
  installed. See the
  [Cluster API quick start](https://cluster-api.sigs.k8s.io/user/quick-start.html)
  for how to bootstrap one with `clusterctl`.
- `kubectl` and `clusterctl` on your machine.

## Install the provider

Initialize the management cluster with the virtual providers:

```shell
clusterctl init \
  --control-plane github.com/salasberryfin/cluster-api-provider-virtual/controlplane@latest \
  --infrastructure github.com/salasberryfin/cluster-api-provider-virtual/infrastructure@latest
```

This installs two deployments, each into their own namespace:

- `capv-control-plane-controller-manager` in `capvirt-control-plane-system`.
- `capv-infrastructure-controller-manager` in `capvirt-control-plane-system`.

Check that both are running:

```shell
kubectl -n capvirt-control-plane-system get deployments
kubectl -n capvirt-infrastructure-system get deployments
```

## Verify the CRDs

The provider adds two custom resources:

```shell
kubectl get crds | grep cluster.x-k8s.io
```

You should see `virtualclusters.infrastructure.cluster.x-k8s.io` and
`virtualcontrolplanes.controlplane.cluster.x-k8s.io`.
