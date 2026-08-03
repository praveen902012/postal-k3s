# Local Testing Guide

## Purpose
Use this guide to test the Email Service Controller on a local computer. The guide separates fast local checks from Kubernetes smoke tests so you can validate the project incrementally.

## Prerequisites
Install:

```bash
go version
node --version
npm --version
helm version
kubectl version --client
docker version
```

Recommended versions:

- Go 1.24+
- Helm 3+
- kubectl compatible with your local cluster
- Docker or another local container builder
- k3s, k3d, kind, Docker Desktop Kubernetes, or another local Kubernetes cluster

From the repository root:

```bash
cd /Users/praveen/email-service
```

## 1. Validate Documentation
Run:

```bash
npm install
npm run docs:validate
```

Expected result:

```text
Documentation validation passed
```

## 2. Run Go Unit Tests
Run:

```bash
cd email-service-controller
go mod tidy
go test ./...
```

Expected result:

```text
ok github.com/example/managed-email-platform/email-service-controller/internal/controller
ok github.com/example/managed-email-platform/email-service-controller/internal/providers/postal
ok github.com/example/managed-email-platform/email-service-controller/tests
```

If Go cannot write to its cache, set workspace-local caches:

```bash
mkdir -p .cache/go-build .cache/go-mod
GOCACHE="$PWD/.cache/go-build" \
GOMODCACHE="$PWD/.cache/go-mod" \
go test ./...
```

## 3. Lint And Render The Helm Chart
From `email-service-controller`:

```bash
helm lint charts/email-service-controller
helm template email-service-controller charts/email-service-controller > /tmp/email-service-controller.yaml
```

Expected result:

```text
1 chart(s) linted, 0 chart(s) failed
```

Inspect rendered manifests:

```bash
less /tmp/email-service-controller.yaml
```

You should see:

- CRD
- API Deployment
- Controller Manager Deployment
- Service
- ServiceAccount
- RBAC
- HPA
- PDB
- ServiceMonitor
- PrometheusRule

## 4. Create Or Select A Local Kubernetes Cluster
Check current cluster:

```bash
kubectl cluster-info
kubectl get nodes
```

If you use k3d:

```bash
k3d cluster create managed-email-dev --agents 2
kubectl get nodes
```

If you use kind:

```bash
kind create cluster --name managed-email-dev
kubectl get nodes
```

## 5. Build The Controller Image
From `email-service-controller`:

```bash
docker build -t email-service-controller:local .
```

Load the image into your local cluster.

For k3d:

```bash
k3d image import email-service-controller:local -c managed-email-dev
```

For kind:

```bash
kind load docker-image email-service-controller:local --name managed-email-dev
```

For k3s:

```bash
docker save email-service-controller:local -o /tmp/email-service-controller-local.tar
sudo k3s ctr images import /tmp/email-service-controller-local.tar
```

## 6. Create A Local PostgreSQL DSN Secret
The API server requires `EMAIL_CONTROLLER_DATABASE_DSN`. For a local smoke test, create the secret first.

If you already have PostgreSQL:

```bash
kubectl create namespace managed-email-system
kubectl create secret generic email-controller-database \
  -n managed-email-system \
  --from-literal=dsn='postgres://email_controller:email_controller@postgres.default.svc.cluster.local:5432/email_controller?sslmode=disable' \
  --dry-run=client -o yaml | kubectl apply -f -
```

For a simple local-only PostgreSQL pod:

```bash
kubectl create namespace managed-email-system
kubectl create deployment postgres \
  -n managed-email-system \
  --image=postgres:16 \
  --env=POSTGRES_USER=email_controller \
  --env=POSTGRES_PASSWORD=email_controller \
  --env=POSTGRES_DB=email_controller

kubectl expose deployment postgres \
  -n managed-email-system \
  --port=5432 \
  --target-port=5432

kubectl rollout status deployment/postgres -n managed-email-system

kubectl create secret generic email-controller-database \
  -n managed-email-system \
  --from-literal=dsn='postgres://email_controller:email_controller@postgres.managed-email-system.svc.cluster.local:5432/email_controller?sslmode=disable' \
  --dry-run=client -o yaml | kubectl apply -f -
```

## 7. Install The Controller Chart
From `email-service-controller`:

```bash
helm upgrade --install email-service-controller charts/email-service-controller \
  -n managed-email-system \
  --create-namespace \
  --set image.repository=email-service-controller \
  --set image.tag=local \
  --set image.pullPolicy=IfNotPresent
```

Check pods:

```bash
kubectl get pods -n managed-email-system
kubectl rollout status deployment/email-service-controller-email-service-controller -n managed-email-system
kubectl rollout status deployment/email-service-controller-email-service-controller-manager -n managed-email-system
```

View logs:

```bash
kubectl logs -n managed-email-system deploy/email-service-controller-email-service-controller
kubectl logs -n managed-email-system deploy/email-service-controller-email-service-controller-manager
```

## 8. Test The API Server
Port-forward the API service:

```bash
kubectl port-forward -n managed-email-system svc/email-service-controller-email-service-controller 8080:8080
```

In another terminal:

```bash
curl http://localhost:8080/healthz
curl http://localhost:8080/metrics
```

Create a product-level email service record:

```bash
curl -s -X POST http://localhost:8080/email-services \
  -H 'Content-Type: application/json' \
  -d '{"workspaceId":"ws_123","provider":"postal","plan":"starter","domains":["example.com"]}' | jq
```

Expected:

