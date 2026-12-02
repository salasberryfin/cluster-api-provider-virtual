package vcluster

import (
	"context"

	controlplanev1alpha1 "github.com/salasberryfin/cluster-api-provider-virtual/api/controlplane/v1alpha1"
	"github.com/salasberryfin/cluster-api-provider-virtual/internal/engines"
	"k8s.io/client-go/rest"
	clusterv1 "sigs.k8s.io/cluster-api/api/core/v1beta2"
)

var VClusterHelmRepository = "https://charts.loft.sh"

type VClusterEngine struct {
	kubeConfig *rest.Config
	chartRepo  string
}

func New(config *rest.Config, repo string) engines.Engine {
	return &VClusterEngine{
		kubeConfig: config,
		chartRepo:  repo,
	}
}

func (e *VClusterEngine) Install(ctx context.Context, spec controlplanev1alpha1.VirtualControlPlaneSpec, cluster clusterv1.Cluster) error {
	return engines.ErrInvalidSpec
}

func (e *VClusterEngine) Status(ctx context.Context, cluster clusterv1.Cluster) (*engines.Status, error) {
	return nil, engines.ErrNotReady
}

func (e *VClusterEngine) Uninstall(ctx context.Context, cluster clusterv1.Cluster) error {
	return nil
}
