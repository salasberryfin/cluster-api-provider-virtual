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

package controller

import (
	"context"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	clusterv1 "sigs.k8s.io/cluster-api/api/core/v1beta2"
	"sigs.k8s.io/cluster-api/util/conditions"

	infrastructurev1alpha1 "github.com/salasberryfin/cluster-api-provider-virtual/api/infrastructure/v1alpha1"
)

// use a fake client instead of env test for simplicity
// TODO: consider using envtest and installing the Cluster CRD for a more realistic environment (see how cluster-api-provider-vsphere does it).

func newScheme() *runtime.Scheme {
	scheme := runtime.NewScheme()

	Expect(clientgoscheme.AddToScheme(scheme)).To(Succeed())
	Expect(clusterv1.AddToScheme(scheme)).To(Succeed())
	Expect(infrastructurev1alpha1.AddToScheme(scheme)).To(Succeed())

	return scheme
}

func newReconciler(objs ...client.Object) (*VirtualClusterReconciler, client.Client) {
	scheme := newScheme()

	fakeClient := fake.NewClientBuilder().
		WithScheme(scheme).
		WithObjects(objs...).
		WithStatusSubresource(&infrastructurev1alpha1.VirtualCluster{}).
		Build()

	return &VirtualClusterReconciler{Client: fakeClient, Scheme: scheme}, fakeClient
}

var _ = Describe("VirtualCluster Controller", func() {
	const (
		resourceName      = "test-resource"
		clusterName       = "test-cluster"
		resourceNamespace = "default"
	)

	ctx := context.Background()
	typeNamespacedName := types.NamespacedName{Name: resourceName, Namespace: resourceNamespace}

	newObjects := func() (*clusterv1.Cluster, *infrastructurev1alpha1.VirtualCluster) {
		cluster := &clusterv1.Cluster{
			Name:      clusterName,
			Namespace: resourceNamespace,
			Spec: clusterv1.ClusterSpec{
				InfrastructureRef: clusterv1.ContractVersionedObjectReference{
					APIGroup: infrastructurev1alpha1.GroupVersion.Group,
					Kind:     "VirtualCluster",
					Name:     resourceName,
				},
			},
		}

		virtualCluster := &infrastructurev1alpha1.VirtualCluster{
			Name:      resourceName,
			Namespace: resourceNamespace,
			Spec:      infrastructurev1alpha1.VirtualClusterSpec{},
		}

		// The core Cluster controller sets this ownerRef via spec.infrastructureRef.
		Expect(controllerutil.SetOwnerReference(cluster, virtualCluster, newScheme())).To(Succeed())

		return cluster, virtualCluster
	}

	It("should add the finalizer and mark the VirtualCluster ready", func() {
		cluster, virtualCluster := newObjects()
		reconciler, c := newReconciler(cluster, virtualCluster)

		By("reconciling until the VirtualCluster is ready")
		// The first reconcile only adds the finalizer and requeues. Then subsequent reconciles run reconcileNormal.
		Eventually(func(g Gomega) {
			_, err := reconciler.Reconcile(ctx, reconcile.Request{NamespacedName: typeNamespacedName})
			g.Expect(err).NotTo(HaveOccurred())

			updated := &infrastructurev1alpha1.VirtualCluster{}
			g.Expect(c.Get(ctx, typeNamespacedName, updated)).To(Succeed())
			g.Expect(controllerutil.ContainsFinalizer(updated, infrastructurev1alpha1.VirtualClusterFinalizer)).To(BeTrue())
			g.Expect(conditions.IsTrue(updated, infrastructurev1alpha1.VirtualClusterReadyCondition)).To(BeTrue())
			g.Expect(updated.Status.Initialization.Provisioned).NotTo(BeNil())
			g.Expect(*updated.Status.Initialization.Provisioned).To(BeTrue())
		}).Should(Succeed())
	})

	It("should remove the finalizer on deletion", func() {
		cluster, virtualCluster := newObjects()
		reconciler, c := newReconciler(cluster, virtualCluster)

		By("reconciling until the finalizer is added")
		Eventually(func(g Gomega) {
			_, err := reconciler.Reconcile(ctx, reconcile.Request{NamespacedName: typeNamespacedName})
			g.Expect(err).NotTo(HaveOccurred())
			updated := &infrastructurev1alpha1.VirtualCluster{}
			g.Expect(c.Get(ctx, typeNamespacedName, updated)).To(Succeed())
			g.Expect(controllerutil.ContainsFinalizer(updated, infrastructurev1alpha1.VirtualClusterFinalizer)).To(BeTrue())
		}).Should(Succeed())

		By("marking the VirtualCluster for deletion")
		toDelete := &infrastructurev1alpha1.VirtualCluster{}
		Expect(c.Get(ctx, typeNamespacedName, toDelete)).To(Succeed())
		Expect(c.Delete(ctx, toDelete)).To(Succeed())

		By("reconciling the deletion once — reconcileDelete removes the finalizer in a single pass")
		// No early return on the delete path, so one Reconcile is deterministic.
		// The deferred status patch then fails with a wrapped NotFound because
		// the object is already gone, which is expected.
		_, err := reconciler.Reconcile(ctx, reconcile.Request{NamespacedName: typeNamespacedName})
		if err != nil {
			Expect(err.Error()).To(ContainSubstring("not found"))
		}

		By("verifying the object was deleted")
		updated := &infrastructurev1alpha1.VirtualCluster{}
		Expect(apierrors.IsNotFound(c.Get(ctx, typeNamespacedName, updated))).To(BeTrue())
	})
})
