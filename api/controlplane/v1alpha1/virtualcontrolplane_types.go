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
	// VirtualControlPlaneFinalizer is the finalizer used by the VirtualCluster controller to clean up resources.
	VirtualControlPlaneFinalizer = "virtualcontrolplane.infrastructure.cluster.x-k8s.io"
)

// VirtualControlPlaneSpec defines the desired state of VirtualControlPlane
type VirtualControlPlaneSpec struct {
	// Version is the Kubernetes version of the control plane.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=256
	// +required
	Version string `json:"version"`

	// Engine specifies the type of Virtual cluster engine to use for the control plane and its configuration.
	// +required
	Engine EngineSpec `json:"engine"`

	// controlPlaneEndpoint represents the endpoint used to communicate with the control plane.
	// +optional
	ControlPlaneEndpoint clusterv1.APIEndpoint `json:"controlPlaneEndpoint,omitempty,omitzero"`
}

// VirtualControlPlaneStatus defines the observed state of VirtualControlPlane.
type VirtualControlPlaneStatus struct {
	// conditions represent the current state of the VirtualControlPlane resource.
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

	// initialization provides observations of the VirtualControlPlane initialization process.
	// NOTE: Fields in this struct are part of the Cluster API contract and are used to orchestrate initial Machine provisioning.
	// +optional
	Initialization VirtualControlPlaneInitializationStatus `json:"initialization,omitempty,omitzero"`

	// ObservedGeneration is the latest generation observed by the controller.
	// +optional
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`

	// Replicas is the number of replicas current attached to this ControlPlane Resource.
	Replicas *int32 `json:"replicas,omitempty"`

	// Version represents the minimum Kubernetes version for the control plane machines
	// in the cluster.
	// +optional
	Version string `json:"version,omitempty"`

	// ReadyReplicas is the number of replicas current attached to this ControlPlane Resource and that have Ready Status.
	// +optional
	ReadyReplicas *int32 `json:"readyReplicas,omitempty"`

	// availableReplicas is the number of available replicas targeted by this VirtualControlPlane.
	// A machine is considered available when Machine's Available condition is true.
	// +optional
	AvailableReplicas *int32 `json:"availableReplicas,omitempty"`

	// upToDateReplicas is the number of up-to-date replicas targeted by this VirtualControlPlane.
	// A machine is considered up-to-date when Machine's UpToDate condition is true.
	// +optional
	UpToDateReplicas *int32 `json:"upToDateReplicas,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status

// VirtualControlPlane is the Schema for the virtualcontrolplanes API
type VirtualControlPlane struct {
	metav1.TypeMeta `json:",inline"`

	// metadata is a standard object metadata
	// +optional
	metav1.ObjectMeta `json:"metadata,omitzero"`

	// spec defines the desired state of VirtualControlPlane
	// +required
	Spec VirtualControlPlaneSpec `json:"spec"`

	// status defines the observed state of VirtualControlPlane
	// +optional
	Status VirtualControlPlaneStatus `json:"status,omitzero"`
}

type EngineSpec struct {
	// Name selects the engine (e.g. "vcluster"). Unknown names fail
	// at reconcile time with an InvalidSpec condition. Immutable
	// after creation; enforced by the controller against
	// status.engineName.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=63
	Name string `json:"name"`

	// Version of the engine artifact (for vcluster: the Helm chart
	// version). Empty means "the provider's pinned default", resolved
	// at install and recorded in status.engineVersion. Never "latest".
	// +optional
	// +kubebuilder:validation:MinLength=1
	Version string `json:"version,omitempty"`

	// Values is the engine's own configuration, a YAML document in
	// the engine's schema. Opaque to this CRD; the engine parses and
	// validates it. No credentials inline: this field is plaintext
	// in etcd.
	// +optional
	// +kubebuilder:validation:MaxLength=65536
	Values string `json:"values,omitempty"`
}

// +kubebuilder:object:root=true

// VirtualControlPlaneList contains a list of VirtualControlPlane
type VirtualControlPlaneList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []VirtualControlPlane `json:"items"`
}

type VirtualControlPlaneInitializationStatus struct {
	// ControlPlaneInitialized indicates whether the VirtualControlPlane has been fully provisioned.
	// This is part of the CAPI contract.
	// +optional
	ControlPlaneInitialized *bool `json:"controlPlaneInitialized,omitempty"`
}

func (in *VirtualControlPlane) GetConditions() []metav1.Condition {
	return in.Status.Conditions
}

func (in *VirtualControlPlane) SetConditions(conditions []metav1.Condition) {
	in.Status.Conditions = conditions
}

func init() {
	SchemeBuilder.Register(func(s *runtime.Scheme) error {
		s.AddKnownTypes(SchemeGroupVersion, &VirtualControlPlane{}, &VirtualControlPlaneList{})
		return nil
	})
}
