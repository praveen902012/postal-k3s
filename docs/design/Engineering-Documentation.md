# Engineering Documentation: Managed Email Platform

## Purpose
Provide implementation guidance for engineering, DevOps, SRE, security, backend, frontend, and platform teams. This document is architecture and operations focused and intentionally contains no production code.

## Architecture

```mermaid
flowchart LR
  FE[Frontend Team] --> API[Backend Team]
  API --> Controller[Platform/Controller Team]
  Controller --> Provider[Provider Team]
  Provider --> Runtime[Postal or Future Engine]
  Runtime --> SRE[SRE Operations]
  Runtime --> Security[Security Review]
  Runtime --> Analytics[Data/Analytics]
  Analytics --> Billing[Billing Integration]
```

## Engineering Ownership
- Backend team owns public APIs, authorization integration, state models, errors, and API documentation.
- Controller team owns lifecycle reconciliation, finalizers, drift detection, Kubernetes state, and provider orchestration.
- Provider team owns engine plugins and conformance.
- Frontend team owns dashboard workflows and customer-facing states.
- Workers team owns DNS polling, usage aggregation, webhooks, backups, and cleanup.
- SRE owns runbooks, SLOs, alerts, dashboards, incident response, capacity, and disaster recovery.
- Security owns threat modeling, RBAC, secret handling, abuse controls, audit logging, and supply-chain policy.

## Interfaces

```mermaid
sequenceDiagram
  participant FE as Frontend
  participant API as Backend API
  participant C as Controller
  participant P as Provider
  participant W as Workers
  FE->>API: Product workflow request
  API->>API: Auth/RBAC/Billing checks
  API->>C: Desired state command
  C->>P: Provider lifecycle method
  P-->>C: Normalized result
  C-->>API: Deployment status
  W->>API: Normalized events and usage
  API-->>FE: Stable customer state
```

Public API rules:
- No Postal names in endpoint paths, response fields, errors, docs, dashboard labels, or SDKs.
- Use stable resources: deployment, domain, credential, message, event, webhook, analytics, plan.
- Map provider errors to platform error codes.
- Include request IDs and audit event IDs for all mutations.

Provider API rules:
- Provider-specific configuration is accepted only through provider manifests and internal config objects.
- Provider conformance tests are mandatory.
- Provider methods must be idempotent where lifecycle reconciliation can retry.

## Development Workflow
1. Update ADR/PDD/SDD and module docs before changing implementation.
2. Add or update API documentation before adding endpoints.
3. Add provider conformance tests before enabling provider behavior.
4. Add operational runbooks and alerts before production rollout.
5. Add dashboard states only after backend state transitions are documented.

## Kubernetes Implementation Guidance
Namespaces:
- Platform services run in `managed-email-system`.
- Customer runtimes run in workspace namespaces provisioned by the existing platform.

Required workspace resources:
- Deployments or StatefulSets.
- Services.
- Ingress when needed.
- Secrets.
- ConfigMaps.
- PVCs.
- NetworkPolicies.
- ResourceQuotas.
- LimitRanges.
- PodDisruptionBudgets.
- HorizontalPodAutoscalers.
- ServiceMonitors.
- PrometheusRules.
- Jobs and CronJobs.

```mermaid
flowchart TB
  subgraph managed-email-system
    API[API]
    CTRL[Controller]
    WORK[Workers]
    WEB[Frontend]
  end
  subgraph workspace-a
    ENGINE[Provider Runtime]
    DB[Database]
    MQ[Queue]
    SEC[Secrets]
    OBS[ServiceMonitor]
    NET[NetworkPolicy]
  end
  CTRL --> ENGINE
  WORK --> OBS
```

## Operational Considerations
Deployment:
- Use Helm with atomic upgrades for platform services.
- Use controller-driven lifecycle for workspace runtimes.
- Do not mutate workspace runtime resources manually except during documented incident response.

Monitoring:
- Dashboards must show platform API health, controller reconciliation, worker queues, provider runtime health, SMTP metrics, queue metrics, DNS verification, billing export, backup status, and upgrade status.

Logging:
- Include workspace ID, deployment ID, request ID, lifecycle operation, provider name, and normalized error code.
- Redact secrets, tokens, message bodies, DKIM private keys, SMTP passwords, and webhook signatures.

Tracing:
- Propagate request IDs from API gateway through backend, controller, workers, provider, and webhook processor.

