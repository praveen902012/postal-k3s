package controller

import (
	"context"
	"fmt"
	"time"

	emailv1 "github.com/example/managed-email-platform/email-service-controller/api/v1"
	"github.com/example/managed-email-platform/email-service-controller/internal/billing"
	"github.com/example/managed-email-platform/email-service-controller/internal/events"
	"github.com/example/managed-email-platform/email-service-controller/internal/monitoring"
	"github.com/example/managed-email-platform/email-service-controller/internal/providers"
	"github.com/example/managed-email-platform/email-service-controller/pkg/state"
	"go.uber.org/zap"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
)

const (
	emailServiceFinalizer       = "email.managed.example.com/finalizer"
	backupRequestedAtAnnotation = "email.managed.example.com/backup-requested-at"
	restoreBackupIDAnnotation   = "email.managed.example.com/restore-backup-id"
)

// EmailServiceReconciler reconciles EmailService desired state into provider
// runtime state. It keeps business logic provider-neutral.
type EmailServiceReconciler struct {
	Client   client.Client
	Provider providers.EmailProvider
	Billing  billing.Publisher
	Events   events.Publisher
	Logger   *zap.Logger
}

func (r *EmailServiceReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	start := time.Now()
	resultLabel := "success"
	defer func() {
		monitoring.ReconcileDuration.WithLabelValues("email-provider", resultLabel).Observe(time.Since(start).Seconds())
	}()

	var service emailv1.EmailService
	if err := r.Client.Get(ctx, req.NamespacedName, &service); err != nil {
		if apierrors.IsNotFound(err) {
			return ctrl.Result{}, nil
		}
		resultLabel = "error"
		return ctrl.Result{}, err
	}

	logger := r.logger().With(
		zap.String("email_service", service.Name),
		zap.String("namespace", service.Namespace),
		zap.String("workspace", service.Spec.Workspace),
		zap.String("provider", providerName(service.Spec.Provider)),
	)

	if service.ObjectMeta.DeletionTimestamp.IsZero() && !controllerutil.ContainsFinalizer(&service, emailServiceFinalizer) {
		controllerutil.AddFinalizer(&service, emailServiceFinalizer)
		if err := r.Client.Update(ctx, &service); err != nil {
			resultLabel = "error"
			return ctrl.Result{}, err
		}
		return ctrl.Result{Requeue: true}, nil
	}

	desired := r.DesiredState(ctx, service)
	switch desired {
	case state.Requested, state.Provisioning:
		if err := r.deploy(ctx, &service); err != nil {
			resultLabel = "error"
			logger.Error("deployment reconciliation failed", zap.Error(err))
			return ctrl.Result{RequeueAfter: r.RequeueAfter()}, err
		}
	case state.Deleting:
		if err := r.delete(ctx, &service); err != nil {
			resultLabel = "error"
			logger.Error("delete reconciliation failed", zap.Error(err))
			return ctrl.Result{RequeueAfter: r.RequeueAfter()}, err
		}
	default:
		if err := r.observe(ctx, &service); err != nil {
			resultLabel = "error"
			logger.Error("observe reconciliation failed", zap.Error(err))
			return ctrl.Result{RequeueAfter: r.RequeueAfter()}, err
		}
	}

	return ctrl.Result{RequeueAfter: r.RequeueAfter()}, nil
}

func (r *EmailServiceReconciler) SetupWithManager(mgr ctrl.Manager) error {
	r.Client = mgr.GetClient()
	return ctrl.NewControllerManagedBy(mgr).
		For(&emailv1.EmailService{}).
		Complete(r)
}

func (r *EmailServiceReconciler) DesiredState(_ context.Context, service emailv1.EmailService) state.EmailServiceState {
	if service.ObjectMeta.DeletionTimestamp != nil {
		return state.Deleting
	}
	switch service.Status.Phase {
	case "":
		return state.Requested
	case string(state.Healthy):
		return state.Healthy
	default:
		return state.EmailServiceState(service.Status.Phase)
	}
}

func (r *EmailServiceReconciler) RequeueAfter() time.Duration {
	return 30 * time.Second
}

