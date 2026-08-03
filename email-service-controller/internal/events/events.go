package events

import "context"

type Type string

const (
	ServiceCreated      Type = "ServiceCreated"
	DeploymentStarted   Type = "DeploymentStarted"
	DeploymentCompleted Type = "DeploymentCompleted"
	DeploymentFailed    Type = "DeploymentFailed"
	UpgradeStarted      Type = "UpgradeStarted"
	UpgradeCompleted    Type = "UpgradeCompleted"
	UpgradeFailed       Type = "UpgradeFailed"
	RollbackStarted     Type = "RollbackStarted"
	RollbackCompleted   Type = "RollbackCompleted"
	ScaleStarted        Type = "ScaleStarted"
	ScaleCompleted      Type = "ScaleCompleted"
	BackupStarted       Type = "BackupStarted"
	Deleted             Type = "Deleted"
	BackupCompleted     Type = "BackupCompleted"
	RestoreCompleted    Type = "RestoreCompleted"
	CredentialsRotated  Type = "CredentialsRotated"
	DomainVerified      Type = "DomainVerified"
	ProviderError       Type = "ProviderError"
)

type Event struct {
	Type        Type              `json:"type"`
	WorkspaceID string            `json:"workspaceId"`
	ServiceID   string            `json:"serviceId"`
	Attributes  map[string]string `json:"attributes,omitempty"`
}

type Publisher interface {
	Publish(context.Context, Event) error
}

type NoopPublisher struct{}

func (NoopPublisher) Publish(context.Context, Event) error {
	return nil
}
