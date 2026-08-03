# Reconciliation

## Purpose
Describe how the Email Service Controller converges `EmailService` desired state into provider runtime state without coupling to Postal.

## Architecture
```mermaid
flowchart LR
  CRD[EmailService CRD] --> Reconciler[EmailServiceReconciler]
  Reconciler --> State[Lifecycle State Machine]
  Reconciler --> Provider[EmailProvider]
  Reconciler --> Events[Domain Event Publisher]
  Reconciler --> Billing[Billing Usage Publisher]
  Provider --> Runtime[Email Runtime]
  Reconciler --> Status[EmailService Status]
```

## Lifecycle Handling
- Empty status or `Requested` moves toward provider `Deploy`.
- Active services are observed through `Status` and `CollectUsage`.
- Deleting services create a pre-delete backup, call provider `Delete`, then remove the finalizer.
- Version changes create a pre-upgrade backup, run provider `Upgrade`, execute a health gate, and call provider `Rollback` if the gate fails.
- Replica changes call provider `Scale`.
- Manual backup requests use the `email.managed.example.com/backup-requested-at` annotation as an idempotency key.
- Restore requests use the `email.managed.example.com/restore-backup-id` annotation.
- Provider failures increment provider error metrics and set status to `Failed`.
- Recent lifecycle events are retained in `EmailService.status.events`.

## Sequence
```mermaid
sequenceDiagram
  participant K as Kubernetes API
  participant R as Reconciler
  participant P as Provider
  participant B as Billing
  participant E as Events
  K->>R: Reconcile request
  alt Requested
    R->>E: DeploymentStarted
    R->>P: Deploy(spec)
    P-->>R: DeploymentResult
    R->>E: DeploymentCompleted
  else Deleting
    R->>P: Backup(pre_delete)
    R->>P: Delete(spec)
    R->>E: Deleted
  else Version Changed
    R->>P: Backup(pre_upgrade)
    R->>P: Upgrade(version)
    R->>P: Health()
    opt Health Gate Failed
      R->>P: Rollback(previous revision)
    end
  else Replicas Changed
    R->>P: Scale(replicas)
  else Steady State
    R->>P: Status(ref)
    R->>P: CollectUsage
    P-->>R: UsageSnapshot
    R->>B: PublishUsage
  end
  R->>K: Status update
```

## Design Decisions
- Keep controller logic provider-neutral.
- Use provider methods for lifecycle, health, and usage.
- Publish usage to billing but do not calculate invoices.
- Publish domain events but do not bind the controller to RabbitMQ directly in this phase.
- Use finalizers to prevent deleting provider runtime before backup and cleanup complete.

## Operational Considerations
- Reconciliation is intentionally idempotent because Kubernetes may retry frequently.
- Provider errors should be stable enough for alerting and customer support.
- Billing and event publish failures should be retried by dedicated workers in a later phase.

## Failure Modes
- Kubernetes get/update failure returns a reconciliation error and requeues.
- Provider deploy failure marks status `Failed` and emits `DeploymentFailed`.
- Provider status failure marks status `Failed`.
- Upgrade health-gate failure attempts provider rollback and emits rollback events.
- Backup or restore failure marks status `Failed` and leaves the finalizer in place when deletion is pending.
- Usage collection failure records a condition but should not block health observation forever.

## Scaling Strategy
Run multiple controller replicas with leader election. Bound reconciliation concurrency per cluster and per workspace to avoid noisy-neighbor effects.
