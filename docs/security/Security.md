# Security

## Secret Management
Store SMTP credentials, Postal secrets, database passwords, RabbitMQ credentials, JWT verification keys, webhook signing secrets, and backup credentials in Kubernetes Secrets or the existing external secret system.

## RBAC
Platform components receive least-privilege service accounts. Workspace namespaces are reconciled by the controller and not mutated directly by users.

## TLS
Ingress and SMTP endpoints use cert-manager issued certificates. STARTTLS is required on submission ports.

## Network Policies
Default deny ingress and egress per workspace. Allow only API-to-controller, controller-to-Kubernetes, Postal-to-database, Postal-to-RabbitMQ, Postal-to-Redis, SMTP ingress, DNS, object storage, monitoring scrape, and outbound MX traffic as required.

## Container Hardening
Images must run as non-root where supported, use read-only root filesystems where practical, drop Linux capabilities, and define CPU/memory requests and limits.

## Audit Logging
Log deployment creation, domain verification, credential creation, rotation, plan changes, deletion, admin actions, and controller reconciliation failures.

## Abuse Prevention
Apply plan quotas, rate limits, domain verification, credential rotation, bounce and complaint monitoring, and suspension hooks through existing billing/workspace systems.
