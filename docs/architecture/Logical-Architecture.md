# Logical Architecture

## Purpose
The logical model separates product APIs, orchestration workers, Kubernetes reconciliation, Postal runtime, observability, billing metering, and user-facing UI concerns.

## Architecture
```mermaid
flowchart LR
  User[User or Application] --> UI[Frontend]
  UI --> API[Backend API]
  API --> Billing[Existing Billing]
  API --> Workspace[Existing Workspace Service]
  API --> Worker[Workers]
  Worker --> Controller[Controller]
  Controller --> K8s[Kubernetes API]
  K8s --> NS[Workspace Namespace]
  NS --> Postal[Postal]
  NS --> PG[PostgreSQL]
  NS --> MQ[RabbitMQ]
  NS --> Redis[Redis Config]
  Postal --> SMTP[Recipient MX]
  Postal --> Metrics[Monitoring and Logging]
```

```mermaid
sequenceDiagram
  participant U as User
  participant A as Backend API
  participant W as Worker
  participant C as Controller
  participant K as Kubernetes
  participant P as Postal
  U->>A: Logical Architecture request
  A->>A: Validate auth, workspace, plan
  A->>W: Enqueue orchestration job
  W->>C: Submit desired state
  C->>K: Reconcile resources
  K->>P: Run managed Postal workload
  P-->>A: Health, metrics, events
```

## Kubernetes Resources
- Platform namespace resources: backend, frontend, controller, workers, service accounts, RBAC, secrets, ConfigMaps, ServiceMonitors, PrometheusRules, HPAs, PDBs, and NetworkPolicies.
- Workspace namespace resources: Postal web, Postal SMTP, Postal worker, PostgreSQL operator resources, RabbitMQ, Redis connection config, ingress, TLS certificates, PVCs, jobs, cronjobs, quotas, limits, alerts, and backup hooks.

## Operational Commands
```bash
kubectl get ns | grep workspace-
kubectl get pods -n workspace-a
kubectl get ingress,certificates,servicemonitors,prometheusrules -n workspace-a
helm list -n workspace-a
```

## Production Notes
- Treat the backend API as the product control plane and Postal as a managed runtime dependency.
- Keep workspace resources isolated by namespace, RBAC, NetworkPolicy, ResourceQuota, and per-workspace secrets.
- Reconcile all mutable Kubernetes state through controller-managed desired state.
- Emit status, usage, events, and failures back to the backend for auditability.
