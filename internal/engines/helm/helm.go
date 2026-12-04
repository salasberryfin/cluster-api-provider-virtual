// Package helm is a minimal Helm client built on the official Helm SDK.
// Engines use it to install and uninstall their charts.
package helm

import (
	"context"
	"fmt"

	"helm.sh/helm/v4/pkg/action"
	chartutil "helm.sh/helm/v4/pkg/chart/common/util"
	"helm.sh/helm/v4/pkg/chart/loader"
	"helm.sh/helm/v4/pkg/cli"
	"helm.sh/helm/v4/pkg/kube"
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/client-go/discovery"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/restmapper"
	"k8s.io/client-go/tools/clientcmd"
	clientcmdapi "k8s.io/client-go/tools/clientcmd/api"
)

// InstallOptions describes a chart installation.
type InstallOptions struct {
	ChartName   string // chart name, e.g. "vcluster"
	RepoURL     string // Helm repository URL
	Version     string // chart version; empty means latest
	ReleaseName string
	Namespace   string
	Values      map[string]any // chart values; may be nil
}

// Client runs Helm actions against a cluster.
type Client struct {
	actionConfig *action.Configuration
}

// NewClient returns a Helm client for the given cluster, scoped to namespace.
func NewClient(restConfig *rest.Config, namespace string) (*Client, error) {
	actionConfig := new(action.Configuration)
	if err := actionConfig.Init(&restClientGetter{config: restConfig, namespace: namespace}, namespace, "secret"); err != nil {
		return nil, err
	}
	return &Client{actionConfig: actionConfig}, nil
}

// InstallOrUpgrade installs the chart, or upgrades it if the release already exists.
func (c *Client) InstallOrUpgrade(ctx context.Context, opts InstallOptions) error {
	chartPathOptions := &action.ChartPathOptions{RepoURL: opts.RepoURL, Version: opts.Version}
	chartPath, err := chartPathOptions.LocateChart(opts.ChartName, cli.New())
	if err != nil {
		return err
	}
	chart, err := loader.Load(chartPath)
	if err != nil {
		return err
	}

	if err := chartutil.ValidateAgainstSchema(chart, opts.Values); err != nil {
		return fmt.Errorf("invalid chart values: %w", err)
	}

	if _, err := action.NewGet(c.actionConfig).Run(opts.ReleaseName); err == nil {
		upgrade := action.NewUpgrade(c.actionConfig)
		upgrade.Namespace = opts.Namespace
		upgrade.WaitStrategy = kube.HookOnlyStrategy
		_, err = upgrade.RunWithContext(ctx, opts.ReleaseName, chart, opts.Values)
		return err
	}

	install := action.NewInstall(c.actionConfig)
	install.ReleaseName = opts.ReleaseName
	install.Namespace = opts.Namespace
	install.CreateNamespace = true
	install.WaitStrategy = kube.HookOnlyStrategy
	_, err = install.RunWithContext(ctx, chart, opts.Values)
	return err
}

// Uninstall removes a release.
func (c *Client) Uninstall(releaseName string) error {
	_, err := action.NewUninstall(c.actionConfig).Run(releaseName)
	return err
}

// restClientGetter adapts a rest.Config to Helm's RESTClientGetter.
type restClientGetter struct {
	config    *rest.Config
	namespace string
}

func (g *restClientGetter) ToRESTConfig() (*rest.Config, error) { return g.config, nil }

func (g *restClientGetter) ToDiscoveryClient() (discovery.CachedDiscoveryInterface, error) {
	dc, err := discovery.NewDiscoveryClientForConfig(g.config)
	if err != nil {
		return nil, err
	}
	return memoryDiscoveryClient{dc}, nil
}

func (g *restClientGetter) ToRESTMapper() (meta.RESTMapper, error) {
	dc, err := g.ToDiscoveryClient()
	if err != nil {
		return nil, err
	}
	return restmapper.NewDeferredDiscoveryRESTMapper(dc), nil
}

func (g *restClientGetter) ToRawKubeConfigLoader() clientcmd.ClientConfig {
	return &clientConfig{config: g.config, namespace: g.namespace}
}

type memoryDiscoveryClient struct{ discovery.DiscoveryInterface }

func (memoryDiscoveryClient) Fresh() bool { return true }
func (memoryDiscoveryClient) Invalidate() {}

type clientConfig struct {
	config    *rest.Config
	namespace string
}

func (c *clientConfig) ClientConfig() (*rest.Config, error) { return c.config, nil }
func (c *clientConfig) Namespace() (string, bool, error)    { return c.namespace, false, nil }
func (c *clientConfig) RawConfig() (clientcmdapi.Config, error) {
	return clientcmdapi.Config{}, nil
}
func (c *clientConfig) ConfigAccess() clientcmd.ConfigAccess { return nil }
