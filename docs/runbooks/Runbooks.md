# Operations Runbooks

## Pod Crash
Impact: Service degradation or delivery risk for one or more workspaces.

Detect:
```bash
kubectl get pods -A
kubectl get events -A --sort-by=.lastTimestamp
kubectl get prometheusrules,servicemonitors -A
```

Triage:
- Identify affected workspace, namespace, deployment, and plan.
- Check recent platform API, controller, worker, Postal, PostgreSQL, RabbitMQ, DNS, certificate, and ingress events.
- Compare current metrics with baseline dashboards.

Mitigate:
- Preserve logs and events before restarting workloads.
- Scale only within plan and quota constraints.
- Use Helm rollback for failed chart upgrades.
- Escalate abuse-sensitive incidents such as high bounce rate and spam complaints to the trust workflow.

Recover:
- Verify Postal health, SMTP acceptance, queue drain, DNS verification, certificates, webhooks, analytics, and billing export.
- Add an incident note to the workspace audit log.

## Node Failure
Impact: Service degradation or delivery risk for one or more workspaces.

Detect:
```bash
kubectl get pods -A
kubectl get events -A --sort-by=.lastTimestamp
kubectl get prometheusrules,servicemonitors -A
```

Triage:
- Identify affected workspace, namespace, deployment, and plan.
- Check recent platform API, controller, worker, Postal, PostgreSQL, RabbitMQ, DNS, certificate, and ingress events.
- Compare current metrics with baseline dashboards.

Mitigate:
- Preserve logs and events before restarting workloads.
- Scale only within plan and quota constraints.
- Use Helm rollback for failed chart upgrades.
- Escalate abuse-sensitive incidents such as high bounce rate and spam complaints to the trust workflow.

Recover:
- Verify Postal health, SMTP acceptance, queue drain, DNS verification, certificates, webhooks, analytics, and billing export.
- Add an incident note to the workspace audit log.

## RabbitMQ Failure
Impact: Service degradation or delivery risk for one or more workspaces.

Detect:
```bash
kubectl get pods -A
kubectl get events -A --sort-by=.lastTimestamp
kubectl get prometheusrules,servicemonitors -A
```

Triage:
- Identify affected workspace, namespace, deployment, and plan.
- Check recent platform API, controller, worker, Postal, PostgreSQL, RabbitMQ, DNS, certificate, and ingress events.
- Compare current metrics with baseline dashboards.

Mitigate:
- Preserve logs and events before restarting workloads.
- Scale only within plan and quota constraints.
- Use Helm rollback for failed chart upgrades.
- Escalate abuse-sensitive incidents such as high bounce rate and spam complaints to the trust workflow.

Recover:
- Verify Postal health, SMTP acceptance, queue drain, DNS verification, certificates, webhooks, analytics, and billing export.
- Add an incident note to the workspace audit log.

## Database Failure
Impact: Service degradation or delivery risk for one or more workspaces.

Detect:
```bash
kubectl get pods -A
kubectl get events -A --sort-by=.lastTimestamp
kubectl get prometheusrules,servicemonitors -A
```

Triage:
- Identify affected workspace, namespace, deployment, and plan.
- Check recent platform API, controller, worker, Postal, PostgreSQL, RabbitMQ, DNS, certificate, and ingress events.
- Compare current metrics with baseline dashboards.

Mitigate:
- Preserve logs and events before restarting workloads.
- Scale only within plan and quota constraints.
- Use Helm rollback for failed chart upgrades.
- Escalate abuse-sensitive incidents such as high bounce rate and spam complaints to the trust workflow.

Recover:
- Verify Postal health, SMTP acceptance, queue drain, DNS verification, certificates, webhooks, analytics, and billing export.
- Add an incident note to the workspace audit log.

## Mail Queue Growth
Impact: Service degradation or delivery risk for one or more workspaces.

Detect:
```bash
kubectl get pods -A
kubectl get events -A --sort-by=.lastTimestamp
kubectl get prometheusrules,servicemonitors -A
```

Triage:
- Identify affected workspace, namespace, deployment, and plan.
- Check recent platform API, controller, worker, Postal, PostgreSQL, RabbitMQ, DNS, certificate, and ingress events.
- Compare current metrics with baseline dashboards.

Mitigate:
- Preserve logs and events before restarting workloads.
- Scale only within plan and quota constraints.
- Use Helm rollback for failed chart upgrades.
- Escalate abuse-sensitive incidents such as high bounce rate and spam complaints to the trust workflow.

Recover:
- Verify Postal health, SMTP acceptance, queue drain, DNS verification, certificates, webhooks, analytics, and billing export.
- Add an incident note to the workspace audit log.

## Certificate Renewal Failure
Impact: Service degradation or delivery risk for one or more workspaces.

Detect:
```bash
kubectl get pods -A
kubectl get events -A --sort-by=.lastTimestamp
kubectl get prometheusrules,servicemonitors -A
```

