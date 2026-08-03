# Provider Interface

## Purpose
The `providers.EmailProvider` interface prevents business logic from depending on Postal. All current and future providers must implement the same lifecycle and observation methods.

## Methods
- `Deploy`
- `Upgrade`
- `Delete`
- `Scale`
- `Backup`
- `Restore`
- `Health`
- `Status`
- `VerifyDomain`
- `RotateCredentials`
- `CollectMetrics`
- `CollectUsage`
- `GetSMTPDetails`
- `GetDashboardURL`

## Provider Rules
- Never expose provider-specific fields in public API responses.
- Map provider errors to stable platform errors.
- Keep lifecycle methods idempotent because reconciliation retries operations.
- Add conformance tests before enabling a provider in production.
- `CollectUsage` publishes normalized usage to billing and must not expose provider-native counters directly.
- `Status` and `Health` must return platform states that the controller can write to `EmailService.status`.

```mermaid
classDiagram
  class EmailProvider {
    <<interface>>
    Deploy()
    Upgrade()
    Delete()
    Scale()
    Backup()
    Restore()
    Health()
    Status()
    VerifyDomain()
    RotateCredentials()
    CollectMetrics()
    CollectUsage()
  }
  EmailProvider <|.. PostalProvider
  EmailProvider <|.. FutureProvider
```