```json
{
  "id": "...",
  "workspaceId": "ws_123",
  "provider": "postal",
  "plan": "starter",
  "state": "Requested"
}
```

The default local chart reference is:

```text
./charts/postal-runtime
```

The controller container includes the chart at:

```text
/charts/postal-runtime
```

For in-cluster installs, the controller chart sets `EMAIL_CONTROLLER_POSTAL_CHART_REF=/charts/postal-runtime`. In production, package and publish this chart, then set `EMAIL_CONTROLLER_POSTAL_CHART_REF` to the OCI or chart-repository reference.

Deploy through the API:

```bash
curl -s -X POST http://localhost:8080/email-services/transactional/deploy \
  -H 'Content-Type: application/json' \
  -H 'X-Workspace-ID: ws-123' \
  -H 'X-Workspace-Namespace: workspace-ws-123' \
  -d '{
    "workspaceId":"ws-123",
    "provider":"postal",
    "plan":"starter",
    "version":"3.3.6",
    "domains":["example.com"],
    "ingress":{"host":"postal.local.example.test","smtpHost":"smtp.local.example.test"}
  }' | jq
```

Check Postal runtime pods:

```bash
kubectl get pods -n workspace-ws-123
kubectl get svc -n workspace-ws-123
kubectl logs -n workspace-ws-123 deploy/email-transactional-postal-runtime-web
kubectl logs -n workspace-ws-123 deploy/email-transactional-postal-runtime-smtp
kubectl logs -n workspace-ws-123 deploy/email-transactional-postal-runtime-worker
```

## 9. Install The EmailService CRD
From `email-service-controller`:

```bash
kubectl apply -f deploy/crds/emailservices.email.managed.example.com.yaml
kubectl get crd emailservices.email.managed.example.com
```

Create a workspace namespace:

```bash
kubectl create namespace workspace-ws-123 --dry-run=client -o yaml | kubectl apply -f -
```

Apply the example:

```bash
kubectl apply -f examples/emailservice.yaml
kubectl get emailservices -n workspace-ws-123
kubectl describe emailservice transactional -n workspace-ws-123
```

Important: the controller will try to reconcile this resource through the Postal provider and install the included `postal-runtime` chart.

Watch controller logs:

```bash
kubectl logs -n managed-email-system deploy/email-service-controller-email-service-controller-manager -f
```

## 10. Test Backup And Restore Annotations
These annotations exercise controller intent and render chart-driven backup/restore Jobs. The included Jobs are operational placeholders that must be wired to your database and object-storage backup tooling before production.

Request backup:

```bash
kubectl annotate emailservice transactional \
  -n workspace-ws-123 \
  email.managed.example.com/backup-requested-at="$(date -u +%Y%m%dT%H%M%SZ)" \
  --overwrite
```

Request restore:

```bash
kubectl annotate emailservice transactional \
  -n workspace-ws-123 \
  email.managed.example.com/restore-backup-id="backup_transactional_1700000000" \
  --overwrite
```

Check status:

```bash
kubectl get emailservice transactional -n workspace-ws-123 -o yaml
```

## 11. Test Scaling Intent
Patch replicas:

```bash
kubectl patch emailservice transactional \
  -n workspace-ws-123 \
  --type merge \
  -p '{"spec":{"resources":{"replicas":3}}}'
```

Check status and logs:

```bash
kubectl get emailservice transactional -n workspace-ws-123 -o yaml
kubectl logs -n managed-email-system deploy/email-service-controller-email-service-controller-manager --tail=100
```

## 12. Test Upgrade Intent
Patch the version:

```bash
kubectl patch emailservice transactional \
  -n workspace-ws-123 \
  --type merge \
  -p '{"spec":{"version":"0.2.0"}}'
```

Expected controller behavior:

1. Create a pre-upgrade backup request.
2. Call provider upgrade.
3. Run provider health gate.
4. Roll back if the health gate fails.
5. Update `status.appliedVersion` on success.

## 13. Clean Up
Uninstall chart:

```bash
helm uninstall email-service-controller -n managed-email-system
```

Delete example resources:

```bash
kubectl delete -f examples/emailservice.yaml --ignore-not-found
kubectl delete namespace workspace-ws-123 --ignore-not-found
kubectl delete namespace managed-email-system --ignore-not-found
```

Delete local cluster if created with k3d:

```bash
k3d cluster delete managed-email-dev
```

Delete local cluster if created with kind:

```bash
kind delete cluster --name managed-email-dev
```

## What You Can Test Today
- Documentation validation
- Go unit tests
- Helm lint/render
- API `/healthz`
- API `/metrics`
- API create/list/get placeholder routes
- CRD installation
- Controller manager startup
- Reconciliation attempts and failure reporting
- Backup/restore/scale/upgrade intent paths
- Postal runtime Helm deployment
- Postal web, SMTP, worker, MariaDB, and RabbitMQ pods
- Postal initialization Job
- Cluster-internal Postal web and SMTP services

## What Real Email Delivery Still Requires
- A resolvable public web hostname and SMTP hostname.
- Ingress and TLS that point at the Postal web service.
- An SMTP `LoadBalancer` or ingress path that exposes port 25/587 as your environment supports.
- Outbound port 25 allowed by your infrastructure provider.
- Correct SPF, DKIM, DMARC, MX/return-path, and tracking DNS records.
- Reverse DNS/PTR and IP reputation suitable for delivery.
- Real Postal admin/server setup after initialization.
- Production secret values instead of local development defaults.
- Real backup/restore commands wired to your database and object storage tooling.
