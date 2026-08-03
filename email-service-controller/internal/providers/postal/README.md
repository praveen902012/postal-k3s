# Postal Provider

## Purpose
The Postal provider implements the `providers.EmailProvider` interface for the first managed email engine. Postal remains an implementation detail: API handlers, billing, domain management, and controller logic must call only the provider interface.

## Phase 2 Scope
- Generate provider-private Helm values for Postal.
- Configure runtime defaults for web, SMTP, worker, storage, ingress, TLS, DNS, secrets, monitoring, backup, and NetworkPolicy.
- Return managed SMTP details without exposing Postal internals.
- Read health and status through Helm release state.
- Request credential rotation through provider-owned Helm values.
- Produce DNS records for SPF, DKIM, DMARC, return-path, and tracking verification.
- Run backup and restore requests through provider-owned Helm values.
- Run rolling upgrades with preflight backup metadata and health-gate timeout values.
- Roll back Helm releases through the Helm client when upgrade health gates fail.

## Architecture
```mermaid
flowchart LR
  API[API Handlers] --> Interface[EmailProvider Interface]
  Interface --> Postal[Postal Provider]
  Postal --> Values[Provider-private Helm Values]
  Postal --> Helm[Helm Client]
  Helm --> K8s[Kubernetes]
  K8s --> Runtime[Postal Runtime]
```

## Sequence
```mermaid
sequenceDiagram
  participant API as API Handler
  participant P as Postal Provider
  participant H as Helm Client
  API->>P: Deploy(DeploymentSpec)
  P->>P: Generate Helm values
  P->>H: Install(ReleaseSpec)
  H-->>P: ReleaseStatus
  P-->>API: DeploymentResult with managed SMTP details
```

## Provider-private Values
The provider maps neutral product concepts into Postal chart values:
- `workspaceId`
- `serviceId`
- `plan`
- `domains`
- `postal.web`
- `postal.smtp`
- `postal.worker`
- `postal.storage`
- `postal.ingress`
- `postal.secrets`
- `postal.dns`
- `postal.monitoring`
- `postal.backup`
- `postal.networkPolicy`

## Security
- Never log SMTP passwords, API keys, DKIM private keys, JWTs, database passwords, RabbitMQ credentials, Redis credentials, or customer message bodies.
- Secret names may be logged only when useful for operations; secret values must never be logged.
- Credential rotation returns the Kubernetes Secret name, not the secret value.

## Failure Modes
- Helm install or upgrade failure returns a provider error to the API layer.
- Unhealthy release status maps to provider health `Healthy=false`.
- DNS verification remains `dns_check_pending` until a later DNS worker performs real checks.
- Backup and restore currently request chart-driven jobs through Helm values; the chart must implement the actual Jobs in a later runtime chart phase.

## Future Work
- Replace the in-memory Helm client with a Helm SDK implementation.
- Create and rotate real Kubernetes Secrets.
- Read actual Postal status endpoints and Kubernetes resource health.
- Generate and validate real DKIM keys.
- Implement runtime chart backup and restore Jobs.
- Add live Postal/Kubernetes health gates beyond Helm release status.
