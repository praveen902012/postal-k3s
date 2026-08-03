package postal

import (
	"context"
	"fmt"
	"time"

	"github.com/example/managed-email-platform/email-service-controller/internal/helm"
	"github.com/example/managed-email-platform/email-service-controller/internal/providers"
	"go.uber.org/zap"
)

// Config contains Postal-provider defaults. It is intentionally internal to
// the provider so Postal details do not leak into business logic.
type Config struct {
	DefaultChartRef string
	DefaultVersion  string
	BaseDomain      string
	CertIssuer      string
	StorageClass    string
}

type Provider struct {
	cfg    Config
	helm   helm.Client
	logger *zap.Logger
}

func NewProvider(cfg Config, helmClient helm.Client, logger *zap.Logger) *Provider {
	return &Provider{cfg: cfg, helm: helmClient, logger: logger.Named("postal-provider")}
}

func (p *Provider) Deploy(ctx context.Context, spec providers.DeploymentSpec) (providers.DeploymentResult, error) {
	releaseName := fmt.Sprintf("email-%s", spec.ID)
	values := p.generateValues(spec)
	status, err := p.helm.Install(ctx, helm.ReleaseSpec{
		Name:      releaseName,
		Namespace: spec.Namespace,
		ChartRef:  p.cfg.DefaultChartRef,
		Version:   choose(spec.Version, p.cfg.DefaultVersion),
		Values:    values,
		Atomic:    true,
		Timeout:   10 * time.Minute,
	})
	if err != nil {
		p.logger.Error("postal deployment failed", zap.String("service_id", spec.ID), zap.Error(err))
		return providers.DeploymentResult{}, err
	}
	return providers.DeploymentResult{
		ReleaseName:  releaseName,
		Namespace:    spec.Namespace,
		Status:       status.Status,
		DashboardURL: fmt.Sprintf("https://email.%s.example.com", spec.WorkspaceID),
		SMTP:         p.smtpDetails(spec.ServiceRef),
		CreatedAt:    time.Now().UTC(),
	}, nil
}

func (p *Provider) Upgrade(ctx context.Context, spec providers.UpgradeSpec) (providers.OperationResult, error) {
	values := map[string]any{
		"postal": map[string]any{
			"version": choose(spec.TargetVersion, p.cfg.DefaultVersion),
			"upgrade": map[string]any{
				"preflightBackupId": spec.PreflightBackupID,
				"previousVersion":   spec.PreviousVersion,
				"rolling":           true,
				"healthGateTimeout": timeoutString(spec.HealthGateTimeout),
			},
		},
	}
	status, err := p.helm.Upgrade(ctx, helm.ReleaseSpec{
		Name:      releaseName(spec.ID),
		Namespace: spec.Namespace,
		ChartRef:  p.cfg.DefaultChartRef,
		Version:   choose(spec.TargetVersion, p.cfg.DefaultVersion),
		Values:    values,
		Atomic:    true,
		Timeout:   timeout(spec.HealthGateTimeout, 10*time.Minute),
	})
	if err != nil {
		return providers.OperationResult{}, err
	}
	return providers.OperationResult{
		Status:    "upgrade_completed",
		Message:   fmt.Sprintf("release %s upgraded to %s revision %d", status.Name, status.Version, status.Revision),
		UpdatedAt: time.Now().UTC(),
	}, nil
}

func (p *Provider) Rollback(ctx context.Context, spec providers.RollbackSpec) (providers.OperationResult, error) {
	status, err := p.helm.Rollback(ctx, releaseName(spec.ID), spec.Namespace, spec.Revision)
	if err != nil {
		return providers.OperationResult{}, err
	}
	return providers.OperationResult{
		Status:    "rollback_completed",
		Message:   fmt.Sprintf("release %s rolled back to revision %d: %s", status.Name, status.Revision, spec.Reason),
		UpdatedAt: time.Now().UTC(),
	}, nil
}

func (p *Provider) Delete(ctx context.Context, spec providers.DeleteSpec) (providers.OperationResult, error) {
	err := p.helm.Uninstall(ctx, releaseName(spec.ID), spec.Namespace)
	return operation("delete_requested", err)
}

func (p *Provider) Scale(ctx context.Context, spec providers.ScaleSpec) (providers.OperationResult, error) {
	values := map[string]any{
		"postal": map[string]any{
			"web": map[string]any{
				"replicas": max(spec.Replicas, 1),
			},
			"worker": map[string]any{
				"replicas": max(spec.Replicas, 1),
			},
			"smtp": map[string]any{
				"replicas": max(spec.Replicas, 1),
			},
		},
	}
	_, err := p.helm.Upgrade(ctx, helm.ReleaseSpec{
		Name:      releaseName(spec.ID),
		Namespace: spec.Namespace,
		ChartRef:  p.cfg.DefaultChartRef,
		Version:   p.cfg.DefaultVersion,
		Values:    values,
		Atomic:    true,
		Timeout:   10 * time.Minute,
	})
	if err != nil {
		return providers.OperationResult{}, err
	}
	return providers.OperationResult{
		Status:    "scale_completed",
		Message:   fmt.Sprintf("scaled web, worker, and smtp replicas to %d", max(spec.Replicas, 1)),
		UpdatedAt: time.Now().UTC(),
	}, nil
}

