# SMTP Operations

For the live `smtp.idlistack.com` deployment, use the step-by-step delivery guide in [Email-Delivery-Guide.md](Email-Delivery-Guide.md).

## Authentication
SMTP usernames and passwords are generated per workspace deployment and stored as Kubernetes Secrets. Passwords are shown once and can be rotated.

## Ports
- 587: STARTTLS submission, required for applications.
- 465: TLS submission when enabled by plan.
- 25: outbound delivery from Postal to recipient MX hosts.

## Domain Verification
Customers must publish SPF, DKIM, DMARC, tracking, and return-path records. Workers poll DNS and update verification status.

## Bounce Handling
Postal emits bounce and complaint events. Workers normalize them, update analytics, and enforce suppression and abuse policies in later milestones.

## Retry Logic
Postal retries transient SMTP failures. Platform workers separately retry webhooks and control-plane jobs with exponential backoff.

## Queue Inspection
```bash
kubectl get pods -n workspace-a
kubectl logs -n workspace-a deploy/postal-worker
kubectl exec -n workspace-a deploy/rabbitmq -- rabbitmqctl list_queues
```
