package controller

import (
	"context"
	"testing"

	emailv1 "github.com/example/managed-email-platform/email-service-controller/api/v1"
	"github.com/example/managed-email-platform/email-service-controller/pkg/state"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestDesiredStateDefaultsToRequested(t *testing.T) {
	reconciler := EmailServiceReconciler{}
	service := emailv1.EmailService{}

	if got := reconciler.DesiredState(context.Background(), service); got != state.Requested {
		t.Fatalf("expected Requested, got %s", got)
	}
}

func TestDeploymentSpecMapsCRDToProviderSpec(t *testing.T) {
	service := emailv1.EmailService{
		ObjectMeta: metav1.ObjectMeta{Name: "svc-123", Namespace: "workspace-ws-123"},
		Spec: emailv1.EmailServiceSpec{
			Workspace: "ws-123",
			Provider:  "postal",
			Version:   "1.2.3",
			Plan:      "starter",
			Resources: emailv1.ResourceSpec{CPU: "250m", Memory: "512Mi", Replicas: 2},
			Storage:   emailv1.StorageSpec{StorageClass: "longhorn", Size: "20Gi"},
			Ingress:   emailv1.IngressSpec{Host: "email.ws-123.example.com", TLSSecret: "email-tls"},
			Domains:   []emailv1.DomainSpec{{Name: "example.com"}},
			Labels:    map[string]string{"workspace": "ws-123"},
		},
	}

	spec := deploymentSpec(&service)
	if spec.ID != "svc-123" || spec.Namespace != "workspace-ws-123" || spec.WorkspaceID != "ws-123" {
		t.Fatalf("unexpected service ref: %#v", spec.ServiceRef)
	}
	if spec.Resources.WebReplicas != 2 || spec.Resources.WorkerReplicas != 2 || spec.Resources.SMTPReplicas != 2 {
		t.Fatalf("unexpected replicas: %#v", spec.Resources)
	}
	if len(spec.Domains) != 1 || spec.Domains[0] != "example.com" {
		t.Fatalf("unexpected domains: %#v", spec.Domains)
	}
	if spec.Storage.StorageClass != "longhorn" || spec.Ingress.TLSSecret != "email-tls" {
		t.Fatalf("unexpected storage/ingress: %#v %#v", spec.Storage, spec.Ingress)
	}
}

func TestUpsertConditionReplacesExistingType(t *testing.T) {
	conditions := []metav1.Condition{{Type: "Ready", Status: metav1.ConditionFalse, Reason: "Old"}}
	next := metav1.Condition{Type: "Ready", Status: metav1.ConditionTrue, Reason: "New"}

	got := upsertCondition(conditions, next)
	if len(got) != 1 {
		t.Fatalf("expected one condition, got %d", len(got))
	}
	if got[0].Status != metav1.ConditionTrue || got[0].Reason != "New" {
		t.Fatalf("condition was not replaced: %#v", got[0])
	}
}

func TestNeedsUpgradeWhenSpecVersionDiffersFromAppliedVersion(t *testing.T) {
	service := emailv1.EmailService{
		Spec:   emailv1.EmailServiceSpec{Version: "1.2.4"},
		Status: emailv1.EmailServiceStatus{AppliedVersion: "1.2.3"},
	}
	if !needsUpgrade(&service) {
		t.Fatal("expected upgrade to be needed")
	}
}

func TestNeedsScaleWhenDesiredReplicasDiffer(t *testing.T) {
	service := emailv1.EmailService{
		Spec:   emailv1.EmailServiceSpec{Resources: emailv1.ResourceSpec{Replicas: 4}},
		Status: emailv1.EmailServiceStatus{AppliedReplicas: 2},
	}
	if !needsScale(&service) {
		t.Fatal("expected scale to be needed")
	}
}

func TestBackupRequestedUsesAnnotationAsIdempotencyKey(t *testing.T) {
	service := emailv1.EmailService{
		ObjectMeta: metav1.ObjectMeta{
			Annotations: map[string]string{backupRequestedAtAnnotation: "20260101T000000Z"},
		},
	}
	if !backupRequested(&service) {
		t.Fatal("expected backup request to be detected")
	}
	service.Status.LastBackup.RequestID = "20260101T000000Z"
	if backupRequested(&service) {
		t.Fatal("backup request should be idempotent after status records request id")
	}
}
