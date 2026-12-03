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

// Package controller contains the infrastructure reconciler logic.
package controller

import (
	"context"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	kerrors "k8s.io/apimachinery/pkg/util/errors"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	logf "sigs.k8s.io/controller-runtime/pkg/log"

	clusterv1 "sigs.k8s.io/cluster-api/api/core/v1beta2"
	"sigs.k8s.io/cluster-api/util"
	"sigs.k8s.io/cluster-api/util/annotations"
	"sigs.k8s.io/cluster-api/util/conditions"
	"sigs.k8s.io/cluster-api/util/finalizers"
	"sigs.k8s.io/cluster-api/util/patch"

	infrav1alpha1 "github.com/salasberryfin/cluster-api-provider-virtual/api/infrastructure/v1alpha1"
)

// VirtualClusterReconciler reconciles a VirtualCluster object
type VirtualClusterReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

// +kubebuilder:rbac:groups=infrastructure.cluster.x-k8s.io,resources=virtualclusters,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=infrastructure.cluster.x-k8s.io,resources=virtualclusters/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=infrastructure.cluster.x-k8s.io,resources=virtualclusters/finalizers,verbs=update
// +kubebuilder:rbac:groups=cluster.x-k8s.io,resources=clusters;clusters/status,verbs=get;list;watch

func (r *VirtualClusterReconciler) Reconcile(ctx context.Context, req ctrl.Request) (_ ctrl.Result, rerr error) {
	log := logf.FromContext(ctx)

	virtualCluster := &infrav1alpha1.VirtualCluster{}
	if err := r.Get(ctx, req.NamespacedName, virtualCluster); err != nil {
		log.Info("Unable to fetch VirtualCluster", "name", req.NamespacedName, "error", err)

		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	log.Info("Reconciling VirtualCluster", "name", virtualCluster.Name, "namespace", virtualCluster.Namespace)

	if annotations.IsExternallyManaged(virtualCluster) {
		log.Info("VirtualCluster is externally managed, skipping reconciliation", "name", virtualCluster.Name, "namespace", virtualCluster.Namespace)

		return ctrl.Result{}, nil
	}

	cluster, err := util.GetOwnerCluster(ctx, r.Client, virtualCluster.ObjectMeta)
	if err != nil {
		return ctrl.Result{}, err
	}

	if cluster == nil {
		log.Info("Cluster controller has not yet set OwnerRef", "name", virtualCluster.Name, "namespace", virtualCluster.Namespace)

		return ctrl.Result{}, nil
	}

	// first, set the virtual cluster's finalizer to prevent orphaned resources.
	// when the finalizer is first added, the virtual cluster will be requeued for reconciliation.
	if added, err := finalizers.EnsureFinalizer(ctx, r.Client, virtualCluster, infrav1alpha1.VirtualClusterFinalizer); err != nil || added {
		return ctrl.Result{}, err
	}

	// Initialize the patch helper
	patchHelper, err := patch.NewHelper(virtualCluster, r.Client)
	if err != nil {
		return ctrl.Result{}, err
	}

	// Always attempt to Patch the VirtualCluster object and status after each reconciliation.
	defer func() {
		if err := r.patchVirtualCluster(ctx, patchHelper, virtualCluster); err != nil {
			rerr = kerrors.NewAggregate([]error{rerr, err})
		}
	}()

	if !virtualCluster.DeletionTimestamp.IsZero() {
		return r.reconcileDelete(ctx, virtualCluster)
	}

	return r.reconcileNormal(ctx, virtualCluster, cluster)
}

func (r *VirtualClusterReconciler) reconcileNormal(_ context.Context, virtualCluster *infrav1alpha1.VirtualCluster, _ *clusterv1.Cluster) (ctrl.Result, error) {
	// reconcile provider-specific infra: nothing to do on a virtual cluster.

	// TODO: record load balancer hostname and port in spec.controlPlaneEndpoint?

	// Mark the virtual cluster ready
	virtualCluster.Status.Initialization.Provisioned = new(true)
	conditions.Set(virtualCluster, metav1.Condition{
		Type:   infrav1alpha1.VirtualClusterReadyCondition,
		Status: metav1.ConditionTrue,
		Reason: infrav1alpha1.VirtualClusterReadyReason,
	})

	return ctrl.Result{}, nil
}

func (r *VirtualClusterReconciler) reconcileDelete(ctx context.Context, virtualCluster *infrav1alpha1.VirtualCluster) (ctrl.Result, error) {
	log := logf.FromContext(ctx)

	log.Info("VirtualCluster is marked for deletion", "name", virtualCluster.Name, "namespace", virtualCluster.Namespace)

	// there's no cluster infrastructure, so the controller simply removes the finalized to allow the deletion to proceed.
	if controllerutil.RemoveFinalizer(virtualCluster, infrav1alpha1.VirtualClusterFinalizer) {
		if err := r.Update(ctx, virtualCluster); err != nil {
			return ctrl.Result{}, err
		}
	}

	return ctrl.Result{}, nil
}

func (r *VirtualClusterReconciler) patchVirtualCluster(ctx context.Context, patchHelper *patch.Helper, virtualCluster *infrav1alpha1.VirtualCluster) error {
	// patch the object
	// NOTE: investigate condition setting
	return patchHelper.Patch(ctx, virtualCluster)
}

// SetupWithManager sets up the controller with the Manager.
func (r *VirtualClusterReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&infrav1alpha1.VirtualCluster{}).
		Named("virtualcluster").
		Complete(r)
}
