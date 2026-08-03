# Product Requirements

## Goal
Provide a managed transactional email service where users can create a workspace, subscribe to a plan, deploy Postal in one click, verify domains, configure SMTP/API credentials, send email, inspect analytics and logs, upgrade plans, and delete deployments.

## Personas
- Developer integrating transactional email into an application.
- Workspace administrator managing domains, credentials, usage, and plans.
- Platform operator supporting incidents, upgrades, capacity, and abuse response.

## Core Workflows
1. User opens a workspace and selects Email.
2. Backend validates subscription and plan limits.
3. User creates an email deployment.
4. Controller provisions the dedicated workspace Postal stack.
5. User adds and verifies a sending domain.
6. User creates SMTP/API credentials.
7. Application sends transactional mail through Postal.
8. User views delivery analytics, logs, bounces, and usage.
9. User upgrades plan or deletes deployment.

## Non-Goals
- Do not rebuild authentication, billing, workspace management, Kubernetes provisioning, monitoring, logging, object storage, Redis, ingress, DNS, or certificates.
- Do not expose raw Postal administration as the main product interface.

## Success Criteria
- One-click Postal deployment per workspace namespace.
- Domain verification status is clear and auditable.
- SMTP/API credentials can be rotated.
- Operators have runbooks, metrics, alerts, backup, recovery, and upgrade instructions.
- Documentation validation fails CI when required docs are missing.
