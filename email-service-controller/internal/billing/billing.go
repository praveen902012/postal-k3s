package billing

import "context"

type UsageReport struct {
	WorkspaceID     string
	ServiceID       string
	CPUSeconds      float64
	MemoryBytes     uint64
	StorageBytes    uint64
	PVCUsageBytes   uint64
	EmailCount      uint64
	SMTPConnections uint64
	QueueSize       uint64
	BandwidthBytes  uint64
	DomainCount     uint64
	APIRequests     uint64
}

type Publisher interface {
	PublishUsage(context.Context, UsageReport) error
}

type NoopPublisher struct{}

func (NoopPublisher) PublishUsage(context.Context, UsageReport) error {
	return nil
}