func (p *Provider) Backup(ctx context.Context, spec providers.BackupSpec) (providers.BackupResult, error) {
	createdAt := time.Now().UTC()
	backupID := fmt.Sprintf("backup_%s_%d", spec.ID, createdAt.Unix())
	values := map[string]any{
		"postal": map[string]any{
			"backup": map[string]any{
				"runNow":        true,
				"backupId":      backupID,
				"reason":        spec.Reason,
				"retentionDays": max(spec.RetentionDays, 30),
			},
		},
	}
	_, err := p.helm.Upgrade(ctx, helm.ReleaseSpec{
		Name:      releaseName(spec.ID),
		Namespace: spec.Namespace,
		ChartRef:  p.cfg.DefaultChartRef,
		Version:   p.cfg.DefaultVersion,
		Values:    values,
		Atomic:    true,
		Timeout:   10 * time.Minute,
	})
	if err != nil {
		return providers.BackupResult{}, err
	}
	return providers.BackupResult{
		BackupID:  backupID,
		Status:    "backup_completed",
		Location:  fmt.Sprintf("object-storage://managed-email/%s/%s", spec.WorkspaceID, backupID),
		CreatedAt: createdAt,
	}, nil
}

func (p *Provider) Restore(ctx context.Context, spec providers.RestoreSpec) (providers.OperationResult, error) {
	values := map[string]any{
		"postal": map[string]any{
			"restore": map[string]any{
				"runNow":   true,
				"backupId": spec.BackupID,
			},
		},
	}
	_, err := p.helm.Upgrade(ctx, helm.ReleaseSpec{
		Name:      releaseName(spec.ID),
		Namespace: spec.Namespace,
		ChartRef:  p.cfg.DefaultChartRef,
		Version:   p.cfg.DefaultVersion,
		Values:    values,
		Atomic:    true,
		Timeout:   20 * time.Minute,
	})
	if err != nil {
		return providers.OperationResult{}, err
	}
	return providers.OperationResult{
		Status:    "restore_completed",
		Message:   fmt.Sprintf("restore completed from backup %s", spec.BackupID),
		UpdatedAt: time.Now().UTC(),
	}, nil
}

func (p *Provider) Health(ctx context.Context, ref providers.ServiceRef) (providers.HealthResult, error) {
	status, err := p.helm.Status(ctx, releaseName(ref.ID), ref.Namespace)
	if err != nil {
		return providers.HealthResult{Healthy: false, Reason: "helm_status_failed"}, err
	}
	healthy := status.Status == "deployed"
	reason := ""
	if !healthy {
		reason = "release_not_deployed"
	}
	return providers.HealthResult{
		Healthy: healthy,
		Reason:  reason,
		Checks: map[string]string{
			"provider":      "postal",
			"helmRelease":   status.Status,
			"chartVersion":  status.Version,
			"releaseName":   status.Name,
			"releaseNumber": fmt.Sprintf("%d", status.Revision),
		},
	}, nil
}

func (p *Provider) Status(ctx context.Context, ref providers.ServiceRef) (providers.StatusResult, error) {
	health, err := p.Health(ctx, ref)
	if err != nil {
		return providers.StatusResult{}, err
	}
	state := "running"
	if !health.Healthy {
		state = "degraded"
	}
	return providers.StatusResult{
		State:  state,
		Health: health,
		Conditions: map[string]string{
			"provider": "postal",
			"runtime":  state,
		},
	}, nil
}

func (p *Provider) VerifyDomain(_ context.Context, spec providers.DomainVerificationSpec) (providers.DomainVerificationResult, error) {
	selector := dkimSelector(spec.ID)
	return providers.DomainVerificationResult{
		Domain: spec.Domain,
		Valid:  false,
		Records: map[string]string{
			"spf":        "TXT @ v=spf1 include:managed-email.example.com ~all",
			"dkim":       fmt.Sprintf("TXT %s._domainkey v=DKIM1; k=rsa; p=<public-key>", selector),
			"dmarc":      "TXT _dmarc v=DMARC1; p=none; rua=mailto:dmarc@managed-email.example.com",
			"returnPath": fmt.Sprintf("CNAME bounce %s", smtpHost(spec.WorkspaceID, p.cfg.BaseDomain)),
			"tracking":   fmt.Sprintf("CNAME email %s", dashboardHost(spec.WorkspaceID, p.cfg.BaseDomain)),
		},
		Reason: "dns_check_pending",
	}, nil
}

