# Postal Provider Architecture

## Purpose
Describe how the Postal provider satisfies the provider abstraction without leaking Postal-specific details into platform business logic.

## Architecture
```mermaid
flowchart TB
  Spec[DeploymentSpec] --> Defaults[Default Resource, Storage, Ingress, TLS]
  Defaults --> Values[Helm Values]
  Values --> Helm[Helm Client]
  Helm --> Release[Postal Helm Release]
  Release --> Health[Health and Status]
  Release --> SMTP[Managed SMTP Details]
  Release --> Backup[Backup and Restore Jobs]
```

## Design Decisions
- Use neutral input structs from `internal/providers`.
- Keep Postal chart references in provider config.
- Use ExternalDNS and cert-manager annotations through Helm values.
- Use Longhorn as the default storage class through configuration.
- Use generated, deterministic secret names for app, SMTP, DKIM, database, RabbitMQ, and Redis credentials.
- Use atomic Helm upgrades for scale, backup, restore, credential rotation, and runtime upgrades.
- Use Helm rollback for failed upgrade health gates.

## Trade-offs
Advantages:
- API and controller remain engine-neutral.
- Values generation is testable without a cluster.
- Postal-specific operational details stay close to the provider.

Disadvantages:
- Provider abstraction hides some engine-specific controls until they are intentionally promoted to product concepts.
- In-memory Helm client cannot validate real cluster drift or Helm release behavior.

## Operational Considerations
- Each workspace runtime must run in the workspace namespace provided by the platform.
- Helm operations must be atomic with timeouts.
- Credential rotation must be auditable and should trigger runtime reloads in a later phase.
- Health checks must combine Helm status, Kubernetes readiness, SMTP probes, and Postal runtime checks in later phases.

## Scaling Strategy
The provider maps plan-approved replicas to web, SMTP, and worker components. Later phases should use HPA metrics from CPU, memory, SMTP throughput, queue depth, and delivery latency.

## Security Considerations
Provider-generated values reference secret names only. Secret material must be created by secret-management integrations and mounted into runtime workloads by chart templates.

## Sequence
```mermaid
sequenceDiagram
  participant C as Controller
  participant P as Postal Provider
  participant H as Helm Client
  participant K as Kubernetes
  C->>P: Scale(ScaleSpec)
  P->>P: Build replica values
  P->>H: Upgrade(ReleaseSpec)
  H->>K: Apply updated release
  K-->>H: Updated
  H-->>P: ReleaseStatus
  P-->>C: scale_requested
```
