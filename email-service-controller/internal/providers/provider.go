package providers

import (
	"context"
	"time"
)

// EmailProvider defines the stable engine contract. Business logic must depend
// only on this interface and never on Postal-specific APIs.
type EmailProvider interface {
	Deploy(context.Context, DeploymentSpec) (DeploymentResult, error)
	Upgrade(context.Context, UpgradeSpec) (OperationResult, error)
	Rollback(context.Context, RollbackSpec) (OperationResult, error)
	Delete(context.Context, DeleteSpec) (OperationResult, error)
	Scale(context.Context, ScaleSpec) (OperationResult, error)
	Backup(context.Context, BackupSpec) (BackupResult, error)
	Restore(context.Context, RestoreSpec) (OperationResult, error)
	Health(context.Context, ServiceRef) (HealthResult, error)
	Status(context.Context, ServiceRef) (StatusResult, error)
	VerifyDomain(context.Context, DomainVerificationSpec) (DomainVerificationResult, error)
	RotateCredentials(context.Context, CredentialRotationSpec) (CredentialRotationResult, error)
	CollectMetrics(context.Context, ServiceRef) (MetricsSnapshot, error)
	CollectUsage(context.Context, ServiceRef) (UsageSnapshot, error)
	GetSMTPDetails(context.Context, ServiceRef) (SMTPDetails, error)
	GetDashboardURL(context.Context, ServiceRef) (string, error)
}

type ServiceRef struct {
	ID          string `json:"id"`
	WorkspaceID string `json:"workspaceId"`
	Namespace   string `json:"namespace"`
}

type DeploymentSpec struct {
	ServiceRef
	Provider  string            `json:"provider"`
	Version   string            `json:"version"`
	Plan      string            `json:"plan"`
	Domains   []string          `json:"domains"`
	Resources ResourceProfile   `json:"resources"`
	Storage   StorageProfile    `json:"storage"`
	Ingress   IngressProfile    `json:"ingress"`
	Values    map[string]any    `json:"values"`
	Labels    map[string]string `json:"labels"`
}

type DeploymentResult struct {
	ReleaseName  string      `json:"releaseName"`
	Namespace    string      `json:"namespace"`
	Status       string      `json:"status"`
	DashboardURL string      `json:"dashboardUrl,omitempty"`
	SMTP         SMTPDetails `json:"smtp"`
	CreatedAt    time.Time   `json:"createdAt"`
}

type ResourceProfile struct {
	WebReplicas    int    `json:"webReplicas"`
	WorkerReplicas int    `json:"workerReplicas"`
	SMTPReplicas   int    `json:"smtpReplicas"`
	CPURequest     string `json:"cpuRequest"`
	MemoryRequest  string `json:"memoryRequest"`
	CPULimit       string `json:"cpuLimit"`
	MemoryLimit    string `json:"memoryLimit"`
}

type StorageProfile struct {
	StorageClass string `json:"storageClass"`
	Size         string `json:"size"`
}

type IngressProfile struct {
	Enabled     bool              `json:"enabled"`
	Host        string            `json:"host"`
	SMTPHost    string            `json:"smtpHost"`
	TLSSecret   string            `json:"tlsSecret"`
	CertIssuer  string            `json:"certIssuer"`
	Annotations map[string]string `json:"annotations"`
}

type UpgradeSpec struct {
	ServiceRef
	TargetVersion     string        `json:"targetVersion"`
	PreviousVersion   string        `json:"previousVersion,omitempty"`
	PreflightBackupID string        `json:"preflightBackupId,omitempty"`
	HealthGateTimeout time.Duration `json:"-"`
}

type RollbackSpec struct {
	ServiceRef
	Revision int    `json:"revision"`
	Reason   string `json:"reason"`
}

type DeleteSpec struct {
	ServiceRef
	RetainBackups bool `json:"retainBackups"`
}

type ScaleSpec struct {
	ServiceRef
	Replicas int `json:"replicas"`
}

type BackupSpec struct {
	ServiceRef
	Reason        string `json:"reason"`
	RetentionDays int    `json:"retentionDays"`
}

type RestoreSpec struct {
	ServiceRef
	BackupID string `json:"backupId"`
}

type DomainVerificationSpec struct {
	ServiceRef
	Domain string `json:"domain"`
}

type CredentialRotationSpec struct {
	ServiceRef
	CredentialID string `json:"credentialId"`
}

type OperationResult struct {
	Status    string    `json:"status"`
	Message   string    `json:"message,omitempty"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type BackupResult struct {
	BackupID  string    `json:"backupId"`
	Status    string    `json:"status"`
	Location  string    `json:"location,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
}

type HealthResult struct {
	Healthy bool              `json:"healthy"`
	Reason  string            `json:"reason,omitempty"`
	Checks  map[string]string `json:"checks,omitempty"`
}

type StatusResult struct {
	State      string            `json:"state"`
	Health     HealthResult      `json:"health"`
	Conditions map[string]string `json:"conditions,omitempty"`
}

type DomainVerificationResult struct {
	Domain  string            `json:"domain"`
	Valid   bool              `json:"valid"`
	Records map[string]string `json:"records"`
	Reason  string            `json:"reason,omitempty"`
}

type CredentialRotationResult struct {
	CredentialID string    `json:"credentialId"`
	SecretName   string    `json:"secretName"`
	RotatedAt    time.Time `json:"rotatedAt"`
}

type MetricsSnapshot struct {
	Values map[string]float64 `json:"values"`
}

type UsageSnapshot struct {
	CPUSeconds      float64 `json:"cpuSeconds"`
	MemoryBytes     uint64  `json:"memoryBytes"`
	StorageBytes    uint64  `json:"storageBytes"`
	EmailCount      uint64  `json:"emailCount"`
	SMTPConnections uint64  `json:"smtpConnections"`
	QueueSize       uint64  `json:"queueSize"`
	BandwidthBytes  uint64  `json:"bandwidthBytes"`
	DomainCount     uint64  `json:"domainCount"`
	APIRequests     uint64  `json:"apiRequests"`
}

type SMTPDetails struct {
	Host           string `json:"host"`
	Port           int    `json:"port"`
	STARTTLS       bool   `json:"starttls"`
	UsernameSecret string `json:"usernameSecret,omitempty"`
	PasswordSecret string `json:"passwordSecret,omitempty"`
}
