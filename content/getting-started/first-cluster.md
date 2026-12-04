---
title: "Your first virtual cluster"
weight: 2
---

# Your first virtual cluster

The repository ships ready-made cluster templates in the `templates/`
directory. The simplest one creates a single-node virtual cluster using the
vcluster engine.

## Generate the manifests

From the root of the repository:

```shell
clusterctl generate cluster my-cluster \
  --from templates/cluster-template-virtual.yaml > my-cluster.yaml
```

Set the Kubernetes version if you want something other than the default:

```shell
KUBERNETES_VERSION=v1.36.0 clusterctl generate cluster my-cluster \
  --from templates/cluster-template-virtual.yaml > my-cluster.yaml
```

## Apply

```shell
kubectl apply -f my-cluster.yaml
```

## Watch it come up

```shell
kubectl get cluster,virtualcontrolplane,virtualcluster
```

The `VirtualControlPlane` becomes ready once the vcluster pod is running and
has published its kubeconfig. This usually takes a minute or two.

## Get the kubeconfig

Cluster API stores the workload cluster kubeconfig in a secret named
`<cluster-name>-kubeconfig`:

```shell
clusterctl get kubeconfig my-cluster > my-cluster.kubeconfig
kubectl --kubeconfig my-cluster.kubeconfig get nodes
```

## Clean up

```shell
kubectl delete -f my-cluster.yaml
```

Deleting the `Cluster` cascades to the `VirtualControlPlane` and
`VirtualCluster`, and the provider removes the vcluster release from the
management cluster.
