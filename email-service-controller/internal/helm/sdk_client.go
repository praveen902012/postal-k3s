package helm

import (
	"context"
	"fmt"
	"time"

	"helm.sh/helm/v3/pkg/action"
	"helm.sh/helm/v3/pkg/chart"
	"helm.sh/helm/v3/pkg/chart/loader"
	"helm.sh/helm/v3/pkg/cli"
	"helm.sh/helm/v3/pkg/release"
	"k8s.io/cli-runtime/pkg/genericclioptions"
	"k8s.io/client-go/rest"
)

// SDKClient implements Client with the Helm SDK. It never shells out to helm.
type SDKClient struct {
	settings   *cli.EnvSettings
	restGetter genericclioptions.RESTClientGetter
	storage    string
	logf       func(string, ...any)
}

func NewSDKClient(settings *cli.EnvSettings, logf func(string, ...any)) *SDKClient {
	if settings == nil {
		settings = cli.New()
	}
	if logf == nil {
		logf = func(string, ...any) {}
	}
	return &SDKClient{settings: settings, storage: "secret", logf: logf}
}

func NewSDKClientWithRESTConfig(config *rest.Config, settings *cli.EnvSettings, logf func(string, ...any)) *SDKClient {
	client := NewSDKClient(settings, logf)
	if config != nil {
		client.restGetter = NewRESTConfigGetter(config)
	}
	return client
}

func (c *SDKClient) Install(_ context.Context, spec ReleaseSpec) (ReleaseStatus, error) {
	cfg, err := c.actionConfig(spec.Namespace)
	if err != nil {
		return ReleaseStatus{}, err
	}
	install := action.NewInstall(cfg)
	install.ReleaseName = spec.Name
	install.Namespace = spec.Namespace
	install.Version = spec.Version
	install.Atomic = spec.Atomic
	install.DryRun = spec.DryRun
	install.Timeout = timeout(spec.Timeout)
	install.CreateNamespace = true

	chart, err := c.loadChart(install.ChartPathOptions, spec)
	if err != nil {
		return ReleaseStatus{}, err
	}
	rel, err := install.Run(chart, spec.Values)
	if err != nil {
		return ReleaseStatus{}, err
	}
	return releaseStatus(rel, spec.Version), nil
}

func (c *SDKClient) Upgrade(_ context.Context, spec ReleaseSpec) (ReleaseStatus, error) {
	cfg, err := c.actionConfig(spec.Namespace)
	if err != nil {
		return ReleaseStatus{}, err
	}
	upgrade := action.NewUpgrade(cfg)
	upgrade.Namespace = spec.Namespace
	upgrade.Version = spec.Version
	upgrade.Atomic = spec.Atomic
	upgrade.DryRun = spec.DryRun
	upgrade.Timeout = timeout(spec.Timeout)

	chart, err := c.loadChart(upgrade.ChartPathOptions, spec)
	if err != nil {
		return ReleaseStatus{}, err
	}
	rel, err := upgrade.Run(spec.Name, chart, spec.Values)
	if err != nil {
		return ReleaseStatus{}, err
	}
	return releaseStatus(rel, spec.Version), nil
}

func (c *SDKClient) Rollback(_ context.Context, name string, namespace string, revision int) (ReleaseStatus, error) {
	cfg, err := c.actionConfig(namespace)
	if err != nil {
		return ReleaseStatus{}, err
	}
	rollback := action.NewRollback(cfg)
	rollback.Version = revision
	if err := rollback.Run(name); err != nil {
		return ReleaseStatus{}, err
	}
	return c.Status(context.Background(), name, namespace)
}

func (c *SDKClient) Uninstall(_ context.Context, name string, namespace string) error {
	cfg, err := c.actionConfig(namespace)
	if err != nil {
		return err
	}
	_, err = action.NewUninstall(cfg).Run(name)
	return err
}

func (c *SDKClient) Diff(context.Context, ReleaseSpec) (string, error) {
	return "", fmt.Errorf("helm sdk diff is not available without the helm-diff plugin")
}

func (c *SDKClient) ValidateDependencies(_ context.Context, spec ReleaseSpec) error {
	chartPath, err := (&action.ChartPathOptions{Version: spec.Version}).LocateChart(spec.ChartRef, c.settings)
	if err != nil {
		return err
	}
	_, err = loader.Load(chartPath)
	return err
}

func (c *SDKClient) Version(ctx context.Context, name string, namespace string) (string, error) {
	status, err := c.Status(ctx, name, namespace)
	if err != nil {
		return "", err
	}
	return status.Version, nil
}

func (c *SDKClient) Status(_ context.Context, name string, namespace string) (ReleaseStatus, error) {
	cfg, err := c.actionConfig(namespace)
	if err != nil {
		return ReleaseStatus{}, err
	}
	status := action.NewStatus(cfg)
	rel, err := status.Run(name)
	if err != nil {
		return ReleaseStatus{}, err
	}
	return releaseStatus(rel, ""), nil
}

func (c *SDKClient) History(_ context.Context, name string, namespace string) ([]ReleaseStatus, error) {
	cfg, err := c.actionConfig(namespace)
	if err != nil {
		return nil, err
	}
	history := action.NewHistory(cfg)
	releases, err := history.Run(name)
	if err != nil {
		return nil, err
	}
	result := make([]ReleaseStatus, 0, len(releases))
	for _, rel := range releases {
		result = append(result, releaseStatus(rel, ""))
	}
	return result, nil
}

func (c *SDKClient) actionConfig(namespace string) (*action.Configuration, error) {
	cfg := new(action.Configuration)
	restGetter := c.restGetter
	if restGetter == nil {
		restGetter = c.settings.RESTClientGetter()
	}
	if err := cfg.Init(restGetter, namespace, c.storage, c.logf); err != nil {
		return nil, err
	}
	return cfg, nil
}

func (c *SDKClient) loadChart(options action.ChartPathOptions, spec ReleaseSpec) (*chart.Chart, error) {
	options.Version = spec.Version
	chartPath, err := options.LocateChart(spec.ChartRef, c.settings)
	if err != nil {
		return nil, err
	}
	return loader.Load(chartPath)
}

func timeout(value time.Duration) time.Duration {
	if value > 0 {
		return value
	}
	return 10 * time.Minute
}

func releaseStatus(rel *release.Release, version string) ReleaseStatus {
	if rel == nil {
		return ReleaseStatus{}
	}
	if version == "" && rel.Chart != nil && rel.Chart.Metadata != nil {
		version = rel.Chart.Metadata.Version
	}
	updatedAt := time.Now().UTC()
	if rel.Info != nil && !rel.Info.LastDeployed.IsZero() {
		updatedAt = rel.Info.LastDeployed.Time.UTC()
	}
	status := ""
	if rel.Info != nil {
		status = rel.Info.Status.String()
	}
	return ReleaseStatus{
		Name:      rel.Name,
		Namespace: rel.Namespace,
		Version:   version,
		Status:    status,
		Revision:  rel.Version,
		UpdatedAt: updatedAt,
	}
}
