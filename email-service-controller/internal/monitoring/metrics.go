package monitoring

import "github.com/prometheus/client_golang/prometheus"

var (
	ReconcileDuration = prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Name: "controller_reconcile_duration_seconds",
		Help: "Duration of EmailService reconciliation attempts.",
	}, []string{"provider", "result"})
	DeploymentFailures = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "deployment_failures_total",
		Help: "Total failed provider deployments.",
	}, []string{"provider"})
	DeploymentsTotal = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "deployments_total",
		Help: "Total deployment requests.",
	}, []string{"provider"})
	UpgradesTotal = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "upgrades_total",
		Help: "Total upgrade requests.",
	}, []string{"provider"})
	BackupTotal = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "backup_total",
		Help: "Total backup requests.",
	}, []string{"provider"})
	RestoreTotal = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "restore_total",
		Help: "Total restore requests.",
	}, []string{"provider"})
	ProviderErrors = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "provider_errors_total",
		Help: "Total provider errors.",
	}, []string{"provider", "operation"})
	ProviderLatency = prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Name: "provider_latency_seconds",
		Help: "Provider operation latency.",
	}, []string{"provider", "operation"})
	APIRequests = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "api_requests_total",
		Help: "Total API requests.",
	}, []string{"method", "path", "status"})
	WorkspaceCount = prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "workspace_count",
		Help: "Observed workspace count.",
	})
	EmailServices = prometheus.NewGaugeVec(prometheus.GaugeOpts{
		Name: "email_services",
		Help: "Email services by state.",
	}, []string{"state"})
)

func Register(registry *prometheus.Registry) {
	registry.MustRegister(
		ReconcileDuration,
		DeploymentFailures,
		DeploymentsTotal,
		UpgradesTotal,
		BackupTotal,
		RestoreTotal,
		ProviderErrors,
		ProviderLatency,
		APIRequests,
		WorkspaceCount,
		EmailServices,
	)
}
