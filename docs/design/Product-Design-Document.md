# Product Design Document: Managed Email Platform

## Purpose
Describe the product vision, user experience, market position, and business capabilities for a managed Email-as-a-Service platform. The platform provides one-click email service deployment, domain verification, SMTP credentials, REST APIs, usage analytics, billing integration, monitoring, automatic upgrades, backups, multi-tenancy, and high availability.

## Product Vision
The product exists to let engineering teams send transactional email without operating mail servers, learning MTA internals, or exposing low-level infrastructure to application teams. It gives developers a simple SES-like experience while giving platform teams Kubernetes-native governance, billing, observability, and isolation.

```mermaid
flowchart LR
  Developer[Developer] --> Create[Create Email Service]
  Create --> Verify[Verify Domain]
  Verify --> Credentials[Create SMTP/API Credentials]
  Credentials --> Send[Send Transactional Email]
  Send --> Analytics[View Analytics and Logs]
  Analytics --> Operate[Upgrade, Backup, Scale, Delete]
```

## Target Users
- Developers who need reliable transactional email from applications.
- Workspace administrators who manage domains, credentials, usage, and plans.
- Platform engineers who operate multi-tenant Kubernetes services.
- SRE teams responsible for reliability, alerts, upgrades, backups, and incident response.
- Security teams reviewing tenant isolation, abuse controls, credentials, audit logging, and data handling.

## Problems Solved
- Removes the burden of operating SMTP infrastructure.
- Provides a stable email API and SMTP endpoint independent of engine choice.
- Integrates email usage with existing workspaces, billing, RBAC, quotas, observability, and secrets.
- Makes domain verification, credential rotation, logs, and analytics self-service.
- Enables enterprise isolation through dedicated workspace runtimes.

## Competitive Comparison
Amazon SES:
- Similar: transactional email, domain verification, SMTP/API, usage billing.
- Difference: this platform is Kubernetes-native, workspace-integrated, and provider-pluggable.

SendGrid:
- Similar: APIs, SMTP, analytics, webhooks.
- Difference: this platform prioritizes managed infrastructure isolation and long-term engine replaceability.

Mailgun:
- Similar: domain workflows, logs, routing, webhooks.
- Difference: this product integrates deeply with the existing platform's Kubernetes, billing, and workspace model.

Resend:
- Similar: developer-first API experience.
- Difference: this architecture supports enterprise operations, per-workspace runtime isolation, and multiple engine providers.

Postmark:
- Similar: transactional reliability and message events.
- Difference: this platform is built for private managed deployments and provider abstraction.

## Why Postal Initially
Postal provides a mature open-source delivery engine with SMTP handling, queues, DKIM signing, delivery events, and operational familiarity. It accelerates the first engine implementation. Postal remains beneficial only if hidden behind the provider interface so the product does not inherit Postal-specific UX, APIs, schemas, or operational limitations.

## Architecture

```mermaid
flowchart TB
  User[User] --> Dashboard[Dashboard]
  Dashboard --> Gateway[API Gateway]
  Gateway --> PlatformAPI[Email Platform API]
  PlatformAPI --> Workspace[Workspace Service]
  PlatformAPI --> Billing[Billing Service]
  PlatformAPI --> Controller[Email Service Controller]
  Controller --> Provider[Email Engine Provider]
  Provider --> Runtime[Workspace Email Runtime]
  Runtime --> SMTP[Managed SMTP]
  Runtime --> Events[Delivery Events]
  Events --> Analytics[Analytics]
  Events --> Webhooks[Webhook Processor]
  Analytics --> Billing
```

## User Workflows
Create:
1. User selects Email in a workspace.
2. User chooses plan, region, and sending hostname.
3. Backend validates workspace role and subscription.
4. Controller deploys the email runtime through the provider.
5. Dashboard shows deployment status and next steps.

Domain verification:
1. User adds a domain.
2. Platform returns DNS records for SPF, DKIM, DMARC, tracking, and return path.
3. Verification workers poll DNS.
4. Domain moves from pending to verified or failed with explicit remediation.

Sending:
1. User creates SMTP/API credentials.
2. Application sends through the stable platform SMTP/API endpoints.
3. Engine processes mail and emits normalized events.
4. Analytics, logs, billing, alerts, and webhooks consume normalized events.

Lifecycle:
1. User upgrades plan, suspends, resumes, backs up, restores, or deletes deployment.
2. Controller reconciles desired state.
3. Provider executes engine-specific actions.
4. Backend exposes stable product status.

```mermaid
sequenceDiagram
  participant U as User
  participant D as Dashboard
  participant A as Platform API
  participant C as Controller
  participant P as Provider
  participant E as Engine
  U->>D: Click one-click deploy
  D->>A: Create deployment
  A->>C: Desired state
  C->>P: Deploy engine
  P->>E: Initialize runtime
  E-->>P: Ready
  P-->>C: Health active
  C-->>A: Status active
  A-->>D: Show SMTP/API setup
```

## Design Decisions
- Product terminology uses "email service", "domain", "credential", "message", "event", and "deployment"; it never uses Postal terms.
- The dashboard must expose actionable remediation, not raw engine errors.
- All plan limits and billing events are enforced through platform services.
- Domain records are product-owned abstractions even if a provider needs engine-specific records internally.

## Trade-Offs
Advantages:
- Stable long-term user experience.
- Strong isolation and enterprise readiness.
- Clear implementation boundaries for multiple teams.
- Future providers can be added without redesigning the product.

Disadvantages:
- Higher initial architecture cost.
- More documentation and conformance testing required.
- Dedicated runtimes increase baseline resource usage.

Alternatives considered:
- Offer Postal as a managed app: rejected because the product would be limited by Postal UX and APIs.
- Provide only SMTP relay: rejected because customers need domains, analytics, logs, billing, and lifecycle automation.
- Central shared email runtime: rejected for weaker isolation and harder per-workspace lifecycle controls.

## Operational Considerations
- Customer-facing states must be stable: creating, provisioning, pending_verification, active, degraded, suspended, deleting, deleted.
- Support teams need request IDs, deployment IDs, workspace IDs, normalized errors, and recent lifecycle events.
- All automated upgrade and backup actions must be visible in audit logs.

## Failure Modes
- Deployment provisioning fails: dashboard shows retry and support context.
- Domain verification fails: dashboard shows exact missing or incorrect DNS records.
- SMTP credentials are compromised: admin rotates or revokes credentials and reviews audit logs.
- Sending is suspended for abuse: dashboard shows policy reason and appeal or remediation path.

## Scaling Strategy
- Small plans use smaller dedicated runtimes with lower quotas.
- Enterprise plans receive larger replicas, stronger PDBs, higher queue capacity, and optional dedicated IP pools.
- Analytics queries use pre-aggregated usage tables for dashboard responsiveness.

## Security Considerations
- Only authorized workspace roles can create deployments, domains, credentials, and plan changes.
- Credential values are shown once.
- Logs redact secrets and message bodies by default.
- Abuse prevention includes verified domains, rate limits, bounce thresholds, complaint thresholds, and plan enforcement.

## Future Improvements
- Templates and campaigns.
- Inbound email routing.
- Multi-region global routing.
- Bring Your Own SMTP and IP.
- Managed DNS.
- Customer-owned Kubernetes.
- AI deliverability assistant.
