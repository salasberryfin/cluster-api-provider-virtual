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

// Package controlplane contains the control plane reconciler logic.
package controlplane

import (
	"context"

	"k8s.io/apimachinery/pkg/runtime"
	kerrors "k8s.io/apimachinery/pkg/util/errors"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	logf "sigs.k8s.io/controller-runtime/pkg/log"

	controlplanev1alpha1 "github.com/salasberryfin/cluster-api-provider-virtual/api/controlplane/v1alpha1"
	"github.com/salasberryfin/cluster-api-provider-virtual/internal/engines"

	clusterv1 "sigs.k8s.io/cluster-api/api/core/v1beta2"
	"sigs.k8s.io/cluster-api/util"
	"sigs.k8s.io/cluster-api/util/finalizers"
	"sigs.k8s.io/cluster-api/util/patch"
)

// VirtualControlPlaneReconciler reconciles a VirtualControlPlane object
type VirtualControlPlaneReconciler struct {
	client.Client
	Scheme  *runtime.Scheme
	Engines map[string]engines.Engine
}

// +kubebuilder:rbac:groups=controlplane.cluster.x-k8s.io,resources=virtualcontrolplanes,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=controlplane.cluster.x-k8s.io,resources=virtualcontrolplanes/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=controlplane.cluster.x-k8s.io,resources=virtualcontrolplanes/finalizers,verbs=update
// +kubebuilder:rbac:groups=cluster.x-k8s.io,resources=clusters;clusters/status,verbs=get;list;watch
// +kubebuilder:rbac:groups="",resources=secrets,verbs=get

// Reconcile is part of the main kubernetes reconciliation loop which aims to
// move the current state of the cluster closer to the desired state.
func (r *VirtualControlPlaneReconciler) Reconcile(ctx context.Context, req ctrl.Request) (_ ctrl.Result, rerr error) {
	log := logf.FromContext(ctx)

	virtualControlPlane := &controlplanev1alpha1.VirtualControlPlane{}
	if err := r.Get(ctx, req.NamespacedName, virtualControlPlane); err != nil {
		log.Info("Unable to fetch VirtualControlPlane", "name", req.NamespacedName, "error", err)

		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	log.Info("Reconciling VirtualControlPlane", "namespace", req.Namespace, "name", req.Name)

	cluster, err := util.GetOwnerCluster(ctx, r.Client, virtualControlPlane.ObjectMeta)
	if err != nil {
		return ctrl.Result{}, err
	}

	if cluster == nil {
		log.Info("Owner Cluster not found for VirtualControlPlane", "namespace", req.Namespace, "name", req.Name)

		return ctrl.Result{}, nil
	}

	// first, set the virtual control plane's finalizer to prevent orphaned resources.
	// when the finalizer is first added, the virtual control plane will be requeued for reconciliation.
	if added, err := finalizers.EnsureFinalizer(ctx, r.Client, virtualControlPlane, controlplanev1alpha1.VirtualControlPlaneFinalizer); err != nil || added {
		return ctrl.Result{}, err
	}

	// Initialize the patch helper
	patchHelper, err := patch.NewHelper(virtualControlPlane, r.Client)
	if err != nil {
		return ctrl.Result{}, err
	}

	// Always attempt to Patch the VirtualControlPlane object and status after each reconciliation.
	defer func() {
		if err := r.patchVirtualControlPlane(ctx, patchHelper, virtualControlPlane); err != nil {
			rerr = kerrors.NewAggregate([]error{rerr, err})
		}
	}()

	engineName := virtualControlPlane.Spec.Engine.Name
	if !virtualControlPlane.DeletionTimestamp.IsZero() {
		err := r.Engines[engineName].Uninstall(ctx, cluster)
		if err != nil {
			log.Error(err, "Failed to uninstall virtual control plane", "engine", engineName)

			return ctrl.Result{}, err
		}

		return r.reconcileDelete(ctx, virtualControlPlane)
	}

	return r.reconcileNormal(ctx, virtualControlPlane, cluster)
}

func (r *VirtualControlPlaneReconciler) reconcileNormal(ctx context.Context, virtualControlPlane *controlplanev1alpha1.VirtualControlPlane, cluster *clusterv1.Cluster) (ctrl.Result, error) {
	log := logf.FromContext(ctx)

	if !ptr.Deref(cluster.Status.Initialization.InfrastructureProvisioned, false) {
		// TODO: condition setting
		log.Info("Cluster infrastructure is not ready yet", "cluster", cluster.Name, "namespace", cluster.Namespace)

		return ctrl.Result{}, nil
	}

	eng := r.Engines[virtualControlPlane.Spec.Engine.Name]
	log.Info("Infrastructure is now ready, reconciling virtual control plane", "engine", virtualControlPlane.Spec.Engine.Name)

	// TODO: check control plane status via engine.Status()
	status, err := eng.Status(ctx, cluster)
	if err != nil {
		if err == engines.ErrNotReady {
			log.Info("Virtual control plane is not ready yet", "engine", virtualControlPlane.Spec.Engine.Name)

			return ctrl.Result{}, nil
		}

		log.Error(err, "Failed to get virtual control plane status", "engine", virtualControlPlane.Spec.Engine.Name)

		return ctrl.Result{}, err
	}

	// TODO: set controlPlaneEndpoint
	virtualControlPlane.Spec.ControlPlaneEndpoint = status.Endpoint

	// Reconcile VirtualControlPlane

	// TODO: call engine.Install() to create the virtual control plane
	if err := eng.Install(ctx, virtualControlPlane.Spec, cluster); err != nil {
		log.Error(err, "Failed to install virtual control plane", "engine", virtualControlPlane.Spec.Engine.Name)

		return ctrl.Result{}, err
	}

	// TODO: if control plane is initialized: set status.initialized to true

	// TODO: if control plane is reachable: set status.ready to true
	// else: status.ready to false

	return ctrl.Result{}, nil
}

// TODO: implement reconcileDelete for VirtualControlPlane
func (r *VirtualControlPlaneReconciler) reconcileDelete(ctx context.Context, virtualControlPlane *controlplanev1alpha1.VirtualControlPlane) (ctrl.Result, error) {
	log := logf.FromContext(ctx)

	log.Info("VirtualControlPlane is marked for deletion", "name", virtualControlPlane.Name, "namespace", virtualControlPlane.Namespace)

	// the engine will take care of removing the cluster control plane.
	// we now remove the finalizer for the object to be cleaned up.
	if controllerutil.RemoveFinalizer(virtualControlPlane, controlplanev1alpha1.VirtualControlPlaneFinalizer) {
		if err := r.Update(ctx, virtualControlPlane); err != nil {
			return ctrl.Result{}, err
		}
	}

	return ctrl.Result{}, nil
}

func (r *VirtualControlPlaneReconciler) patchVirtualControlPlane(ctx context.Context, patchHelper *patch.Helper, virtualControlPlane *controlplanev1alpha1.VirtualControlPlane) error {
	// patch the object
	// NOTE: investigate condition setting
	return patchHelper.Patch(ctx, virtualControlPlane)
}

// SetupWithManager sets up the controller with the Manager.
func (r *VirtualControlPlaneReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&controlplanev1alpha1.VirtualControlPlane{}).
		Named("controlplane-virtualcontrolplane").
		Complete(r)
}
