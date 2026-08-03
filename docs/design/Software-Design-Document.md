# Software Design Document: Managed Email Platform

## Purpose
Define the software architecture, component boundaries, interfaces, lifecycle, failure behavior, scaling model, and security posture for implementing the managed email platform. The design intentionally avoids production code and focuses on team-aligned contracts.

## Architecture

```mermaid
flowchart LR
  Gateway[API Gateway] --> API[Email Platform API]
  API --> Authz[Existing Auth/RBAC]
  API --> Workspace[Existing Workspace Service]
  API --> Billing[Existing Billing]
  API --> Config[Configuration Manager]
  API --> Domain[Domain Verification Service]
  API --> Credential[SMTP Credential Service]
  API --> Analytics[Analytics Service]
  API --> Logs[Log Query API]
  Config --> Controller[Email Service Controller]
  Controller --> Deploy[Deployment Manager]
  Deploy --> Provider[Email Engine Provider Interface]
  Provider --> Postal[Postal Provider]
  Provider --> Future[Future Providers]
  Domain --> DNS[Existing DNS Management]
  Credential --> Secrets[Existing Secret Management]
  Postal --> K8s[Kubernetes API]
  Events[Engine Events] --> Usage[Usage Collector]
  Usage --> BillingAdapter[Billing Adapter]
  Events --> Webhook[Webhook Processor]
  Events --> Analytics
```

## Core Components

### Email Platform API
Responsibilities: expose public REST APIs, validate JWTs and workspace roles, enforce product state transitions, call billing/workspace services, persist product state, and return normalized errors.
Interfaces: API Gateway, Workspace Service, Billing, Configuration Manager, Domain Verification Service, Credential Service, Analytics Service.
Dependencies: existing auth, RBAC, billing, workspace management, database, logging, monitoring.
Scaling: stateless horizontal replicas.
Failure scenarios: billing unavailable, workspace lookup failure, database unavailable, invalid state transition.

### Email Service Controller
Responsibilities: own lifecycle reconciliation, finalizers, desired state application, drift detection, status updates, and provider orchestration.
Interfaces: Configuration Manager, Deployment Manager, Provider Interface, Kubernetes API, Health Monitor.
Dependencies: Kubernetes, Helm, secret management, monitoring, provider plugins.
Scaling: multiple replicas with leader election for reconciliation.
Failure scenarios: stuck finalizer, failed provider action, conflicting desired state, Kubernetes API throttling.

### Deployment Manager
Responsibilities: render and apply Helm releases or manifests, manage chart versions, verify readiness, coordinate rollbacks.
Interfaces: Controller, Kubernetes API, Helm registry.
Dependencies: Helm, Kubernetes, namespace provisioning, resource quotas.
Scaling: controlled concurrency per cluster and namespace.
Failure scenarios: Helm upgrade failure, immutable field error, quota exhaustion, unavailable storage class.

### Domain Verification Service
Responsibilities: create domain records, poll DNS, verify SPF/DKIM/DMARC, track certificate readiness, surface remediation.
Interfaces: Backend API, DNS management, cert-manager, workers.
Dependencies: DNS resolvers, existing DNS service, cert-manager, provider requirements.
Scaling: worker pool with rate-limited DNS checks.
Failure scenarios: DNS propagation delay, wrong TXT value, missing CNAME, certificate pending.

### SMTP Credential Service
Responsibilities: create SMTP/API credentials, hash secrets, rotate credentials, revoke credentials, map credentials to deployments.
Interfaces: Backend API, Secret Manager Adapter, provider runtime.
Dependencies: existing secret management, audit logging.
Scaling: stateless with database and secret backend.
Failure scenarios: secret backend unavailable, credential leak, rotation partial failure.

### Webhook Processor
Responsibilities: deliver normalized events to customer endpoints, sign payloads, retry failures, disable failing endpoints after policy thresholds.
Interfaces: Event Processor, customer HTTPS endpoints, notification service.
Dependencies: queue, secret management, logging.
Scaling: horizontal workers by delivery queue depth.
Failure scenarios: customer endpoint timeout, invalid TLS, repeated non-2xx responses.