func (r *EmailServiceReconciler) deploy(ctx context.Context, service *emailv1.EmailService) error {
	r.setPhase(service, state.Provisioning, "DeploymentStarted", "Email service deployment started")
	r.publishEvent(ctx, service, events.DeploymentStarted, map[string]string{"provider": providerName(service.Spec.Provider)})

	result, err := r.Provider.Deploy(ctx, deploymentSpec(service))
	if err != nil {
		monitoring.DeploymentFailures.WithLabelValues(providerName(service.Spec.Provider)).Inc()
		monitoring.ProviderErrors.WithLabelValues(providerName(service.Spec.Provider), "deploy").Inc()
		r.setPhase(service, state.Failed, "DeploymentFailed", stableError(err))
		r.publishEvent(ctx, service, events.DeploymentFailed, map[string]string{"error": stableError(err)})
		return r.Client.Status().Update(ctx, service)
	}

	monitoring.DeploymentsTotal.WithLabelValues(providerName(service.Spec.Provider)).Inc()
	service.Status.Phase = string(state.Healthy)
	service.Status.Health = emailv1.HealthStatus{Healthy: true}
	service.Status.ObservedGeneration = service.Generation
	service.Status.AppliedVersion = service.Spec.Version
	service.Status.AppliedReplicas = int32(desiredReplicas(service))
	r.addCondition(service, "Ready", metav1.ConditionTrue, "DeploymentCompleted", fmt.Sprintf("release %s is %s", result.ReleaseName, result.Status))
	r.addEvent(service, "DeploymentCompleted", "Email service deployment completed")
	r.publishEvent(ctx, service, events.DeploymentCompleted, map[string]string{"releaseName": result.ReleaseName, "status": result.Status})
	return r.observeAndUpdate(ctx, service)
}

func (r *EmailServiceReconciler) delete(ctx context.Context, service *emailv1.EmailService) error {
	if !controllerutil.ContainsFinalizer(service, emailServiceFinalizer) {
		return nil
	}
	if service.Status.LastBackup.BackupID == "" {
		if err := r.backup(ctx, service, "pre_delete"); err != nil {
			return err
		}
		return nil
	}
	result, err := r.Provider.Delete(ctx, providers.DeleteSpec{ServiceRef: serviceRef(service), RetainBackups: true})
	if err != nil {
		monitoring.ProviderErrors.WithLabelValues(providerName(service.Spec.Provider), "delete").Inc()
		r.setPhase(service, state.Failed, "DeleteFailed", stableError(err))
		return r.Client.Status().Update(ctx, service)
	}
	r.setPhase(service, state.Deleted, "Deleted", result.Status)
	r.publishEvent(ctx, service, events.Deleted, map[string]string{"status": result.Status})
	if err := r.Client.Status().Update(ctx, service); err != nil {
		return err
	}
	controllerutil.RemoveFinalizer(service, emailServiceFinalizer)
	return r.Client.Update(ctx, service)
}

func (r *EmailServiceReconciler) observe(ctx context.Context, service *emailv1.EmailService) error {
	if backupRequested(service) {
		if err := r.backup(ctx, service, "manual"); err != nil {
			return err
		}
		return nil
	}
	if restoreBackupID(service) != "" && restoreBackupID(service) != service.Status.LastRestore.BackupID {
		if err := r.restore(ctx, service, restoreBackupID(service)); err != nil {
			return err
		}
		return nil
	}
	if needsUpgrade(service) {
		if err := r.upgrade(ctx, service); err != nil {
			return err
		}
		return nil
	}
	if needsScale(service) {
		if err := r.scale(ctx, service); err != nil {
			return err
		}
		return nil
	}
	return r.observeAndUpdate(ctx, service)
}

func (r *EmailServiceReconciler) backup(ctx context.Context, service *emailv1.EmailService, reason string) error {
	r.setPhase(service, state.BackingUp, "BackupStarted", "Email service backup started")
	r.publishEvent(ctx, service, events.BackupStarted, map[string]string{"reason": reason})
	result, err := r.Provider.Backup(ctx, providers.BackupSpec{
		ServiceRef:    serviceRef(service),
		Reason:        reason,
		RetentionDays: 30,
	})
	if err != nil {
		monitoring.ProviderErrors.WithLabelValues(providerName(service.Spec.Provider), "backup").Inc()
		r.setPhase(service, state.Failed, "BackupFailed", stableError(err))
		return r.Client.Status().Update(ctx, service)
	}
	now := metav1.Now()
	service.Status.LastBackup = emailv1.BackupStatus{
		RequestID:   backupRequestID(service, reason),
		BackupID:    result.BackupID,
		Status:      result.Status,
		Location:    result.Location,
		CompletedAt: &now,
	}
	r.setPhase(service, state.Healthy, "BackupCompleted", result.Status)
	r.publishEvent(ctx, service, events.BackupCompleted, map[string]string{"backupId": result.BackupID, "reason": reason})
	monitoring.BackupTotal.WithLabelValues(providerName(service.Spec.Provider)).Inc()
	return r.Client.Status().Update(ctx, service)
}

