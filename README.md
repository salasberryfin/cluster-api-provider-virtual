# Cluster API Provider Virtual

### 👋 Welcome! Our [docs](https://salasberryfin.github.io/cluster-api-provider-virtual/) can help you get started and provide in-depth information.

#### Useful links
- [Getting started](https://salasberryfin.github.io/cluster-api-provider-virtual/getting-started/) - install the provider and create your first virtual cluster
- [Cluster templates](https://salasberryfin.github.io/cluster-api-provider-virtual/topics/templates/) - ready-made manifests for basic and HA clusters
- [API reference](https://salasberryfin.github.io/cluster-api-provider-virtual/topics/api/) - `VirtualControlPlane` and `VirtualCluster` resources

## ✨ What is Cluster API Provider Virtual?

Cluster API Provider Virtual (CAPV) is a [Cluster API](https://cluster-api.sigs.k8s.io/) provider that lets you provision **virtual Kubernetes clusters**, clusters whose control plane runs as a pod inside your existing management cluster instead of on dedicated virtual machines.

This makes workload clusters cheap, fast to create, and easy to throw away. Handy for CI, tenant isolation, or running clusters where you can't (or don't want to) spin up VMs.

CAPV ships two providers:

| Provider | Resource | Role |
|---|---|---|
| Control plane | `VirtualControlPlane` | Installs and manages the control plane pod(s) that serve the workload cluster |
| Infrastructure | `VirtualCluster` | Satisfies the Cluster API contract and mirrors the control plane status |

The control plane is run by a pluggable **engine**. The built-in engine is [vcluster](https://www.vcluster.com/), which runs an entire Kubernetes API server inside a single pod.

## 🚀 Quick start

```shell
# 1. Install the providers into your management cluster
clusterctl init \
  --control-plane github.com/salasberryfin/cluster-api-provider-virtual/controlplane@latest \
  --infrastructure github.com/salasberryfin/cluster-api-provider-virtual/infrastructure@latest

# 2. Create your first virtual cluster
clusterctl generate cluster my-cluster \
  --from templates/cluster-template-virtual.yaml > my-cluster.yaml
kubectl apply -f my-cluster.yaml

# 3. Get the kubeconfig
clusterctl get kubeconfig my-cluster > my-cluster.kubeconfig
kubectl --kubeconfig my-cluster.kubeconfig get nodes
```

See the [first cluster guide](https://salasberryfin.github.io/cluster-api-provider-virtual/getting-started/first-cluster/) for the full walkthrough.

## 🤗 Community, discussion, contribution, and support

This project is developed in the open. Pull requests and feedback on issues are very welcome, see the [issue tracker](https://github.com/salasberryfin/cluster-api-provider-virtual/issues) if you're unsure where to start.