### Analytics Service
Responsibilities: aggregate delivery, bounce, complaint, queue, domain, usage, and billing metrics.
Interfaces: Usage Collector, API, dashboard, monitoring.
Dependencies: event store, metrics backend, logging.
Scaling: partition by workspace and time.
Failure scenarios: delayed ingestion, partial event loss, expensive dashboard query.

### Billing Adapter
Responsibilities: export resource, email, storage, API, queue, and add-on usage to existing billing without engine coupling.
Interfaces: Usage Collector, existing billing service.
Dependencies: billing API, event store.
Scaling: batch workers with idempotent exports.
Failure scenarios: billing API unavailable, duplicate export, late usage event.

### Usage Collector
Responsibilities: ingest normalized engine events, deduplicate them, persist raw and aggregate facts, feed billing and analytics.
Interfaces: Provider event streams, analytics, billing adapter.
Dependencies: queue, database, metrics.
Scaling: partitioned consumers.
Failure scenarios: event backlog, duplicate events, provider event schema mismatch.

### Queue Manager
Responsibilities: manage control-plane job queues and observe provider queue health.
Interfaces: workers, controller, provider telemetry.
Dependencies: Redis/RabbitMQ or existing queue service.
Scaling: by queue depth and job latency.
Failure scenarios: queue corruption, poison message, backlog growth.

### Notification Service
Responsibilities: notify users and operators about deployment, DNS, billing, abuse, upgrade, backup, and incident events.
Interfaces: backend, workers, existing notification channels.
Dependencies: notification provider, templates, audit log.
Scaling: horizontal workers.
Failure scenarios: failed notification provider, duplicate notification.

### Configuration Manager
Responsibilities: validate desired state, plan settings, provider selection, engine version, resource profile, and lifecycle state.
Interfaces: backend, controller, billing, provider registry.
Dependencies: database, feature flags, plan catalog.
Scaling: stateless.
Failure scenarios: invalid plan mapping, incompatible provider version.

### Backup Manager
Responsibilities: schedule backups, trigger pre-upgrade backups, verify backup integrity, coordinate restores.
Interfaces: controller, provider interface, object storage, database backup tooling.
Dependencies: object storage, database operator, secret management.
Scaling: controlled by workspace and cluster limits.
Failure scenarios: incomplete backup, object storage unavailable, restore validation failure.

### Upgrade Manager
Responsibilities: plan zero-downtime upgrades, check compatibility, orchestrate canaries, trigger rollbacks.
Interfaces: controller, deployment manager, provider interface, health monitor.
Dependencies: Helm, provider registry, backup manager.
Scaling: rate-limited rollout batches.
Failure scenarios: failed migration, readiness regression, incompatible engine version.

### Secret Manager Adapter
Responsibilities: abstract secret storage and rotation across the existing secret-management system and Kubernetes runtime secrets.
Interfaces: credential service, provider plugins, controller.
Dependencies: secret backend, Kubernetes Secrets.
Scaling: stateless.
Failure scenarios: unavailable secret backend, stale mounted secret, rotation mismatch.

### Health Monitor
Responsibilities: run readiness checks, SMTP probes, provider health checks, queue checks, synthetic sends, and SLO classification.
Interfaces: controller, monitoring, dashboard, alerting.
Dependencies: metrics backend, provider interface.
Scaling: distributed probes per workspace or region.
Failure scenarios: false positive alert, probe blocked by network policy, synthetic recipient failure.

## Email Engine Abstraction

```mermaid
sequenceDiagram
  participant C as Controller
  participant I as Provider Interface
  participant P as Postal Provider
  participant K as Kubernetes
  C->>I: deploy(spec)
  I->>P: Validate provider spec
  P->>K: Apply Postal resources
  K-->>P: Runtime status
  P-->>I: Normalized endpoints and health
  I-->>C: ProviderResult
```