func (r *EmailServiceReconciler) restore(ctx context.Context, service *emailv1.EmailService, backupID string) error {
	r.setPhase(service, state.Restoring, "RestoreStarted", "Email service restore started")
	result, err := r.Provider.Restore(ctx, providers.RestoreSpec{ServiceRef: serviceRef(service), BackupID: backupID})
	if err != nil {
		monitoring.ProviderErrors.WithLabelValues(providerName(service.Spec.Provider), "restore").Inc()
		r.setPhase(service, state.Failed, "RestoreFailed", stableError(err))
		return r.Client.Status().Update(ctx, service)
	}
	now := metav1.Now()
	service.Status.LastRestore = emailv1.RestoreStatus{BackupID: backupID, Status: result.Status, CompletedAt: &now}
	r.setPhase(service, state.Healthy, "RestoreCompleted", result.Status)
	r.publishEvent(ctx, service, events.RestoreCompleted, map[string]string{"backupId": backupID})
	monitoring.RestoreTotal.WithLabelValues(providerName(service.Spec.Provider)).Inc()
	return r.Client.Status().Update(ctx, service)
}

func (r *EmailServiceReconciler) upgrade(ctx context.Context, service *emailv1.EmailService) error {
	r.setPhase(service, state.Updating, "UpgradeStarted", "Email service upgrade started")
	r.publishEvent(ctx, service, events.UpgradeStarted, map[string]string{"targetVersion": service.Spec.Version})
	backup, err := r.Provider.Backup(ctx, providers.BackupSpec{
		ServiceRef:    serviceRef(service),
		Reason:        "pre_upgrade",
		RetentionDays: 30,
	})
	if err != nil {
		monitoring.ProviderErrors.WithLabelValues(providerName(service.Spec.Provider), "pre_upgrade_backup").Inc()
		r.setPhase(service, state.Failed, "UpgradeBackupFailed", stableError(err))
		return r.Client.Status().Update(ctx, service)
	}
	now := metav1.Now()
	service.Status.LastBackup = emailv1.BackupStatus{RequestID: "pre_upgrade", BackupID: backup.BackupID, Status: backup.Status, Location: backup.Location, CompletedAt: &now}

	result, err := r.Provider.Upgrade(ctx, providers.UpgradeSpec{
		ServiceRef:        serviceRef(service),
		TargetVersion:     service.Spec.Version,
		PreviousVersion:   service.Status.AppliedVersion,
		PreflightBackupID: backup.BackupID,
		HealthGateTimeout: 10 * time.Minute,
	})
	if err != nil {
		return r.rollbackAfterUpgradeFailure(ctx, service, stableError(err))
	}
	health, err := r.Provider.Health(ctx, serviceRef(service))
	if err != nil || !health.Healthy {
		reason := "upgrade_health_gate_failed"
		if err != nil {
			reason = stableError(err)
		}
		return r.rollbackAfterUpgradeFailure(ctx, service, reason)
	}
	service.Status.AppliedVersion = service.Spec.Version
	service.Status.Phase = string(state.Healthy)
	r.addCondition(service, "Upgrade", metav1.ConditionTrue, "UpgradeCompleted", result.Message)
	r.addEvent(service, "UpgradeCompleted", result.Message)
	r.publishEvent(ctx, service, events.UpgradeCompleted, map[string]string{"targetVersion": service.Spec.Version})
	monitoring.UpgradesTotal.WithLabelValues(providerName(service.Spec.Provider)).Inc()
	return r.Client.Status().Update(ctx, service)
}

func (r *EmailServiceReconciler) rollbackAfterUpgradeFailure(ctx context.Context, service *emailv1.EmailService, reason string) error {
	monitoring.ProviderErrors.WithLabelValues(providerName(service.Spec.Provider), "upgrade").Inc()
	r.publishEvent(ctx, service, events.UpgradeFailed, map[string]string{"reason": reason})
	r.publishEvent(ctx, service, events.RollbackStarted, map[string]string{"reason": reason})
	result, err := r.Provider.Rollback(ctx, providers.RollbackSpec{ServiceRef: serviceRef(service), Revision: 1, Reason: reason})
	if err != nil {
		r.setPhase(service, state.Failed, "RollbackFailed", stableError(err))
		return r.Client.Status().Update(ctx, service)
	}
	service.Status.Phase = string(state.Healthy)
	r.addCondition(service, "Rollback", metav1.ConditionTrue, "RollbackCompleted", result.Message)
	r.addEvent(service, "RollbackCompleted", result.Message)
	r.publishEvent(ctx, service, events.RollbackCompleted, map[string]string{"reason": reason})
	return r.Client.Status().Update(ctx, service)
}

