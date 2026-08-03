# ADR-0001: Managed Email Platform Architecture

## Status
Accepted

## Purpose
Define the long-term architecture for a managed Email-as-a-Service platform where Postal is the first delivery engine but remains fully hidden behind provider interfaces. The public product surface must remain stable if the underlying engine changes to Haraka, Postfix, OpenSMTPD, Exim, SES, SendGrid, Mailgun, or a custom engine.

## Context
The existing platform already provides Kubernetes, namespace provisioning, authentication, RBAC, billing, quotas, storage classes, monitoring, logging, secret management, certificate management, DNS management, API gateway, user management, and workspace management. The managed email platform integrates with those systems and does not rebuild them.

Customers buy a managed email product, not a Postal deployment. All user workflows must use platform APIs, dashboard screens, SMTP credentials, analytics, and operational state owned by the managed email control plane.

## Decision
Adopt a cloud-native control-plane architecture with a stable product API and a replaceable email-engine plugin model.

```mermaid
flowchart LR
  User[Customer] --> Dashboard[Dashboard]
  App[Customer App] --> Gateway[API Gateway]
  Dashboard --> Gateway
  Gateway --> Backend[Email Platform API]
  Backend --> Billing[Existing Billing]
  Backend --> Workspace[Existing Workspace Service]
  Backend --> Controller[Email Service Controller]
  Controller --> K8s[Kubernetes API]
  Controller --> Provider[Email Engine Provider Interface]
  Provider --> Postal[Postal Provider]
  Provider --> Other[Future Providers]
  K8s --> Namespace[Workspace Namespace]
  Namespace --> Engine[Email Engine Runtime]
  App --> SMTP[Managed SMTP Endpoint]
  SMTP --> Engine
  Engine --> Recipient[Recipient MX]
  Engine --> Events[Delivery Events]
  Events --> Analytics[Analytics and Usage]
  Analytics --> Billing
```

The platform is divided into independently deployable services:

- Email Platform API: product-facing REST API and dashboard backend.
- Email Service Controller: lifecycle owner and reconciler.
- Deployment Manager: Kubernetes and Helm release orchestration.
- Domain Verification Service: DNS, DKIM, SPF, DMARC, and certificate readiness checks.
- SMTP Credential Service: credential issuance, hashing, rotation, and revocation.
- Email Engine Provider Interface: stable lifecycle and runtime contract.
- Postal Provider: first provider implementation.
- Webhook Processor: customer event delivery with retries and signing.
- Analytics Service: aggregated usage, delivery, bounce, and queue metrics.
- Billing Adapter: metering export to existing billing.
- Usage Collector: raw event ingestion and normalization.
- Queue Manager: internal control-plane job queues and engine queue telemetry.
- Notification Service: customer and operator notifications.
- Configuration Manager: validated desired state and plan configuration.
- Backup Manager: backup and restore orchestration.
- Upgrade Manager: version policy, compatibility, rollout, and rollback.
- Secret Manager Adapter: integration with existing secret management.
- Health Monitor: readiness, liveness, synthetic checks, and SLO state.

## Provider Interface
All engines implement the same lifecycle contract. Business logic never calls engine-specific APIs directly.

```mermaid
classDiagram
  class EmailEngineProvider {
    <<interface>>
    deploy(deploymentSpec)
    initialize(deploymentId)
    upgrade(versionSpec)
    scale(scaleSpec)
    suspend(reason)
    resume()
    delete(retentionPolicy)
    backup(backupSpec)
    restore(restoreSpec)
    rotateSecrets(secretSpec)
    healthCheck()
    getRuntimeEndpoints()
    getMetrics()
    getEvents(cursor)
  }
  EmailEngineProvider <|.. PostalProvider
  EmailEngineProvider <|.. HarakaProvider
  EmailEngineProvider <|.. PostfixProvider
  EmailEngineProvider <|.. SesProvider
  EmailEngineProvider <|.. SendGridProvider
  EmailEngineProvider <|.. CustomProvider
```