Provider methods:
- deploy(deploymentSpec): create runtime resources.
- initialize(deploymentId): perform first-boot setup and health gates.
- upgrade(versionSpec): move to compatible runtime version.
- scale(scaleSpec): adjust replicas and resource profiles.
- suspend(reason): stop accepted sends while preserving data.
- resume(): reactivate runtime.
- delete(retentionPolicy): delete runtime after final backup or retention decision.
- backup(backupSpec): create restorable point-in-time artifact set.
- restore(restoreSpec): restore runtime and validate integrity.
- rotateSecrets(secretSpec): rotate engine and SMTP secrets.
- healthCheck(): return normalized health.
- getRuntimeEndpoints(): return SMTP/API/internal endpoints.
- getMetrics(): return normalized metrics.
- getEvents(cursor): return normalized delivery events.

Provider conformance:
- Every provider must pass lifecycle, event, metrics, backup, restore, credential, and failure-mode tests.
- Provider-specific fields stay inside provider configuration and are not exposed in public APIs.
- Provider errors are mapped to stable platform error codes.

## Kubernetes Architecture

```mermaid
flowchart TB
  subgraph Platform[managed-email-system]
    API[Backend API]
    C[Controller]
    W[Workers]
    FE[Frontend]
  end
  subgraph WorkspaceA[workspace-a]
    EP[Email Runtime Provider]
    SVC[Services]
    ING[Ingress]
    SEC[Secrets]
    PVC[PVCs]
    NP[NetworkPolicies]
    HPA[HPAs]
    PDB[PDBs]
    SM[ServiceMonitors]
  end
  C --> WorkspaceA
  EP --> DB[PostgreSQL Operator Resource]
  EP --> MQ[RabbitMQ]
  EP --> RC[Redis Config]
```

Workspace namespace resources:
- Deployments/StatefulSets for engine web, SMTP, workers, and provider-specific services.
- Services for internal and external traffic.
- Ingress and certificates for API or dashboard-facing runtime endpoints when needed.
- Secrets for engine, SMTP, DKIM, database, RabbitMQ, Redis, webhook, and backup credentials.
- PVCs for stateful engine components that require durable storage.
- NetworkPolicies with default deny.
- HPAs, PDBs, ResourceQuotas, LimitRanges, node affinity, anti-affinity, and topology spread constraints.
- ServiceMonitors, PrometheusRules, Jobs, and CronJobs.

Scheduling:
- Spread replicas across nodes and zones.
- Use node affinity for high-throughput SMTP or storage-sensitive workloads.
- Apply taints/tolerations only through plan-approved profiles.

## Lifecycle

```mermaid
stateDiagram-v2
  [*] --> Created
  Created --> Deploying
  Deploying --> Initializing
  Initializing --> PendingVerification
  PendingVerification --> Active
  Active --> Upgrading
  Upgrading --> Active
  Active --> Scaling
  Scaling --> Active
  Active --> Suspended
  Suspended --> Active
  Active --> BackingUp
  BackingUp --> Active
  Active --> Restoring
  Restoring --> Active
  Active --> Migrating
  Migrating --> Active
  Active --> Deleting
  Deleting --> Deleted
  Upgrading --> RollingBack
  RollingBack --> Active
```

Lifecycle rules:
- Create records desired state only.
- Deploy creates runtime resources.
- Initialize configures provider runtime and validates health.
- Verify confirms DNS, DKIM, SPF, DMARC, and certificates.
- Activate opens SMTP/API send paths.
- Upgrade performs backup, compatibility check, rollout, health gates, and audit logging.
- Scale adjusts plan-approved resources.
- Suspend disables sends but preserves data.
- Resume re-enables sends after policy checks.
- Delete finalizes backup/retention and removes runtime resources.
- Restore recreates runtime from backup and validates integrity.
- Migration moves between provider versions or providers without public API changes.
- Rollback returns to prior known-good version after failed upgrade.

## Domain Management
Domain verification records:
- SPF TXT record authorizing the managed email platform.
- DKIM TXT record generated per domain or deployment.
- DMARC TXT record with minimum recommended policy.
- Return-path CNAME or MX record for bounce handling.
- Tracking CNAME when tracking features are enabled.
- Certificate records or HTTP/DNS challenges when required.

Failure recovery:
- Show exact expected and observed values.
- Retry DNS checks with backoff.
- Keep mail sending disabled for unverified domains.
- Rotate DKIM selectors without downtime by publishing new selectors before retiring old ones.

