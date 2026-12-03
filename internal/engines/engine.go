package engines

import (
	"context"
	"errors"

	controlplanev1alpha1 "github.com/salasberryfin/cluster-api-provider-virtual/api/controlplane/v1alpha1"

	clusterv1 "sigs.k8s.io/cluster-api/api/core/v1beta2"
)

var (
	// ErrNotReady means the engine is not ready to provide a status yet.
	ErrNotReady = errors.New("not ready")
	// ErrInvalidSpec means the user's spec is wrong.
	ErrInvalidSpec = errors.New("invalid spec")
)

type Engine interface {
	// Create the virtual cluster described by the spec.
	// Called repeatedly; must be safe to repeat.
	Install(ctx context.Context, spec controlplanev1alpha1.VirtualControlPlaneSpec, cluster *clusterv1.Cluster) error

	// Is it up? Where? Give me the keys.
	Status(ctx context.Context, cluster *clusterv1.Cluster) (*Status, error)

	// Remove every trace of it.
	Uninstall(ctx context.Context, cluster *clusterv1.Cluster) error
}

type Status struct {
	Ready      bool
	Endpoint   clusterv1.APIEndpoint
	Kubeconfig []byte
}
