# cluster-api-provider-virtual

The `cluster-api-provider-virtual` lets you provision virtual Kubernetes clusters using Cluster API. It is a fully compliant CAPI provider that's formed by:

- **CAPVIRT**: control plane provider for virtual clusters.

A virtual cluster consists of a control plane pod/s in the CAPI management cluster that serves the workload cluster.

- **CAPVIRTINFRA**: infrastructure provider for virtual clusters.

To satisfy the CAPI contract, every cluster must have a reference to an infrastructure cluster. In the context of virtual cluster, this provider is exclusively used to satisfy the API contract and set mirror the status of the control plane.