func (r *EmailServiceReconciler) scale(ctx context.Context, service *emailv1.EmailService) error {
	replicas := desiredReplicas(service)
	r.setPhase(service, state.Scaling, "ScaleStarted", fmt.Sprintf("Scaling email service to %d replicas", replicas))
	r.publishEvent(ctx, service, events.ScaleStarted, map[string]string{"replicas": fmt.Sprintf("%d", replicas)})
	result, err := r.Provider.Scale(ctx, providers.ScaleSpec{ServiceRef: serviceRef(service), Replicas: replicas})
	if err != nil {
		monitoring.ProviderErrors.WithLabelValues(providerName(service.Spec.Provider), "scale").Inc()
		r.setPhase(service, state.Failed, "ScaleFailed", stableError(err))
		return r.Client.Status().Update(ctx, service)
	}
	service.Status.AppliedReplicas = int32(replicas)
	service.Status.Phase = string(state.Healthy)
	r.addCondition(service, "Scale", metav1.ConditionTrue, "ScaleCompleted", result.Message)
	r.addEvent(service, "ScaleCompleted", result.Message)
	r.publishEvent(ctx, service, events.ScaleCompleted, map[string]string{"replicas": fmt.Sprintf("%d", replicas)})
	return r.Client.Status().Update(ctx, service)
}

func (r *EmailServiceReconciler) observeAndUpdate(ctx context.Context, service *emailv1.EmailService) error {
	status, err := r.Provider.Status(ctx, serviceRef(service))
	if err != nil {
		monitoring.ProviderErrors.WithLabelValues(providerName(service.Spec.Provider), "status").Inc()
		r.setPhase(service, state.Failed, "ProviderStatusFailed", stableError(err))
		return r.Client.Status().Update(ctx, service)
	}

	usage, err := r.Provider.CollectUsage(ctx, serviceRef(service))
	if err != nil {
		monitoring.ProviderErrors.WithLabelValues(providerName(service.Spec.Provider), "usage").Inc()
		r.addCondition(service, "UsageCollection", metav1.ConditionFalse, "UsageCollectionFailed", stableError(err))
	} else {
		service.Status.Usage = emailv1.UsageStatus{
			EmailCount:      usage.EmailCount,
			SMTPConnections: usage.SMTPConnections,
			QueueSize:       usage.QueueSize,
			BandwidthBytes:  usage.BandwidthBytes,
		}
		if r.billing() != nil {
			_ = r.billing().PublishUsage(ctx, billing.UsageReport{
				WorkspaceID:     service.Spec.Workspace,
				ServiceID:       service.Name,
				CPUSeconds:      usage.CPUSeconds,
				MemoryBytes:     usage.MemoryBytes,
				StorageBytes:    usage.StorageBytes,
				EmailCount:      usage.EmailCount,
				SMTPConnections: usage.SMTPConnections,
				QueueSize:       usage.QueueSize,
				BandwidthBytes:  usage.BandwidthBytes,
				DomainCount:     usage.DomainCount,
				APIRequests:     usage.APIRequests,
			})
		}
	}

	service.Status.Health = emailv1.HealthStatus{Healthy: status.Health.Healthy, Reason: status.Health.Reason}
	if status.Health.Healthy {
		service.Status.Phase = string(state.Healthy)
		r.addCondition(service, "Ready", metav1.ConditionTrue, "ProviderHealthy", "provider runtime is healthy")
	} else {
		service.Status.Phase = string(state.Failed)
		r.addCondition(service, "Ready", metav1.ConditionFalse, "ProviderUnhealthy", status.Health.Reason)
	}
	service.Status.ObservedGeneration = service.Generation
	return r.Client.Status().Update(ctx, service)
}

func (r *EmailServiceReconciler) setPhase(service *emailv1.EmailService, phase state.EmailServiceState, reason string, message string) {
	service.Status.Phase = string(phase)
	service.Status.ObservedGeneration = service.Generation
	r.addCondition(service, "Lifecycle", metav1.ConditionTrue, reason, message)
	r.addEvent(service, reason, message)
}

func (r *EmailServiceReconciler) addCondition(service *emailv1.EmailService, conditionType string, status metav1.ConditionStatus, reason string, message string) {
	condition := metav1.Condition{
		Type:               conditionType,
		Status:             status,
		ObservedGeneration: service.Generation,
		LastTransitionTime: metav1.Now(),
		Reason:             reason,
		Message:            message,
	}
	service.Status.Conditions = upsertCondition(service.Status.Conditions, condition)
}

