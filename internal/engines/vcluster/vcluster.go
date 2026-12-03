package vcluster

import (
	"context"
	"fmt"
	"net/url"
	"strconv"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
	clusterv1 "sigs.k8s.io/cluster-api/api/core/v1beta2"
	"sigs.k8s.io/yaml"

	controlplanev1alpha1 "github.com/salasberryfin/cluster-api-provider-virtual/api/controlplane/v1alpha1"
	"github.com/salasberryfin/cluster-api-provider-virtual/internal/engines"
	"github.com/salasberryfin/cluster-api-provider-virtual/internal/engines/helm"
)

var VClusterHelmRepository = "https://charts.loft.sh"

const (
	// chartName is the vcluster chart in the Loft Helm repository.
	chartName = "vcluster"

	// kubeconfigKey is the secret key holding the virtual cluster's kubeconfig.
	kubeconfigKey = "config"
)

type VClusterEngine struct {
	kubeConfig *rest.Config
	chartRepo  string
}

func New(config *rest.Config, chartRepoURL string) engines.Engine {
	return &VClusterEngine{
		kubeConfig: config,
		chartRepo:  chartRepoURL,
	}
}

// Install applies the vcluster Helm chart to the management cluster.
// The release and its namespace are named after the workload cluster.
func (e *VClusterEngine) Install(ctx context.Context, spec controlplanev1alpha1.VirtualControlPlaneSpec, cluster *clusterv1.Cluster) error {
	client, err := helm.NewClient(e.kubeConfig, cluster.Name)
	if err != nil {
		return err
	}

	values, err := chartValues(spec.Engine.Values, cluster.Name)
	if err != nil {
		return err
	}

	return client.InstallOrUpgrade(ctx, helm.InstallOptions{
		ChartName:   chartName,
		RepoURL:     e.chartRepo,
		Version:     spec.Engine.Version,
		ReleaseName: cluster.Name,
		Namespace:   cluster.Name,
		Values:      values,
	})
}

// Status reads the kubeconfig vcluster publishes for the virtual cluster and
// reports where its API server listens. vcluster only writes that kubeconfig
// once the control plane is up, so its presence is what "ready" means here.
func (e *VClusterEngine) Status(ctx context.Context, cluster *clusterv1.Cluster) (*engines.Status, error) {
	client, err := kubernetes.NewForConfig(e.kubeConfig)
	if err != nil {
		return nil, err
	}

	return status(ctx, client, cluster.Name)
}

// status belongs to the "vcluster" release named name, living in the namespace
// of the same name.
func status(ctx context.Context, client kubernetes.Interface, name string) (*engines.Status, error) {
	secret, err := client.CoreV1().Secrets(name).Get(ctx, "vc-"+name, metav1.GetOptions{})
	if apierrors.IsNotFound(err) {
		return nil, engines.ErrNotReady
	}

	if err != nil {
		return nil, err
	}

	kubeconfig := secret.Data[kubeconfigKey]
	if len(kubeconfig) == 0 {
		return nil, engines.ErrNotReady
	}

	endpoint, err := apiEndpoint(kubeconfig)
	if err != nil {
		return nil, err
	}

	return &engines.Status{Ready: true, Endpoint: endpoint, Kubeconfig: kubeconfig}, nil
}

// Uninstall removes the vcluster Helm release from the management cluster.
func (e *VClusterEngine) Uninstall(ctx context.Context, cluster *clusterv1.Cluster) error {
	client, err := helm.NewClient(e.kubeConfig, cluster.Name)
	if err != nil {
		return err
	}

	return client.Uninstall(cluster.Name)
}

// chartValues returns the user's values, with the exported kubeconfig pointing
// at the vcluster service DNS name. Without that, vcluster exports its localhost
// default, which only works behind a port-forward. The short service DNS name is
// used because it is one of the SANs on vcluster's API server certificate.
func chartValues(engineValues, name string) (map[string]any, error) {
	values := map[string]any{}

	if engineValues != "" {
		if err := yaml.Unmarshal([]byte(engineValues), &values); err != nil {
			return nil, fmt.Errorf("invalid engine values: %w", err)
		}
	}

	export, _ := values["exportKubeConfig"].(map[string]any)
	if export == nil {
		export = map[string]any{}
	}

	if server, _ := export["server"].(string); server == "" {
		export["server"] = fmt.Sprintf("https://%s.%s:443", name, name)
	}

	values["exportKubeConfig"] = export

	return values, nil
}

// apiEndpoint turns the server URL of a kubeconfig into a Cluster API endpoint.
func apiEndpoint(kubeconfig []byte) (clusterv1.APIEndpoint, error) {
	config, err := clientcmd.RESTConfigFromKubeConfig(kubeconfig)
	if err != nil {
		return clusterv1.APIEndpoint{}, err
	}

	server, err := url.Parse(config.Host)
	if err != nil {
		return clusterv1.APIEndpoint{}, err
	}

	port := 443
	if p := server.Port(); p != "" {
		if port, err = strconv.Atoi(p); err != nil {
			return clusterv1.APIEndpoint{}, err
		}
	}

	return clusterv1.APIEndpoint{Host: server.Hostname(), Port: int32(port)}, nil
}