## Failure Modes And Runbook Hooks
- Pod crash: inspect deployment events, logs, restart count, resource limits, and recent config changes.
- Node failure: verify rescheduling, PDB compliance, and queue health.
- Database failure: trigger database operator recovery and pause destructive lifecycle operations.
- Queue failure: stop consumers if corruption is suspected, snapshot state, quarantine poison jobs.
- SMTP failure: run synthetic SMTP checks and inspect provider health.
- DNS failure: pause verification state changes and surface degraded status.
- High bounce or complaint rate: enforce abuse policy, notify workspace admins, and notify trust team.
- Backup failure: block risky upgrades and mark deployment with backup warning.
- Upgrade failure: rollback chart/provider version and verify health gates.

## Scaling Strategy
- Backend: HPA on CPU, latency, and request rate.
- Controller: leader election plus standby replicas; limit reconciliation concurrency.
- Workers: HPA on queue depth and job latency.
- Webhook Processor: scale on webhook delivery backlog.
- Analytics: partition by workspace and time; precompute dashboard summaries.
- Provider runtimes: scale by plan, queue depth, SMTP throughput, CPU, memory, and delivery latency.

## Security Considerations
- Enforce workspace RBAC at API boundary.
- Use service-account least privilege.
- Use default-deny network policy.
- Use TLS for APIs and SMTP submission.
- Hash API keys and SMTP passwords.
- Rotate credentials and DKIM selectors.
- Scan images and Helm charts in CI.
- Maintain audit logs for all mutations.
- Enforce rate limits and abuse thresholds.

## CI/CD Requirements
Pipelines:
- Documentation validation.
- API schema validation.
- Unit tests.
- Integration tests.
- Provider conformance tests.
- Helm lint.
- Helm template.
- Container build.
- Container scan.
- Security scan.
- Helm package.
- Deploy to staging.
- Smoke tests.
- Production rollout with approval.
- Rollback workflow.

```mermaid
flowchart LR
  PR[Pull Request] --> Docs[Docs Validation]
  Docs --> Test[Tests]
  Test --> Helm[Helm Lint and Template]
  Helm --> Scan[Container and Security Scan]
  Scan --> Stage[Staging Deploy]
  Stage --> Smoke[Smoke Tests]
  Smoke --> Prod[Production Rollout]
  Prod --> Monitor[Post Deploy Monitoring]
```

## Testing Strategy
- Unit tests: state transitions, validation, authz guards, provider adapters.
- Integration tests: backend-controller-provider workflows.
- API tests: documented request/response/error/rate-limit behavior.
- SMTP tests: credential auth, STARTTLS, verified sender enforcement, delivery event creation.
- Helm tests: chart rendering, values validation, policies, resource names.
- Load tests: SMTP throughput, API reads, webhook delivery, analytics queries.
- Chaos tests: pod deletion, node loss, queue delay, DNS timeout, secret rotation.
- Disaster recovery tests: backup restore, cluster recovery, provider migration.
- Security tests: RBAC, network policy, secret redaction, abuse thresholds.

## Upgrade And Engine Replacement
Engine replacement must preserve public API, credentials where possible, domain state, analytics continuity, billing continuity, webhooks, and customer-facing status. Replacement flow:
1. Certify target provider through conformance tests.
2. Export provider-neutral state.
3. Create backup.
4. Deploy target provider in shadow mode where possible.
5. Validate SMTP, DNS, events, metrics, and analytics.
6. Cut over traffic.
7. Monitor error and delivery metrics.
8. Roll back on failed gates.

## Design Decisions
- Documentation changes precede production code.
- Product API is provider-neutral.
- Postal is never customer-visible.
- The controller owns lifecycle.
- Providers are plugins.
- Every service is independently deployable.
- Kubernetes is the runtime contract.

## Trade-Offs
Advantages:
- Teams can build independently against stable contracts.
- Postal can be replaced.
- Enterprise review has clear security and operations boundaries.
- Multi-tenancy is explicit.

Disadvantages:
- More contract and conformance testing.
- More initial documentation and platform scaffolding.
- Dedicated workspace runtimes require capacity planning.

Alternatives considered:
- Postal-as-a-service UI, shared global MTA, and commercial SMTP passthrough were rejected because they weaken the product abstraction or tenant isolation.

## Future Improvements
- Provider certification framework.
- Dedicated IP pool manager.
- Regional routing controller.
- Managed DNS automation.
- Inbound routing.
- AI deliverability assistant.
- Customer-owned Kubernetes deployment mode.
