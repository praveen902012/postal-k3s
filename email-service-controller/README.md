# Email Service Controller

## Purpose
The Email Service Controller is the orchestration layer for the managed Email-as-a-Service platform. It is not an SMTP server and does not replace Postal. It exposes product APIs, reconciles desired email-service lifecycle state, and calls provider interfaces that hide engine-specific behavior.

## Architecture
```mermaid
flowchart LR
  API[API Server] --> Controller[Email Service Controller]
  Controller --> Provider[EmailProvider Interface]
  Provider --> Postal[Postal Provider]
  Postal --> Helm[Helm SDK Client]
  Helm --> K8s[k3s Kubernetes Cluster]
  K8s --> Runtime[Postal Deployment]
```

## Phase 1 Contents
- Go module and API server entrypoint.
- Viper configuration loader.
- Zap logging.
- GORM PostgreSQL connector.
- Provider interface and Postal provider implementation boundary.
- Helm client interface with Phase 1 in-memory implementation.
- Phase 2 Postal provider values generation for ingress, TLS, DNS, storage, secrets, monitoring, backup, and NetworkPolicy.
- Prometheus metrics endpoint and controller chart monitoring resources.
- Phase 3 reconciliation foundation for requested, healthy, failed, and deleting states.
- Domain event publishing and billing usage publishing interfaces.
- Production Helm SDK client with in-memory client retained for tests.
- EmailService CRD type definitions.
- Lifecycle state machine.
- Prometheus metric definitions.
- Billing and domain-event contracts.
- Documentation, chart scaffold, and CI workflow.

## Run
Requires Go 1.24+.

```bash
cp .env.example .env
export EMAIL_CONTROLLER_DATABASE_DSN='postgres://email_controller:email_controller@localhost:5432/email_controller?sslmode=disable'
go run ./cmd/api
```

## Test
```bash
go test ./...
```

## Helm
```bash
helm lint charts/email-service-controller
helm template email-service-controller charts/email-service-controller
```

## Security
Never log credentials, SMTP passwords, API keys, JWTs, DKIM private keys, webhook secrets, or customer message bodies. Business logic must call only `providers.EmailProvider`.