## Billing Integration
Billing dimensions:
- Resource billing: runtime size, replicas, storage, dedicated IPs.
- Email billing: accepted, delivered, bounced, rejected, and retried messages.
- Storage billing: logs, events, backups, retained metadata.
- API billing: API calls above plan thresholds.
- Queue billing: sustained backlog or reserved throughput where relevant.

Billing must consume normalized platform usage events, not Postal data directly.

```mermaid
flowchart LR
  Engine[Engine Events] --> Normalize[Usage Collector]
  Normalize --> Meter[Billing Adapter]
  Meter --> Billing[Existing Billing]
  Normalize --> Analytics[Analytics]
```

## Monitoring
Metrics:
- SMTP accepts, rejects, deferrals, bounces, complaints, and delivery latency.
- Queue depth, oldest message age, retry count, poison jobs.
- Worker throughput, lag, failures, and retry rates.
- Domain verification status and DNS check latency.
- API latency, error rate, saturation, and rate-limit events.
- Billing export success, lag, and duplicate prevention.
- Health checks, synthetic SMTP sends, and provider readiness.

Alerts:
- Queue backlog growth.
- High bounce or complaint rate.
- SMTP failure rate.
- DNS verification stuck.
- Certificate expiry.
- Database, queue, or storage failures.
- Backup failure.
- Upgrade failure.

## Upgrade Strategy

```mermaid
sequenceDiagram
  participant U as Upgrade Manager
  participant B as Backup Manager
  participant P as Provider
  participant H as Health Monitor
  U->>P: Check compatibility
  U->>B: Create pre-upgrade backup
  B-->>U: Backup verified
  U->>P: upgrade(versionSpec)
  P-->>U: Rollout status
  U->>H: Run health gates
  H-->>U: Healthy
  U->>U: Mark upgrade complete
```

Zero downtime requirements:
- Use rolling updates, PDBs, readiness gates, and drain-safe workers.
- Run database migrations with compatibility windows.
- Keep old and new event schemas readable during migration.
- Roll back automatically on failed health gates.
- Support engine replacement by migrating through provider-neutral backup/export/import contracts.

## Disaster Recovery
Scenarios:
- Node failure: Kubernetes reschedules workloads; PDBs preserve availability.
- Cluster failure: restore control-plane state, workspace desired state, backups, secrets, and DNS mappings in recovery cluster.
- Database failure: restore from PostgreSQL operator backups and validate schema/version.
- SMTP failure: reroute through healthy runtime or suspend sends depending on provider state.
- Queue corruption: restore from backup where possible, quarantine poison messages, replay normalized events.
- Secret loss: recover from secret management backups or rotate credentials and notify customers.
- DNS failure: mark verification checks degraded and avoid destructive state changes.

## Security
Use existing auth and RBAC for users. Use least-privilege service accounts for platform services. Apply NetworkPolicies, TLS, audit logging, image scanning, container hardening, credential hashing, secret rotation, rate limiting, bounce and complaint thresholds, and abuse suspension workflows.

Threat model:
- Credential theft.
- Unauthorized workspace access.
- Sending abuse or spam.
- Provider escape across tenants.
- Message metadata leakage.
- DNS hijack or misconfiguration.
- Supply-chain compromise.
- Webhook exfiltration.

## Future Roadmap
- Dedicated IP pools with warmup automation.
- Multiple email engines and provider selection.
- Regional deployments and global routing.
- Bring Your Own SMTP and Bring Your Own IP.
- Managed DNS.
- Templates, campaigns, inbound email.
- AI deliverability assistant.
- Customer-owned Kubernetes and hybrid deployments.

## Design Decisions, Trade-Offs, And Alternatives
Design decisions:
- Keep Postal hidden.
- Keep business logic provider-neutral.
- Keep public API stable.
- Use dedicated workspace runtime isolation.
- Reconcile Kubernetes state through the controller.

Alternatives considered:
- Direct Postal exposure, shared Postal pools, custom MTA first, and commercial-provider-only architecture.

Advantages:
- Long-term maintainability, modularity, enterprise isolation, and operational clarity.

Disadvantages:
- More upfront design, provider test burden, and higher baseline resource cost.

Future improvements:
- Automated provider certification, regional routing, advanced deliverability automation, and self-service enterprise policies.
