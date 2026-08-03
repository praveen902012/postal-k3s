# Email Service Controller Architecture

## Purpose
Document the controller architecture and boundaries. Postal is currently the only provider implementation, but business logic is provider-neutral and reconciliation works through the `EmailProvider` contract.

## Component Diagram
```mermaid
flowchart TB
  Client[API Client] --> Gin[Gin API Server]
  Gin --> Service[Lifecycle Handlers]
  Service --> Provider[EmailProvider Interface]
  Provider --> Postal[Postal Provider]
  Postal --> Helm[Helm Client]
  Helm --> K8s[Kubernetes API]
  Gin --> DB[(PostgreSQL via GORM)]
  Service --> Events[Domain Events]
  Service --> Billing[Billing Publisher Interface]
  Service --> Metrics[Prometheus Metrics]
  Metrics --> Scrape[/metrics]
```

## Sequence Diagram
```mermaid
sequenceDiagram
  participant C as Client
  participant A as API Server
  participant P as EmailProvider
  participant H as Helm Client
  participant K as Kubernetes
  C->>A: POST /email-services/{id}/deploy
  A->>P: Deploy(deploymentSpec)
  P->>H: Install(releaseSpec)
  H->>K: Apply Helm release
  K-->>H: Release deployed
  H-->>P: ReleaseStatus
  P-->>A: DeploymentResult
  A-->>C: 202 Accepted
```

## Design Decisions
- Use Go for the controller service.
- Use Gin for the REST API.
- Use Viper for configuration, Zap for logging, GORM for PostgreSQL, Prometheus metrics, and provider interfaces for all engine operations.
- Keep Helm behind a client interface so Phase 1 can test without a cluster and later phases can add the real Helm SDK implementation.
- Generate Postal provider Helm values privately so ingress, TLS, DNS, storage, secrets, monitoring, backup, and NetworkPolicy are configured without leaking Postal into public APIs.
- Reconcile `EmailService` status through provider-neutral lifecycle states and normalized events.

## Reconciliation
```mermaid
sequenceDiagram
  participant K as Kubernetes
  participant R as EmailServiceReconciler
  participant P as EmailProvider
  participant E as Event Publisher
  participant B as Billing Publisher
  K->>R: EmailService changed
  R->>R: Determine desired lifecycle state
  alt Requested or Provisioning
    R->>E: DeploymentStarted
    R->>P: Deploy(spec)
    P-->>R: DeploymentResult
    R->>E: DeploymentCompleted
  else Deleting
    R->>P: Delete(spec)
    R->>E: Deleted
  else Running or Healthy
    R->>P: Status(ref)
    R->>P: CollectUsage(ref)
    R->>B: PublishUsage(report)
  end
  R->>K: Update EmailService status
```

## Watched Resources
The reconciler is structured around `EmailService`. The controller-runtime manager should wire watches for `EmailService`, Secrets, Deployments, Pods, Ingress, PVCs, Services, Jobs, and Helm release state. Dependent resource watches should enqueue the owning `EmailService` through labels and owner references.

## Failure Modes
- Missing database DSN blocks process startup.
- Provider errors return normalized `provider_error` responses.
- Helm failures are isolated to provider operations.
- Controller-runtime reconciliation retries must be idempotent.

## Scaling Strategy
Run multiple API replicas. Controller-runtime reconciliation will use leader election in a later phase. Provider workers and reconciliation concurrency must be bounded by workspace and cluster limits.