func (r *EmailServiceReconciler) addEvent(service *emailv1.EmailService, eventType string, message string) {
	service.Status.Events = append(service.Status.Events, emailv1.ServiceEvent{
		Type:      eventType,
		Message:   message,
		Timestamp: metav1.Now(),
	})
	if len(service.Status.Events) > 20 {
		service.Status.Events = service.Status.Events[len(service.Status.Events)-20:]
	}
}

func (r *EmailServiceReconciler) publishEvent(ctx context.Context, service *emailv1.EmailService, eventType events.Type, attributes map[string]string) {
	if r.events() == nil {
		return
	}
	_ = r.events().Publish(ctx, events.Event{
		Type:        eventType,
		WorkspaceID: service.Spec.Workspace,
		ServiceID:   service.Name,
		Attributes:  attributes,
	})
}

func (r *EmailServiceReconciler) logger() *zap.Logger {
	if r.Logger != nil {
		return r.Logger
	}
	return zap.NewNop()
}

func (r *EmailServiceReconciler) billing() billing.Publisher {
	if r.Billing != nil {
		return r.Billing
	}
	return billing.NoopPublisher{}
}

func (r *EmailServiceReconciler) events() events.Publisher {
	if r.Events != nil {
		return r.Events
	}
	return events.NoopPublisher{}
}

func deploymentSpec(service *emailv1.EmailService) providers.DeploymentSpec {
	return providers.DeploymentSpec{
		ServiceRef: serviceRef(service),
		Provider:   providerName(service.Spec.Provider),
		Version:    service.Spec.Version,
		Plan:       service.Spec.Plan,
		Domains:    domainNames(service.Spec.Domains),
		Resources:  resourceProfile(service.Spec.Resources),
		Storage:    providers.StorageProfile{StorageClass: service.Spec.Storage.StorageClass, Size: service.Spec.Storage.Size},
		Ingress:    providers.IngressProfile{Host: service.Spec.Ingress.Host, TLSSecret: service.Spec.Ingress.TLSSecret},
		Values:     map[string]any{},
		Labels:     service.Spec.Labels,
	}
}

func serviceRef(service *emailv1.EmailService) providers.ServiceRef {
	return providers.ServiceRef{
		ID:          service.Name,
		WorkspaceID: service.Spec.Workspace,
		Namespace:   service.Namespace,
	}
}

func resourceProfile(spec emailv1.ResourceSpec) providers.ResourceProfile {
	replicas := int(spec.Replicas)
	return providers.ResourceProfile{
		WebReplicas:    replicas,
		WorkerReplicas: replicas,
		SMTPReplicas:   replicas,
		CPURequest:     spec.CPU,
		MemoryRequest:  spec.Memory,
	}
}

func backupRequested(service *emailv1.EmailService) bool {
	if service.Annotations == nil {
		return false
	}
	request := service.Annotations[backupRequestedAtAnnotation]
	return request != "" && request != service.Status.LastBackup.RequestID
}

func backupRequestID(service *emailv1.EmailService, reason string) string {
	if service.Annotations != nil && service.Annotations[backupRequestedAtAnnotation] != "" {
		return service.Annotations[backupRequestedAtAnnotation]
	}
	return reason
}

func restoreBackupID(service *emailv1.EmailService) string {
	if service.Annotations == nil {
		return ""
	}
	return service.Annotations[restoreBackupIDAnnotation]
}

func needsUpgrade(service *emailv1.EmailService) bool {
	return service.Spec.Version != "" &&
		service.Status.AppliedVersion != "" &&
		service.Spec.Version != service.Status.AppliedVersion
}

func needsScale(service *emailv1.EmailService) bool {
	replicas := int32(desiredReplicas(service))
	return replicas > 0 &&
		service.Status.AppliedReplicas > 0 &&
		replicas != service.Status.AppliedReplicas
}

func desiredReplicas(service *emailv1.EmailService) int {
	if service.Spec.Resources.Replicas > 0 {
		return int(service.Spec.Resources.Replicas)
	}
	return 2
}

func domainNames(domains []emailv1.DomainSpec) []string {
	names := make([]string, 0, len(domains))
	for _, domain := range domains {
		names = append(names, domain.Name)
	}
	return names
}

func providerName(provider string) string {
	if provider == "" {
		return "postal"
	}
	return provider
}

func stableError(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func upsertCondition(conditions []metav1.Condition, next metav1.Condition) []metav1.Condition {
	for i := range conditions {
		if conditions[i].Type == next.Type {
			conditions[i] = next
			return conditions
		}
	}
	return append(conditions, next)
}
