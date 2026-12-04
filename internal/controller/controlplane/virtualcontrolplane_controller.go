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
	"errors"
	"fmt"
	"strings"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	kerrors "k8s.io/apimachinery/pkg/util/errors"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/recorder"

	controlplanev1alpha1 "github.com/salasberryfin/cluster-api-provider-virtual/api/controlplane/v1alpha1"
	"github.com/salasberryfin/cluster-api-provider-virtual/internal/engines"

	clusterv1 "sigs.k8s.io/cluster-api/api/core/v1beta2"
	"sigs.k8s.io/cluster-api/util"
	"sigs.k8s.io/cluster-api/util/conditions"
	"sigs.k8s.io/cluster-api/util/finalizers"
	"sigs.k8s.io/cluster-api/util/patch"
)

// VirtualControlPlaneReconciler reconciles a VirtualControlPlane object
type VirtualControlPlaneReconciler struct {
	client.Client
	Scheme   *runtime.Scheme
	Engines  map[string]engines.Engine
	Recorder recorder.EventRecorder
}

// +kubebuilder:rbac:groups=controlplane.cluster.x-k8s.io,resources=virtualcontrolplanes,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=controlplane.cluster.x-k8s.io,resources=virtualcontrolplanes/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=controlplane.cluster.x-k8s.io,resources=virtualcontrolplanes/finalizers,verbs=update
// +kubebuilder:rbac:groups=cluster.x-k8s.io,resources=clusters;clusters/status,verbs=get;list;watch

// The rules below let this provider install the virtual cluster's chart with its own identity:
// the API server refuses to create a Role that grants more than its author holds, so the
// installer must already hold everything the chart's Role and ClusterRole delegate.
// Helm applies chart objects with server-side apply (patch), reads them before
// upgrading (get) and deletes them on uninstall; its release state lives in Secrets.
// +kubebuilder:rbac:groups="",resources=namespaces,verbs=create;patch
// +kubebuilder:rbac:groups="",resources=serviceaccounts,verbs=get;create;patch;delete
// +kubebuilder:rbac:groups="",resources=secrets;configmaps;services;endpoints;pods;persistentvolumeclaims;pods/attach;pods/exec;pods/portforward,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups="",resources=pods/status;pods/ephemeralcontainers;pods/resize,verbs=update;patch
// +kubebuilder:rbac:groups="",resources=pods/log,verbs=get;list;watch
// +kubebuilder:rbac:groups="",resources=events,verbs=get;list;watch;create
// +kubebuilder:rbac:groups="",resources=persistentvolumes,verbs=get;list
// +kubebuilder:rbac:groups=events.k8s.io,resources=events,verbs=get;list;watch;create
// +kubebuilder:rbac:groups=apps,resources=statefulsets,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=apps,resources=replicasets;deployments,verbs=get;list;watch;update;patch
// +kubebuilder:rbac:groups=discovery.k8s.io,resources=endpointslices,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=coordination.k8s.io,resources=leases,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=snapshot.storage.k8s.io,resources=volumesnapshotclasses,verbs=get;list
// +kubebuilder:rbac:groups=snapshot.storage.k8s.io,resources=volumesnapshots;volumesnapshotcontents,verbs=get;list;create;update;patch;delete
// +kubebuilder:rbac:groups=rbac.authorization.k8s.io,resources=roles;rolebindings;clusterroles;clusterrolebindings,verbs=get;create;patch;delete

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

	eng, ok := r.Engines[virtualControlPlane.Spec.Engine.Name]
	if !ok {
		conditions.Set(virtualControlPlane, metav1.Condition{
			Type:    clusterv1.ReadyCondition,
			Status:  metav1.ConditionFalse,
			Reason:  "UnknownEngine",
			Message: fmt.Sprintf("No engine named %q", virtualControlPlane.Spec.Engine.Name),
		})

		return ctrl.Result{}, nil
	}

	log.Info("Reconciling virtual control plane", "engine", virtualControlPlane.Spec.Engine.Name)

	if err := eng.Install(ctx, virtualControlPlane.Spec, cluster); err != nil {
		log.Error(err, "Failed to install virtual control plane", "engine", virtualControlPlane.Spec.Engine.Name)

		reason := "InstallFailed"
		if strings.Contains(err.Error(), "values") {
			reason = "InvalidEngineValues"
		}

		conditions.Set(virtualControlPlane, metav1.Condition{
			Type:    clusterv1.ReadyCondition,
			Status:  metav1.ConditionFalse,
			Reason:  reason,
			Message: err.Error(),
		})
		r.Recorder.Eventf(virtualControlPlane, nil, corev1.EventTypeWarning, reason, "Install", err.Error())

		return ctrl.Result{}, err
	}

	status, err := eng.Status(ctx, cluster)
	if err != nil {
		if errors.Is(err, engines.ErrNotReady) {
			log.Info("Virtual control plane is not ready yet", "engine", virtualControlPlane.Spec.Engine.Name)
			conditions.Set(virtualControlPlane, metav1.Condition{
				Type:    clusterv1.ReadyCondition,
				Status:  metav1.ConditionFalse,
				Reason:  "ControlPlaneNotReady",
				Message: "Engine has not published its kubeconfig yet",
			})

			return ctrl.Result{RequeueAfter: 30 * time.Second}, nil
		}

		log.Error(err, "Failed to get virtual control plane status", "engine", virtualControlPlane.Spec.Engine.Name)

		return ctrl.Result{}, err
	}

	virtualControlPlane.Spec.ControlPlaneEndpoint = status.Endpoint
	virtualControlPlane.Status.Initialization.ControlPlaneInitialized = new(true)

	if err := r.ensureKubeconfigSecret(ctx, cluster, status.Kubeconfig); err != nil {
		log.Error(err, "Failed to create kubeconfig secret", "cluster", cluster.Name, "namespace", cluster.Namespace)

		return ctrl.Result{}, err
	}
	conditions.Set(virtualControlPlane, metav1.Condition{
		Type:   clusterv1.ReadyCondition,
		Status: metav1.ConditionTrue,
		Reason: "ControlPlaneReady",
	})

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

func (r *VirtualControlPlaneReconciler) ensureKubeconfigSecret(ctx context.Context, cluster *clusterv1.Cluster, kubeconfig []byte) error {
	s := &corev1.Secret{
		Name:      cluster.Name + "-kubeconfig",
		Namespace: cluster.Namespace,
	}

	_, err := controllerutil.CreateOrUpdate(ctx, r.Client, s, func() error {
		s.Labels = map[string]string{clusterv1.ClusterNameLabel: cluster.Name}
		s.Data = map[string][]byte{"value": kubeconfig}

		return nil
	})

	return err
}

// SetupWithManager sets up the controller with the Manager.
func (r *VirtualControlPlaneReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&controlplanev1alpha1.VirtualControlPlane{}).
		Watches(&clusterv1.Cluster{}, handler.EnqueueRequestsFromMapFunc(r.clusterToVirtualControlPlane)).
		Named("controlplane-virtualcontrolplane").
		Complete(r)
}

func (r *VirtualControlPlaneReconciler) clusterToVirtualControlPlane(_ context.Context, obj client.Object) []ctrl.Request {
	cluster, ok := obj.(*clusterv1.Cluster)
	if !ok {
		return nil
	}

	ref := cluster.Spec.ControlPlaneRef
	if ref.IsDefined() && ref.Kind == "VirtualControlPlane" {
		return []ctrl.Request{{Namespace: cluster.Namespace, Name: ref.Name}}
	}

	return nil
}