Triage:
- Identify affected workspace, namespace, deployment, and plan.
- Check recent platform API, controller, worker, Postal, PostgreSQL, RabbitMQ, DNS, certificate, and ingress events.
- Compare current metrics with baseline dashboards.

Mitigate:
- Preserve logs and events before restarting workloads.
- Scale only within plan and quota constraints.
- Use Helm rollback for failed chart upgrades.
- Escalate abuse-sensitive incidents such as high bounce rate and spam complaints to the trust workflow.

Recover:
- Verify Postal health, SMTP acceptance, queue drain, DNS verification, certificates, webhooks, analytics, and billing export.
- Add an incident note to the workspace audit log.

## Domain Verification Failure
Impact: Service degradation or delivery risk for one or more workspaces.

Detect:
```bash
kubectl get pods -A
kubectl get events -A --sort-by=.lastTimestamp
kubectl get prometheusrules,servicemonitors -A
```

Triage:
- Identify affected workspace, namespace, deployment, and plan.
- Check recent platform API, controller, worker, Postal, PostgreSQL, RabbitMQ, DNS, certificate, and ingress events.
- Compare current metrics with baseline dashboards.

Mitigate:
- Preserve logs and events before restarting workloads.
- Scale only within plan and quota constraints.
- Use Helm rollback for failed chart upgrades.
- Escalate abuse-sensitive incidents such as high bounce rate and spam complaints to the trust workflow.

Recover:
- Verify Postal health, SMTP acceptance, queue drain, DNS verification, certificates, webhooks, analytics, and billing export.
- Add an incident note to the workspace audit log.

## High Bounce Rate
Impact: Service degradation or delivery risk for one or more workspaces.

Detect:
```bash
kubectl get pods -A
kubectl get events -A --sort-by=.lastTimestamp
kubectl get prometheusrules,servicemonitors -A
```

Triage:
- Identify affected workspace, namespace, deployment, and plan.
- Check recent platform API, controller, worker, Postal, PostgreSQL, RabbitMQ, DNS, certificate, and ingress events.
- Compare current metrics with baseline dashboards.

Mitigate:
- Preserve logs and events before restarting workloads.
- Scale only within plan and quota constraints.
- Use Helm rollback for failed chart upgrades.
- Escalate abuse-sensitive incidents such as high bounce rate and spam complaints to the trust workflow.

Recover:
- Verify Postal health, SMTP acceptance, queue drain, DNS verification, certificates, webhooks, analytics, and billing export.
- Add an incident note to the workspace audit log.

## Spam Complaints
Impact: Service degradation or delivery risk for one or more workspaces.

Detect:
```bash
kubectl get pods -A
kubectl get events -A --sort-by=.lastTimestamp
kubectl get prometheusrules,servicemonitors -A
```

Triage:
- Identify affected workspace, namespace, deployment, and plan.
- Check recent platform API, controller, worker, Postal, PostgreSQL, RabbitMQ, DNS, certificate, and ingress events.
- Compare current metrics with baseline dashboards.

Mitigate:
- Preserve logs and events before restarting workloads.
- Scale only within plan and quota constraints.
- Use Helm rollback for failed chart upgrades.
- Escalate abuse-sensitive incidents such as high bounce rate and spam complaints to the trust workflow.

Recover:
- Verify Postal health, SMTP acceptance, queue drain, DNS verification, certificates, webhooks, analytics, and billing export.
- Add an incident note to the workspace audit log.

## Disk Full
Impact: Service degradation or delivery risk for one or more workspaces.

Detect:
```bash
kubectl get pods -A
kubectl get events -A --sort-by=.lastTimestamp
kubectl get prometheusrules,servicemonitors -A
```

Triage:
- Identify affected workspace, namespace, deployment, and plan.
- Check recent platform API, controller, worker, Postal, PostgreSQL, RabbitMQ, DNS, certificate, and ingress events.
- Compare current metrics with baseline dashboards.

Mitigate:
- Preserve logs and events before restarting workloads.
- Scale only within plan and quota constraints.
- Use Helm rollback for failed chart upgrades.
- Escalate abuse-sensitive incidents such as high bounce rate and spam complaints to the trust workflow.

Recover:
- Verify Postal health, SMTP acceptance, queue drain, DNS verification, certificates, webhooks, analytics, and billing export.
- Add an incident note to the workspace audit log.

## CPU Saturation
Impact: Service degradation or delivery risk for one or more workspaces.

Detect:
```bash
kubectl get pods -A
kubectl get events -A --sort-by=.lastTimestamp
kubectl get prometheusrules,servicemonitors -A
```

Triage:
- Identify affected workspace, namespace, deployment, and plan.
- Check recent platform API, controller, worker, Postal, PostgreSQL, RabbitMQ, DNS, certificate, and ingress events.
- Compare current metrics with baseline dashboards.

