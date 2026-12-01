/*
Copyright 2026.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"

	clusterv1 "sigs.k8s.io/cluster-api/api/core/v1beta2"
)

const (
	// VirtualClusterFinalizer is the finalizer used by the VirtualCluster controller to clean up resources.
	VirtualClusterFinalizer = "virtualcluster.infrastructure.cluster.x-k8s.io"
)

const (
	// VirtualClusterReadyCondition is true when the VirtualCluster is fully provisioned and ready.
	VirtualClusterReadyCondition = clusterv1.ReadyCondition

	// VirtualClusterReadyReason surfaces when the VirtualCluster is fully provisioned.
	VirtualClusterReadyReason = clusterv1.ReadyReason

	// VirtualClusterNotReadyReason surfaces when the VirtualCluster is not fully provisioned.
	VirtualClusterNotReadyReason = clusterv1.NotReadyReason

	// VirtualClusterProvisioningReason surfaces when the VirtualCluster readiness is unknown.
	VirtualClusterReadyUnknownReason = clusterv1.ReadyUnknownReason
)

// VirtualClusterSpec defines the desired state of VirtualCluster
// This is required to satisfy the CAPI contract but it is not used to provisioning actual infrastructure.
type VirtualClusterSpec struct {
	// ControlPlaneEndpoint is the endpoint used to communicate with the control plane of the VirtualCluster.
	// +optional
	ControlPlaneEndpoint APIEndpoint `json:"controlPlaneEndpoint,omitempty,omitzero"`
}

// VirtualClusterStatus defines the observed state of VirtualCluster.
type VirtualClusterStatus struct {
	// conditions represent the current state of the VirtualCluster resource.
	// Each condition has a unique type and reflects the status of a specific aspect of the resource.
	//
	// Standard condition types include:
	// - "Available": the resource is fully functional
	// - "Progressing": the resource is being created or updated
	// - "Degraded": the resource failed to reach or maintain its desired state
	//
	// The status of each condition is one of True, False, or Unknown.
	// +listType=map
	// +listMapKey=type
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`

	// Initialization provides observations of the VirtualCluster initialization process.
	// This is part of the CAPI contract.
	Initialization VirtualClusterInitializationStatus `json:"initialization,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status

// VirtualCluster is the Schema for the virtualclusters API
type VirtualCluster struct {
	metav1.TypeMeta `json:",inline"`

	// metadata is a standard object metadata
	// +optional
	metav1.ObjectMeta `json:"metadata,omitzero"`

	// spec defines the desired state of VirtualCluster
	// +required
	Spec VirtualClusterSpec `json:"spec"`

	// status defines the observed state of VirtualCluster
	// +optional
	Status VirtualClusterStatus `json:"status,omitzero"`
}

// +kubebuilder:object:root=true

// VirtualClusterList contains a list of VirtualCluster
type VirtualClusterList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []VirtualCluster `json:"items"`
}

type VirtualClusterInitializationStatus struct {
	// Provisioned indicates whether the VirtualCluster has been fully provisioned.
	// This is part of the CAPI contract.
	// +optional
	Provisioned *bool `json:"provisioned,omitempty"`
}

// APIEndpoint represents a reachable Kubernetes API endpoint.
// +kubebuilder:validation:MinProperties=1
type APIEndpoint struct {
	// host is the hostname on which the API server is serving.
	// +optional
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=512
	Host string `json:"host,omitempty"`

	// port is the port on which the API server is serving.
	// +optional
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=65535
	Port int32 `json:"port,omitempty"`
}

func (vc *VirtualCluster) GetConditions() []metav1.Condition {
	return vc.Status.Conditions
}

func (vc *VirtualCluster) SetConditions(conditions []metav1.Condition) {
	vc.Status.Conditions = conditions
}

func init() {
	SchemeBuilder.Register(func(s *runtime.Scheme) error {
		s.AddKnownTypes(SchemeGroupVersion, &VirtualCluster{}, &VirtualClusterList{})
		return nil
	})
}
