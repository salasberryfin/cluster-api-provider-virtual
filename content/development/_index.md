---
title: "Development"
weight: 40
---

# Development

## Build and test

The project uses a standard Makefile:

```shell
make build    # compile the providers
make test     # run unit tests (uses envtest with a local etcd + API server)
make lint     # run the linter
```

End-to-end tests run against an isolated [kind](https://kind.sigs.k8s.io)
cluster:

```shell
make test-e2e
```

## Run locally

You can run the controllers against your current cluster with:

```shell
make run
```

For a faster feedback loop, the repository ships a
[Tilt](https://tilt.dev) configuration (`tilt-provider.json`).

## Project layout

```
api/                  API types (VirtualControlPlane, VirtualCluster)
controlplane/         Control plane provider entrypoint
infrastructure/       Infrastructure provider entrypoint
internal/controller/  Reconciliation logic
internal/engines/     Cluster engines (vcluster) and the Helm client
templates/            Sample cluster templates
```
