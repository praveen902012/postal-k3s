# workers Troubleshooting

## Purpose
Async jobs for DNS checks, usage aggregation, cleanup, backup, recovery, and event normalization.

## Architecture
```mermaid
flowchart LR
  API[Backend API] --> Module[workers]
  Module --> K8s[Kubernetes]
  Module --> Obs[Monitoring and Logging]
  Module --> Audit[Audit Log]
```

## Production Requirements
- Follow the documentation-first rule before implementation changes.
- Document every environment variable, Secret, ConfigMap, Kubernetes resource, API contract, deployment command, test, upgrade, rollback, backup, recovery, scaling behavior, and limitation that applies to this module.
- Integrate with existing platform services instead of rebuilding them.

## Configuration
All future configuration must be listed in this file before use, including default value, allowed values, secret classification, rotation approach, and operational owner.

## Deployment
```bash
npm run docs:validate
helm lint helm/managed-email
```

## Operations
- Monitor health, logs, metrics, resource consumption, queue depth, and error rates.
- Use workspace namespace labels to correlate resources and incidents.
- Record customer-visible state changes in the audit log.

## Security
- Use least privilege RBAC, TLS, NetworkPolicies, secret rotation, audit logging, and image scanning.
- Never log credentials, tokens, SMTP passwords, API keys, DKIM private keys, or customer message bodies.

## Testing
Tests must cover happy path, validation errors, authorization failures, retry behavior, rollback behavior, and operational failure modes relevant to this module.