func (p *Provider) RotateCredentials(ctx context.Context, spec providers.CredentialRotationSpec) (providers.CredentialRotationResult, error) {
	secretName := credentialSecretName(spec.ID, spec.CredentialID)
	values := map[string]any{
		"postal": map[string]any{
			"credentials": map[string]any{
				"rotationRequestedAt": time.Now().UTC().Format(time.RFC3339),
				"secretName":          secretName,
			},
		},
	}
	_, err := p.helm.Upgrade(ctx, helm.ReleaseSpec{
		Name:      releaseName(spec.ID),
		Namespace: spec.Namespace,
		ChartRef:  p.cfg.DefaultChartRef,
		Version:   p.cfg.DefaultVersion,
		Values:    values,
		Atomic:    true,
		Timeout:   10 * time.Minute,
	})
	if err != nil {
		return providers.CredentialRotationResult{}, err
	}
	return providers.CredentialRotationResult{
		CredentialID: choose(spec.CredentialID, "default"),
		SecretName:   secretName,
		RotatedAt:    time.Now().UTC(),
	}, nil
}

func (p *Provider) CollectMetrics(context.Context, providers.ServiceRef) (providers.MetricsSnapshot, error) {
	return providers.MetricsSnapshot{Values: map[string]float64{
		"smtp_connections":     0,
		"queue_size":           0,
		"delivery_attempts":    0,
		"delivery_failures":    0,
		"provider_latency":     0,
		"credential_rotations": 0,
		"domain_verifications": 0,
	}}, nil
}

func (p *Provider) CollectUsage(context.Context, providers.ServiceRef) (providers.UsageSnapshot, error) {
	return providers.UsageSnapshot{}, nil
}

func (p *Provider) GetSMTPDetails(_ context.Context, ref providers.ServiceRef) (providers.SMTPDetails, error) {
	return p.smtpDetails(ref), nil
}

func (p *Provider) GetDashboardURL(_ context.Context, ref providers.ServiceRef) (string, error) {
	return fmt.Sprintf("https://%s", dashboardHost(ref.WorkspaceID, p.cfg.BaseDomain)), nil
}

func (p *Provider) generateValues(spec providers.DeploymentSpec) map[string]any {
	resources := defaultResources(spec.Resources)
	storage := defaultStorage(spec.Storage, p.cfg.StorageClass)
	ingress := defaultIngress(spec, p.cfg.BaseDomain, p.cfg.CertIssuer)
	values := map[string]any{
		"workspaceId": spec.WorkspaceID,
		"serviceId":   spec.ID,
		"plan":        spec.Plan,
		"provider":    "postal",
		"domains":     spec.Domains,
		"postal": map[string]any{
			"version": choose(spec.Version, p.cfg.DefaultVersion),
			"image": map[string]any{
				"tag": choose(spec.Version, p.cfg.DefaultVersion),
			},
			"web": map[string]any{
				"replicas":  resources.WebReplicas,
				"resources": resourceValues(resources),
			},
			"smtp": map[string]any{
				"replicas":  resources.SMTPReplicas,
				"host":      ingress.SMTPHost,
				"port":      587,
				"starttls":  true,
				"resources": resourceValues(resources),
			},
			"worker": map[string]any{
				"replicas":  resources.WorkerReplicas,
				"resources": resourceValues(resources),
			},
			"storage": map[string]any{
				"className": storage.StorageClass,
				"size":      storage.Size,
			},
			"ingress": map[string]any{
				"enabled":     ingress.Enabled,
				"host":        ingress.Host,
				"tlsSecret":   ingress.TLSSecret,
				"certIssuer":  ingress.CertIssuer,
				"annotations": ingress.Annotations,
			},
			"secrets": map[string]any{
				"app":      appSecretName(spec.ID),
				"smtp":     credentialSecretName(spec.ID, "smtp"),
				"dkim":     dkimSecretName(spec.ID),
				"database": databaseSecretName(spec.ID),
				"rabbitmq": rabbitmqSecretName(spec.ID),
				"redis":    redisSecretName(spec.ID),
			},
			"dns": map[string]any{
				"externalDNS": true,
				"smtpHost":    ingress.SMTPHost,
				"webHost":     ingress.Host,
				"domains":     spec.Domains,
			},
			"monitoring": map[string]any{
				"serviceMonitor": true,
				"prometheusRule": true,
			},
			"backup": map[string]any{
				"enabled":       true,
				"schedule":      "0 */6 * * *",
				"preUpgrade":    true,
				"retentionDays": 30,
			},
			"networkPolicy": map[string]any{
				"enabled":     true,
				"defaultDeny": true,
			},
		},
	}
	for k, v := range spec.Values {
		values[k] = v
	}
	return values
}

