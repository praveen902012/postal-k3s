package helm

import (
	"context"
	"sync"
	"time"
)

// Client abstracts Helm SDK operations. Implementations must use the Helm SDK,
// not shell commands. The in-memory implementation supports Phase 1 tests.
type Client interface {
	Install(context.Context, ReleaseSpec) (ReleaseStatus, error)
	Upgrade(context.Context, ReleaseSpec) (ReleaseStatus, error)
	Rollback(ctx context.Context, name string, namespace string, revision int) (ReleaseStatus, error)
	Uninstall(ctx context.Context, name string, namespace string) error
	Diff(context.Context, ReleaseSpec) (string, error)
	ValidateDependencies(context.Context, ReleaseSpec) error
	Version(context.Context, string, string) (string, error)
	Status(context.Context, string, string) (ReleaseStatus, error)
	History(context.Context, string, string) ([]ReleaseStatus, error)
}

type ReleaseSpec struct {
	Name      string
	Namespace string
	ChartRef  string
	Version   string
	Values    map[string]any
	Atomic    bool
	DryRun    bool
	Timeout   time.Duration
}

type ReleaseStatus struct {
	Name      string
	Namespace string
	Version   string
	Status    string
	Revision  int
	UpdatedAt time.Time
}

type InMemoryClient struct {
	mu       sync.RWMutex
	releases map[string]ReleaseStatus
}

func NewInMemoryClient() *InMemoryClient {
	return &InMemoryClient{releases: map[string]ReleaseStatus{}}
}

func (c *InMemoryClient) Install(_ context.Context, spec ReleaseSpec) (ReleaseStatus, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	status := ReleaseStatus{Name: spec.Name, Namespace: spec.Namespace, Version: spec.Version, Status: "deployed", Revision: 1, UpdatedAt: time.Now().UTC()}
	c.releases[key(spec.Name, spec.Namespace)] = status
	return status, nil
}

func (c *InMemoryClient) Upgrade(_ context.Context, spec ReleaseSpec) (ReleaseStatus, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	current := c.releases[key(spec.Name, spec.Namespace)]
	status := ReleaseStatus{Name: spec.Name, Namespace: spec.Namespace, Version: spec.Version, Status: "deployed", Revision: current.Revision + 1, UpdatedAt: time.Now().UTC()}
	if status.Revision == 1 {
		status.Revision = 2
	}
	c.releases[key(spec.Name, spec.Namespace)] = status
	return status, nil
}

func (c *InMemoryClient) Rollback(_ context.Context, name string, namespace string, revision int) (ReleaseStatus, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	status := c.releases[key(name, namespace)]
	status.Revision = revision
	status.Status = "rolled_back"
	status.UpdatedAt = time.Now().UTC()
	c.releases[key(name, namespace)] = status
	return status, nil
}

func (c *InMemoryClient) Uninstall(_ context.Context, name string, namespace string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.releases, key(name, namespace))
	return nil
}

func (c *InMemoryClient) Diff(context.Context, ReleaseSpec) (string, error) {
	return "diff unavailable in in-memory helm client", nil
}

func (c *InMemoryClient) ValidateDependencies(context.Context, ReleaseSpec) error {
	return nil
}

func (c *InMemoryClient) Version(_ context.Context, name string, namespace string) (string, error) {
	status, err := c.Status(context.Background(), name, namespace)
	return status.Version, err
}

func (c *InMemoryClient) Status(_ context.Context, name string, namespace string) (ReleaseStatus, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.releases[key(name, namespace)], nil
}

func (c *InMemoryClient) History(_ context.Context, name string, namespace string) ([]ReleaseStatus, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return []ReleaseStatus{c.releases[key(name, namespace)]}, nil
}

func key(name string, namespace string) string {
	return namespace + "/" + name
}
