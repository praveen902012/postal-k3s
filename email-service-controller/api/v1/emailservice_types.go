package v1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

type EmailServiceSpec struct {
	Workspace string            `json:"workspace"`
	Provider  string            `json:"provider"`
	Version   string            `json:"version,omitempty"`
	Plan      string            `json:"plan"`
	Resources ResourceSpec      `json:"resources,omitempty"`
	Domains   []DomainSpec      `json:"domains,omitempty"`
	Storage   StorageSpec       `json:"storage,omitempty"`
	Ingress   IngressSpec       `json:"ingress,omitempty"`
	Labels    map[string]string `json:"labels,omitempty"`
}

type ResourceSpec struct {
	CPU      string `json:"cpu,omitempty"`
	Memory   string `json:"memory,omitempty"`
	Replicas int32  `json:"replicas,omitempty"`
}

type DomainSpec struct {
	Name     string `json:"name"`
	Verified bool   `json:"verified,omitempty"`
}

type StorageSpec struct {
	Size         string `json:"size,omitempty"`
	StorageClass string `json:"storageClass,omitempty"`
}

type IngressSpec struct {
	Host      string `json:"host,omitempty"`
	TLSSecret string `json:"tlsSecret,omitempty"`
}

type EmailServiceStatus struct {
	Phase              string             `json:"phase,omitempty"`
	Conditions         []metav1.Condition `json:"conditions,omitempty"`
	ObservedGeneration int64              `json:"observedGeneration,omitempty"`
	Health             HealthStatus       `json:"health,omitempty"`
	Events             []ServiceEvent     `json:"events,omitempty"`
	Usage              UsageStatus        `json:"usage,omitempty"`
	Billing            BillingStatus      `json:"billing,omitempty"`
	AppliedVersion     string             `json:"appliedVersion,omitempty"`
	AppliedReplicas    int32              `json:"appliedReplicas,omitempty"`
	LastBackup         BackupStatus       `json:"lastBackup,omitempty"`
	LastRestore        RestoreStatus      `json:"lastRestore,omitempty"`
}

type HealthStatus struct {
	Healthy bool   `json:"healthy"`
	Reason  string `json:"reason,omitempty"`
}

type ServiceEvent struct {
	Type      string      `json:"type"`
	Message   string      `json:"message"`
	Timestamp metav1.Time `json:"timestamp"`
}

type UsageStatus struct {
	EmailCount      uint64 `json:"emailCount,omitempty"`
	SMTPConnections uint64 `json:"smtpConnections,omitempty"`
	QueueSize       uint64 `json:"queueSize,omitempty"`
	BandwidthBytes  uint64 `json:"bandwidthBytes,omitempty"`
}

type BillingStatus struct {
	LastPublishedAt *metav1.Time `json:"lastPublishedAt,omitempty"`
	LastUsageID     string       `json:"lastUsageId,omitempty"`
}

type BackupStatus struct {
	RequestID   string       `json:"requestId,omitempty"`
	BackupID    string       `json:"backupId,omitempty"`
	Status      string       `json:"status,omitempty"`
	Location    string       `json:"location,omitempty"`
	CompletedAt *metav1.Time `json:"completedAt,omitempty"`
}

type RestoreStatus struct {
	BackupID    string       `json:"backupId,omitempty"`
	Status      string       `json:"status,omitempty"`
	CompletedAt *metav1.Time `json:"completedAt,omitempty"`
}

type EmailService struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   EmailServiceSpec   `json:"spec,omitempty"`
	Status EmailServiceStatus `json:"status,omitempty"`
}

type EmailServiceList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []EmailService `json:"items"`
}

func (in *EmailService) DeepCopyObject() runtime.Object {
	if in == nil {
		return nil
	}
	out := new(EmailService)
	*out = *in
	out.ObjectMeta = *in.ObjectMeta.DeepCopy()
	out.Status.Conditions = append([]metav1.Condition(nil), in.Status.Conditions...)
	out.Status.Events = append([]ServiceEvent(nil), in.Status.Events...)
	if in.Status.Billing.LastPublishedAt != nil {
		copied := *in.Status.Billing.LastPublishedAt
		out.Status.Billing.LastPublishedAt = &copied
	}
	if in.Status.LastBackup.CompletedAt != nil {
		copied := *in.Status.LastBackup.CompletedAt
		out.Status.LastBackup.CompletedAt = &copied
	}
	if in.Status.LastRestore.CompletedAt != nil {
		copied := *in.Status.LastRestore.CompletedAt
		out.Status.LastRestore.CompletedAt = &copied
	}
	out.Spec.Domains = append([]DomainSpec(nil), in.Spec.Domains...)
	if in.Spec.Labels != nil {
		out.Spec.Labels = map[string]string{}
		for k, v := range in.Spec.Labels {
			out.Spec.Labels[k] = v
		}
	}
	return out
}

func (in *EmailServiceList) DeepCopyObject() runtime.Object {
	if in == nil {
		return nil
	}
	out := new(EmailServiceList)
	*out = *in
	out.ListMeta = in.ListMeta
	out.Items = make([]EmailService, len(in.Items))
	for i := range in.Items {
		copied := in.Items[i].DeepCopyObject().(*EmailService)
		out.Items[i] = *copied
	}
	return out
}
