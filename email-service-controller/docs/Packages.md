# Package Documentation

## Purpose
Document Phase 1 package responsibilities, public interfaces, examples, and sequence flows. Package-level Godoc comments exist on exported interfaces and constructors; this document is the package index for engineering review.

## Package Architecture
```mermaid
flowchart LR
  cmdapi[cmd/api] --> internalapi[internal/api]
  internalapi --> providers[internal/providers]
  providers --> postal[internal/providers/postal]
  postal --> helm[internal/helm]
  internalapi --> config[internal/config]
  internalapi --> database[internal/database]
  internalapi --> monitoring[internal/monitoring]
  controller[internal/controller] --> providers
  billing[internal/billing] --> usage[Usage Reports]
  events[internal/events] --> audit[Domain Events]
  state[pkg/state] --> controller
```

## Packages
| Package | Responsibility | Public Interface |
| --- | --- | --- |
| `cmd/api` | Process bootstrap, graceful shutdown, dependency wiring | API binary |
| `api/v1` | EmailService CRD type definitions | `EmailService`, `EmailServiceSpec`, `EmailServiceStatus` |
| `internal/api` | Gin REST API route surface | `NewServer`, `Router` |
| `internal/config` | Viper configuration loading | `Load`, `Config` |
| `internal/database` | GORM PostgreSQL connection | `Connect` |
| `internal/logging` | Zap logger construction | `New` |
| `internal/providers` | Engine-neutral provider contract | `EmailProvider` |
| `internal/providers/postal` | Postal provider implementation boundary | `NewProvider` |
| `internal/helm` | Helm SDK abstraction | `Client`, `ReleaseSpec`, `ReleaseStatus` |
| `internal/controller` | Controller-runtime reconciliation boundary | `EmailServiceReconciler` |
| `internal/billing` | Usage publishing contract | `Publisher`, `UsageReport` |
| `internal/events` | Domain event names and payload | `Event`, `Type` |
| `internal/monitoring` | Prometheus metric definitions | exported collectors |
| `pkg/state` | Lifecycle state machine | `CanTransition` |

## API Example
```bash
curl -X POST http://localhost:8080/email-services/es_123/deploy \
  -H 'Content-Type: application/json' \
  -H 'X-Workspace-ID: ws_123' \
  -d '{"workspaceId":"ws_123","provider":"postal","plan":"starter"}'
```

## Sequence
```mermaid
sequenceDiagram
  participant Main as cmd/api
  participant API as internal/api
  participant Provider as internal/providers.EmailProvider
  participant Postal as internal/providers/postal
  participant Helm as internal/helm.Client
  Main->>API: NewServer(dependencies)
  API->>Provider: Deploy(spec)
  Provider->>Postal: Provider implementation
  Postal->>Helm: Install(release)
  Helm-->>Postal: ReleaseStatus
  Postal-->>API: DeploymentResult
```

## Design Decisions
- Keep `internal/providers.EmailProvider` as the only engine dependency for business logic.
- Keep the in-memory Helm client so API and provider code can be tested without a cluster.
- Use the Helm SDK client for production operations without shelling out to `helm`.
- Keep state transition rules in `pkg/state` because they are reusable by API, controller, and tests.

## Failure Modes
- Bootstrap fails when required database configuration is missing.
- Provider operation failures are returned as normalized API errors.
- Later reconciliation must retry operations safely because provider methods are expected to be idempotent.

## Future Improvements
- Add package-local README files as packages mature.
- Add generated CRD manifests, manager bootstrap, watches, and owner-reference indexing.
- Add JWT middleware, RBAC enforcement, persistent repositories, and provider conformance tests.
