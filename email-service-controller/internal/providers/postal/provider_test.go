package postal

import (
	"context"
	"testing"

	"github.com/example/managed-email-platform/email-service-controller/internal/helm"
	"github.com/example/managed-email-platform/email-service-controller/internal/providers"
	"go.uber.org/zap"
)

func TestGenerateValuesIncludesManagedRuntimeConfiguration(t *testing.T) {
	provider := NewProvider(Config{
		DefaultChartRef: "oci://example/postal",
		DefaultVersion:  "1.2.3",
		BaseDomain:      "mail.example.com",
		CertIssuer:      "letsencrypt-staging",
		StorageClass:    "longhorn",
	}, helm.NewInMemoryClient(), zap.NewNop())

	values := provider.generateValues(providers.DeploymentSpec{
		ServiceRef: providers.ServiceRef{
			ID:          "svc-123",
			WorkspaceID: "ws-123",
			Namespace:   "workspace-ws-123",
		},
		Plan:    "starter",
		Domains: []string{"example.com"},
	})

	postalValues, ok := values["postal"].(map[string]any)
	if !ok {
		t.Fatal("postal values must be present")
	}

	ingress := postalValues["ingress"].(map[string]any)
	if ingress["host"] != "email.ws-123.mail.example.com" {
		t.Fatalf("unexpected ingress host: %v", ingress["host"])
	}
	if ingress["certIssuer"] != "letsencrypt-staging" {
		t.Fatalf("unexpected cert issuer: %v", ingress["certIssuer"])
	}

	storage := postalValues["storage"].(map[string]any)
	if storage["className"] != "longhorn" {
		t.Fatalf("unexpected storage class: %v", storage["className"])
	}

	secrets := postalValues["secrets"].(map[string]any)
	if secrets["smtp"] != "email-svc-123-credentials-smtp" {
		t.Fatalf("unexpected smtp secret name: %v", secrets["smtp"])
	}
}

func TestDeployInstallsReleaseAndReturnsSMTPDetails(t *testing.T) {
	provider := NewProvider(Config{
		DefaultChartRef: "oci://example/postal",
		DefaultVersion:  "1.2.3",
		BaseDomain:      "mail.example.com",
	}, helm.NewInMemoryClient(), zap.NewNop())

	result, err := provider.Deploy(context.Background(), providers.DeploymentSpec{
		ServiceRef: providers.ServiceRef{
			ID:          "svc-123",
			WorkspaceID: "ws-123",
			Namespace:   "workspace-ws-123",
		},
		Plan: "starter",
	})
	if err != nil {
		t.Fatalf("deploy failed: %v", err)
	}
	if result.ReleaseName != "email-svc-123" {
		t.Fatalf("unexpected release name: %s", result.ReleaseName)
	}
	if result.SMTP.Host != "smtp.ws-123.mail.example.com" {
		t.Fatalf("unexpected smtp host: %s", result.SMTP.Host)
	}
}

func TestHealthReadsHelmReleaseStatus(t *testing.T) {
	helmClient := helm.NewInMemoryClient()
	provider := NewProvider(Config{
		DefaultChartRef: "oci://example/postal",
		DefaultVersion:  "1.2.3",
	}, helmClient, zap.NewNop())

	ref := providers.ServiceRef{ID: "svc-123", WorkspaceID: "ws-123", Namespace: "workspace-ws-123"}
	_, err := provider.Deploy(context.Background(), providers.DeploymentSpec{ServiceRef: ref, Plan: "starter"})
	if err != nil {
		t.Fatalf("deploy failed: %v", err)
	}

	health, err := provider.Health(context.Background(), ref)
	if err != nil {
		t.Fatalf("health failed: %v", err)
	}
	if !health.Healthy {
		t.Fatalf("expected healthy release: %#v", health)
	}
}

func TestRotateCredentialsReturnsSecretName(t *testing.T) {
	provider := NewProvider(Config{
		DefaultChartRef: "oci://example/postal",
		DefaultVersion:  "1.2.3",
	}, helm.NewInMemoryClient(), zap.NewNop())

	result, err := provider.RotateCredentials(context.Background(), providers.CredentialRotationSpec{
		ServiceRef:   providers.ServiceRef{ID: "svc-123", Namespace: "workspace-ws-123"},
		CredentialID: "smtp",
	})
	if err != nil {
		t.Fatalf("rotate credentials failed: %v", err)
	}
	if result.SecretName != "email-svc-123-credentials-smtp" {
		t.Fatalf("unexpected secret name: %s", result.SecretName)
	}
}

func TestBackupReturnsLocation(t *testing.T) {
	provider := NewProvider(Config{
		DefaultChartRef: "oci://example/postal",
		DefaultVersion:  "1.2.3",
	}, helm.NewInMemoryClient(), zap.NewNop())

	result, err := provider.Backup(context.Background(), providers.BackupSpec{
		ServiceRef:    providers.ServiceRef{ID: "svc-123", WorkspaceID: "ws-123", Namespace: "workspace-ws-123"},
		Reason:        "manual",
		RetentionDays: 30,
	})
	if err != nil {
		t.Fatalf("backup failed: %v", err)
	}
	if result.BackupID == "" || result.Location == "" {
		t.Fatalf("expected backup id and location: %#v", result)
	}
}

func TestUpgradeScaleRestoreAndRollbackReturnCompletedStatuses(t *testing.T) {
	provider := NewProvider(Config{
		DefaultChartRef: "oci://example/postal",
		DefaultVersion:  "1.2.3",
	}, helm.NewInMemoryClient(), zap.NewNop())
	ref := providers.ServiceRef{ID: "svc-123", WorkspaceID: "ws-123", Namespace: "workspace-ws-123"}

	if _, err := provider.Deploy(context.Background(), providers.DeploymentSpec{ServiceRef: ref, Plan: "starter"}); err != nil {
		t.Fatalf("deploy failed: %v", err)
	}
	if result, err := provider.Upgrade(context.Background(), providers.UpgradeSpec{ServiceRef: ref, TargetVersion: "1.2.4"}); err != nil || result.Status != "upgrade_completed" {
		t.Fatalf("unexpected upgrade result: %#v err=%v", result, err)
	}
	if result, err := provider.Scale(context.Background(), providers.ScaleSpec{ServiceRef: ref, Replicas: 3}); err != nil || result.Status != "scale_completed" {
		t.Fatalf("unexpected scale result: %#v err=%v", result, err)
	}
	if result, err := provider.Restore(context.Background(), providers.RestoreSpec{ServiceRef: ref, BackupID: "backup-1"}); err != nil || result.Status != "restore_completed" {
		t.Fatalf("unexpected restore result: %#v err=%v", result, err)
	}
	if result, err := provider.Rollback(context.Background(), providers.RollbackSpec{ServiceRef: ref, Revision: 1, Reason: "test"}); err != nil || result.Status != "rollback_completed" {
		t.Fatalf("unexpected rollback result: %#v err=%v", result, err)
	}
}