## Design Decisions
- The customer never sees Postal names, URLs, configuration keys, or operational errors.
- The controller owns lifecycle transitions and finalizers.
- The backend owns product state, authorization, billing checks, and public API contracts.
- Provider plugins own engine-specific rendering, installation, upgrade, backup, health, and event collection.
- Kubernetes namespaces provide tenancy boundaries.
- All mutable infrastructure state is reconciled from desired state.
- Every component is horizontally scalable unless it is explicitly a leader-elected controller path.
- Metrics, logs, audit events, and billing events are normalized before leaving the engine boundary.

## Sequence

```mermaid
sequenceDiagram
  participant U as User
  participant G as API Gateway
  participant A as Email Platform API
  participant B as Billing
  participant C as Email Service Controller
  participant P as Provider Interface
  participant K as Kubernetes
  participant E as Email Engine
  U->>G: Create email service
  G->>A: POST /email/deployments
  A->>B: Validate subscription and limits
  A->>C: Submit desired deployment
  C->>P: deploy(spec)
  P->>K: Render/apply engine resources
  K->>E: Start runtime
  P-->>C: Runtime endpoints and health
  C-->>A: Status: active
  A-->>U: Deployment ready
```

## Trade-Offs
Advantages:
- Postal can be replaced without changing product workflows.
- Teams can implement backend, controller, UI, workers, and providers independently.
- Workspace isolation supports enterprise security and plan-based scaling.
- Provider normalization protects analytics, billing, monitoring, and API contracts.

Disadvantages:
- Provider abstraction adds design and testing overhead.
- Some Postal-specific optimizations may be hidden behind generic interfaces.
- Per-workspace dedicated runtimes cost more than shared infrastructure.
- Engine replacement requires provider compatibility certification.

Alternatives considered:
- Expose Postal directly: rejected because it couples product UX and API to one engine.
- Shared global Postal cluster: rejected for weaker tenant isolation and harder enterprise controls.
- Build a custom MTA first: rejected because Postal accelerates initial delivery while the provider boundary preserves optionality.
- Use only commercial SMTP providers: rejected because it limits deployment control and margins for managed dedicated infrastructure.

## Operational Considerations
- Use health monitors and synthetic SMTP checks per deployment.
- Run provider conformance tests before enabling a provider in production.
- Export normalized events for billing, analytics, and webhooks.
- Gate upgrades with preflight checks, backups, compatibility rules, and rollback plans.
- Track engine version, chart version, provider version, schema version, and migration state separately.

## Failure Modes
- Provider deploy failure: controller marks deployment degraded and exposes actionable platform error.
- Engine queue growth: autoscale workers where possible and alert on backlog thresholds.
- DNS verification failure: keep domain pending, show exact missing records, and retry polling.
- Billing unavailable: block new paid mutations, allow existing mail flow within configured grace rules.
- Secret loss: restore from secret management backups or rotate credentials and invalidate old values.
- Engine replacement failure: rollback provider version or restore prior engine from backup.

## Scaling Strategy
- Backend, webhook processor, analytics, usage collector, notification service, and workers scale horizontally.
- Controller uses leader election for reconciliation safety and horizontal replicas for availability.
- Provider runtimes scale by plan using HPA, queue depth, SMTP throughput, CPU, memory, and custom metrics.
- Analytics stores should partition by workspace, deployment, and event date.

## Security Considerations
- Use platform RBAC and workspace authorization for every API request.
- Keep credentials in the existing secret-management system and Kubernetes Secrets only where runtime access is required.
- Hash API keys and SMTP passwords at rest.
- Require TLS for dashboard/API traffic and STARTTLS/TLS for SMTP submission.
- Apply default-deny NetworkPolicies.
- Never log message bodies, SMTP passwords, API keys, DKIM private keys, JWTs, or webhook secrets.

## Future Improvements
- Dedicated IP pools and warmup automation.
- Multi-region active-active routing.
- Bring Your Own SMTP and Bring Your Own IP.
- Managed DNS automation.
- Inbound email.
- Templates, campaigns, and advanced deliverability tools.
- Customer-owned Kubernetes and hybrid deployments.
- AI deliverability assistant.