Mitigate:
- Preserve logs and events before restarting workloads.
- Scale only within plan and quota constraints.
- Use Helm rollback for failed chart upgrades.
- Escalate abuse-sensitive incidents such as high bounce rate and spam complaints to the trust workflow.

Recover:
- Verify Postal health, SMTP acceptance, queue drain, DNS verification, certificates, webhooks, analytics, and billing export.
- Add an incident note to the workspace audit log.

## Memory Pressure
Impact: Service degradation or delivery risk for one or more workspaces.

Detect:
```bash
kubectl get pods -A
kubectl get events -A --sort-by=.lastTimestamp
kubectl get prometheusrules,servicemonitors -A
```

Triage:
- Identify affected workspace, namespace, deployment, and plan.
- Check recent platform API, controller, worker, Postal, PostgreSQL, RabbitMQ, DNS, certificate, and ingress events.
- Compare current metrics with baseline dashboards.

Mitigate:
- Preserve logs and events before restarting workloads.
- Scale only within plan and quota constraints.
- Use Helm rollback for failed chart upgrades.
- Escalate abuse-sensitive incidents such as high bounce rate and spam complaints to the trust workflow.

Recover:
- Verify Postal health, SMTP acceptance, queue drain, DNS verification, certificates, webhooks, analytics, and billing export.
- Add an incident note to the workspace audit log.

## Queue Backlog
Impact: Service degradation or delivery risk for one or more workspaces.

Detect:
```bash
kubectl get pods -A
kubectl get events -A --sort-by=.lastTimestamp
kubectl get prometheusrules,servicemonitors -A
```

Triage:
- Identify affected workspace, namespace, deployment, and plan.
- Check recent platform API, controller, worker, Postal, PostgreSQL, RabbitMQ, DNS, certificate, and ingress events.
- Compare current metrics with baseline dashboards.

Mitigate:
- Preserve logs and events before restarting workloads.
- Scale only within plan and quota constraints.
- Use Helm rollback for failed chart upgrades.
- Escalate abuse-sensitive incidents such as high bounce rate and spam complaints to the trust workflow.

Recover:
- Verify Postal health, SMTP acceptance, queue drain, DNS verification, certificates, webhooks, analytics, and billing export.
- Add an incident note to the workspace audit log.

## Webhook Failure
Impact: Service degradation or delivery risk for one or more workspaces.

Detect:
```bash
kubectl get pods -A
kubectl get events -A --sort-by=.lastTimestamp
kubectl get prometheusrules,servicemonitors -A
```

Triage:
- Identify affected workspace, namespace, deployment, and plan.
- Check recent platform API, controller, worker, Postal, PostgreSQL, RabbitMQ, DNS, certificate, and ingress events.
- Compare current metrics with baseline dashboards.

Mitigate:
- Preserve logs and events before restarting workloads.
- Scale only within plan and quota constraints.
- Use Helm rollback for failed chart upgrades.
- Escalate abuse-sensitive incidents such as high bounce rate and spam complaints to the trust workflow.

Recover:
- Verify Postal health, SMTP acceptance, queue drain, DNS verification, certificates, webhooks, analytics, and billing export.
- Add an incident note to the workspace audit log.

## DNS Failure
Impact: Service degradation or delivery risk for one or more workspaces.

Detect:
```bash
kubectl get pods -A
kubectl get events -A --sort-by=.lastTimestamp
kubectl get prometheusrules,servicemonitors -A
```

Triage:
- Identify affected workspace, namespace, deployment, and plan.
- Check recent platform API, controller, worker, Postal, PostgreSQL, RabbitMQ, DNS, certificate, and ingress events.
- Compare current metrics with baseline dashboards.

Mitigate:
- Preserve logs and events before restarting workloads.
- Scale only within plan and quota constraints.
- Use Helm rollback for failed chart upgrades.
- Escalate abuse-sensitive incidents such as high bounce rate and spam complaints to the trust workflow.

Recover:
- Verify Postal health, SMTP acceptance, queue drain, DNS verification, certificates, webhooks, analytics, and billing export.
- Add an incident note to the workspace audit log.

## SMTP Failure
Impact: Service degradation or delivery risk for one or more workspaces.

Detect:
```bash
kubectl get pods -A
kubectl get events -A --sort-by=.lastTimestamp
kubectl get prometheusrules,servicemonitors -A
```

Triage:
- Identify affected workspace, namespace, deployment, and plan.
- Check recent platform API, controller, worker, Postal, PostgreSQL, RabbitMQ, DNS, certificate, and ingress events.
- Compare current metrics with baseline dashboards.

Mitigate:
- Preserve logs and events before restarting workloads.
- Scale only within plan and quota constraints.
- Use Helm rollback for failed chart upgrades.
- Escalate abuse-sensitive incidents such as high bounce rate and spam complaints to the trust workflow.

Recover:
- Verify Postal health, SMTP acceptance, queue drain, DNS verification, certificates, webhooks, analytics, and billing export.
- Add an incident note to the workspace audit log.