func defaultResources(resources providers.ResourceProfile) providers.ResourceProfile {
	if resources.WebReplicas == 0 {
		resources.WebReplicas = 2
	}
	if resources.WorkerReplicas == 0 {
		resources.WorkerReplicas = 2
	}
	if resources.SMTPReplicas == 0 {
		resources.SMTPReplicas = 2
	}
	if resources.CPURequest == "" {
		resources.CPURequest = "250m"
	}
	if resources.MemoryRequest == "" {
		resources.MemoryRequest = "512Mi"
	}
	if resources.CPULimit == "" {
		resources.CPULimit = "1"
	}
	if resources.MemoryLimit == "" {
		resources.MemoryLimit = "1Gi"
	}
	return resources
}

func defaultStorage(storage providers.StorageProfile, fallbackClass string) providers.StorageProfile {
	if storage.StorageClass == "" {
		storage.StorageClass = choose(fallbackClass, "longhorn")
	}
	if storage.Size == "" {
		storage.Size = "20Gi"
	}
	return storage
}

func defaultIngress(spec providers.DeploymentSpec, baseDomain string, certIssuer string) providers.IngressProfile {
	ingress := spec.Ingress
	ingress.Enabled = true
	if ingress.Host == "" {
		ingress.Host = dashboardHost(spec.WorkspaceID, baseDomain)
	}
	if ingress.SMTPHost == "" {
		ingress.SMTPHost = smtpHost(spec.WorkspaceID, baseDomain)
	}
	if ingress.TLSSecret == "" {
		ingress.TLSSecret = fmt.Sprintf("%s-tls", releaseName(spec.ID))
	}
	if ingress.CertIssuer == "" {
		ingress.CertIssuer = choose(certIssuer, "letsencrypt-prod")
	}
	if ingress.Annotations == nil {
		ingress.Annotations = map[string]string{}
	}
	ingress.Annotations["cert-manager.io/cluster-issuer"] = ingress.CertIssuer
	ingress.Annotations["external-dns.alpha.kubernetes.io/hostname"] = ingress.Host
	return ingress
}

func resourceValues(resources providers.ResourceProfile) map[string]any {
	return map[string]any{
		"requests": map[string]string{
			"cpu":    resources.CPURequest,
			"memory": resources.MemoryRequest,
		},
		"limits": map[string]string{
			"cpu":    resources.CPULimit,
			"memory": resources.MemoryLimit,
		},
	}
}

func (p *Provider) smtpDetails(ref providers.ServiceRef) providers.SMTPDetails {
	return providers.SMTPDetails{
		Host:           smtpHost(ref.WorkspaceID, p.cfg.BaseDomain),
		Port:           587,
		STARTTLS:       true,
		UsernameSecret: credentialSecretName(ref.ID, "smtp"),
		PasswordSecret: credentialSecretName(ref.ID, "smtp"),
	}
}

func dashboardHost(workspaceID string, baseDomain string) string {
	return fmt.Sprintf("email.%s.%s", workspaceID, choose(baseDomain, "managed-email.example.com"))
}

func smtpHost(workspaceID string, baseDomain string) string {
	return fmt.Sprintf("smtp.%s.%s", workspaceID, choose(baseDomain, "managed-email.example.com"))
}

func appSecretName(id string) string {
	return fmt.Sprintf("%s-app", releaseName(id))
}

func credentialSecretName(id string, credentialID string) string {
	return fmt.Sprintf("%s-credentials-%s", releaseName(id), choose(credentialID, "default"))
}

func dkimSecretName(id string) string {
	return fmt.Sprintf("%s-dkim", releaseName(id))
}

func databaseSecretName(id string) string {
	return fmt.Sprintf("%s-database", releaseName(id))
}

func rabbitmqSecretName(id string) string {
	return fmt.Sprintf("%s-rabbitmq", releaseName(id))
}

func redisSecretName(id string) string {
	return fmt.Sprintf("%s-redis", releaseName(id))
}

func dkimSelector(id string) string {
	return fmt.Sprintf("mes-%s", id)
}

func releaseName(id string) string {
	return fmt.Sprintf("email-%s", id)
}

func choose(value string, fallback string) string {
	if value != "" {
		return value
	}
	return fallback
}

func max(value int, minimum int) int {
	if value < minimum {
		return minimum
	}
	return value
}

func timeout(value time.Duration, fallback time.Duration) time.Duration {
	if value > 0 {
		return value
	}
	return fallback
}

func timeoutString(value time.Duration) string {
	if value <= 0 {
		return "10m0s"
	}
	return value.String()
}

func operation(status string, err error) (providers.OperationResult, error) {
	if err != nil {
		return providers.OperationResult{}, err
	}
	return providers.OperationResult{Status: status, UpdatedAt: time.Now().UTC()}, nil
}
