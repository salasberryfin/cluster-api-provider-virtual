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

This provider is not in `clusterctl`'s built-in provider list, so the
`clusterctl init --control-plane github.com/...` shorthand does not work.
Instead, register the provider in your clusterctl configuration using the
full URLs of the release assets.

Add these entries to `~/.cluster-api/clusterctl.yaml`:

```yaml
providers:
  - name: virtual-control-plane
    type: ControlPlaneProvider
    url: https://github.com/salasberryfin/cluster-api-provider-virtual/releases/latest/control-plane-components.yaml
  - name: virtual-infrastructure
    type: InfrastructureProvider
    url: https://github.com/salasberryfin/cluster-api-provider-virtual/releases/latest/infrastructure-components.yaml
```

Then initialize the management cluster with the provider names:

```shell
clusterctl init \
  --control-plane virtual-control-plane \
  --infrastructure virtual-infrastructure
```

This installs two deployments, each into its own namespace:

- `capv-control-plane-controller-manager` in `capvirt-control-plane-system`.
- `capv-infrastructure-controller-manager` in `capvirt-infrastructure-system`.

Check that both are running:

```shell
kubectl -n capvirt-control-plane-system get deployments
kubectl -n capvirt-infrastructure-system get deployments
```

> [!TIP]
> If you prefer not to touch the clusterctl configuration, you can skip it
> and apply the combined install manifest from the latest release directly:
> `kubectl apply -f https://github.com/salasberryfin/cluster-api-provider-virtual/releases/latest/install.yaml`

## Verify the CRDs

The provider adds two custom resources:

```shell
kubectl get crds | grep cluster.x-k8s.io
```

You should see `virtualclusters.infrastructure.cluster.x-k8s.io` and
`virtualcontrolplanes.controlplane.cluster.x-k8s.io`.
