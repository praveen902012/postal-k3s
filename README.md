# Managed Email Platform

Enterprise managed transactional email platform using Postal as the email engine and Kubernetes as the runtime.

## What This Repository Contains
- Documentation-first architecture for a managed SaaS email platform.
- Workspace-scoped Postal deployment model.
- Helm chart scaffolds for platform and workspace components.
- Documentation validation tooling and CI.
- Existing prototype SMTP code retained temporarily under `src/` until migrated into `backend/`.

## Architecture Design Package
- [ADR-0001: Managed Email Platform Architecture](docs/adr/ADR-0001-Managed-Email-Platform-Architecture.md)
- [Product Design Document](docs/design/Product-Design-Document.md)
- [Software Design Document](docs/design/Software-Design-Document.md)
- [Engineering Documentation](docs/design/Engineering-Documentation.md)

## First Milestone
This milestone intentionally adds no production service implementation. It establishes the architecture, repository structure, required documentation set, chart scaffolds, and validation gates that all future code must pass.

## Validate Documentation
```bash
npm run docs:validate
```

## Use The Live Email Deployment
- [Email Delivery Guide for smtp.idlistack.com](docs/operations/Email-Delivery-Guide.md)
- [Production k3s Postal Runtime Deployment](docs/deployment/Production-k3s-Postal-Runtime.md)
- [SMTP Operations](docs/operations/SMTP.md)
- [Live Deployment Log](email-service-controller/docs/Live-Deployment-smtp-idlistack-com.md)

## Deploy Postal To A New k3s Server
```bash
TARGET_HOST=root@203.0.113.10 \
POSTAL_HOST=smtp.example.com \
POSTAL_DOMAIN=example.com \
ACME_EMAIL=admin@example.com \
./scripts/deploy-postal-k3s.sh
```

## Generate Documentation Baseline
```bash
npm run docs:generate
```

## Repository Layout
```text
docs/       Architecture, product, API, deployment, security, operations, and runbooks
helm/       Chart scaffolds for Postal and platform services
backend/    TypeScript API service documentation and future implementation
controller/ Kubernetes reconciliation documentation and future implementation
frontend/   Product UI documentation and future implementation
workers/    Async jobs documentation and future implementation
sdk/        Client SDK documentation and future implementation
postal/     Postal integration documentation
```
