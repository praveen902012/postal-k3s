# Production k3s Postal Runtime Deployment

This document converts the live `smtp.idlistack.com` deployment into a repeatable production k3s deployment guide for the Postal runtime chart.

The current server is a working single-node k3s Postal runtime. It is suitable as the foundation for testing and staging. For real production, use the same deployment model with durable storage, pinned images, managed backups, verified DNS, reverse DNS, and a hardened secret strategy.

## Current Live Deployment

| Field | Value |
| --- | --- |
| Server IP | `178.236.185.87` |
| Hostname | `db-prod` |
| OS | Ubuntu 22.04.3 LTS |
| Kernel | `5.15.0-87-generic` |
| Kubernetes | `v1.36.2+k3s1` |
| Container runtime | `containerd://2.3.2-k3s2` |
| Ingress | k3s Traefik |
| TLS | cert-manager with `letsencrypt-prod` ClusterIssuer |
| Namespace | `workspace-idlistack` |
| Helm release | `postal-runtime` |
| Helm revision | `7` |
| Chart path on server | `/opt/managed-email/charts/postal-runtime` |
| Values path on server | `/opt/managed-email/postal-values.yaml` |
| Web URL | `https://smtp.idlistack.com` |
| SMTP ports | `25`, `587` |
| StorageClass | `local-path` |

Current Kubernetes resources:

| Resource | Purpose |
| --- | --- |
| `postal-runtime-postal-runtime-web` | Postal web UI and HTTP API process |
| `postal-runtime-postal-runtime-smtp` | Postal SMTP process |
| `postal-runtime-postal-runtime-worker` | Postal background worker |
| `postal-runtime-postal-runtime-mariadb-0` | Postal main DB and message DB storage |
| `postal-runtime-postal-runtime-rabbitmq-0` | Postal queue broker |
| `postal-runtime-postal-runtime-web` Service | Internal web service on port `5000` |
| `postal-runtime-postal-runtime-smtp` Service | LoadBalancer exposing ports `25` and `587` |
| `postal-runtime-postal-runtime-web` Ingress | Traefik route for `smtp.idlistack.com` |
| `smtp-idlistack-com-tls` Certificate | cert-manager managed TLS secret |
| MariaDB PVC | `20Gi`, `local-path` |
| RabbitMQ PVC | `10Gi`, `local-path` |

## Deployment Architecture

```mermaid
flowchart LR
  Internet[Internet clients]
  DNS[DNS: smtp.idlistack.com]
  LB[k3s ServiceLB / LoadBalancer IP 178.236.185.87]
  Traefik[Traefik Ingress]
  Cert[cert-manager Certificate]
  Web[Postal web-server]
  SMTP[Postal smtp-server]
  Worker[Postal worker]
  DB[(MariaDB PVC)]
  MQ[(RabbitMQ PVC)]

  Internet --> DNS
  DNS --> LB
  LB -->|443| Traefik
  Traefik --> Cert
  Traefik --> Web
  LB -->|25, 587| SMTP
  Web --> DB
  Web --> MQ
  SMTP --> DB
  SMTP --> MQ
  Worker --> DB
  Worker --> MQ
```

## Production Requirements

Before deploying to a production k3s cluster, prepare:

- A public static IP address for SMTP and web traffic.
- DNS `A` record for the Postal hostname, for example `smtp.example.com`.
- Reverse DNS/PTR for the public IP pointing back to the Postal hostname.
- k3s installed and healthy.
- Helm 3 installed.
- Ingress controller installed. k3s Traefik works for single-node deployments.
- cert-manager installed with a production ACME ClusterIssuer.
- Durable storage for MariaDB and RabbitMQ.
- Provider confirmation that outbound TCP/25 is allowed.
- Firewall rules allowing inbound `80`, `443`, `25`, and `587`.
- A plan for backups before accepting production traffic.

Recommended production differences from the live staging server:

| Current live setting | Production recommendation |
| --- | --- |
| `postal.image.tag: latest` | Pin a tested Postal version such as `3.3.7` |
| `local-path` storage | Use replicated block storage or managed database/queue services |
| In-chart MariaDB | Use managed MariaDB/MySQL or an operator-managed database |
| In-chart RabbitMQ | Use a production RabbitMQ operator or managed broker |
| Credentials in rendered ConfigMap | Render config from Kubernetes Secrets or an init container |
| `networkPolicy.enabled: false` | Enable NetworkPolicies after validating ingress/egress rules |
| One replica each | Keep one Postal SMTP/web process until DB/queue/storage are HA-ready, then scale carefully |

## Automated Deployment Script

The repository includes an executable deployment script:

```text
scripts/deploy-postal-k3s.sh
```

Use it from your workstation when SSH access to the new server is available:

```bash
TARGET_HOST=root@203.0.113.10 \
POSTAL_HOST=smtp.example.com \
POSTAL_DOMAIN=example.com \
ACME_EMAIL=admin@example.com \
./scripts/deploy-postal-k3s.sh
```

The script will:

- copy the `postal-runtime` Helm chart to the target server
- install k3s when it is missing
- install Helm when it is missing
- install cert-manager
- create the `letsencrypt-prod` ClusterIssuer
- generate `/opt/managed-email/postal-values.yaml` with strong generated secrets
- deploy the `postal-runtime` Helm release
- wait for Postal web, SMTP, worker, MariaDB, and RabbitMQ
- create the initial Postal admin user
- save admin credentials to `/opt/managed-email/postal-admin-credentials.txt`
- verify HTTPS, SMTP `25`, SMTP `587`, and outbound TCP/25

You can also run it directly on the target server:

```bash
POSTAL_HOST=smtp.example.com \
POSTAL_DOMAIN=example.com \
ACME_EMAIL=admin@example.com \
sudo -E ./scripts/deploy-postal-k3s.sh
```

Show all options:

```bash
./scripts/deploy-postal-k3s.sh --help
```

## Install k3s

Run on the target server:

```bash
curl -sfL https://get.k3s.io | INSTALL_K3S_EXEC="--write-kubeconfig-mode 644" sh -
```

Verify:

```bash
export KUBECONFIG=/etc/rancher/k3s/k3s.yaml
kubectl get nodes -o wide
kubectl get pods -A
kubectl get sc
```

Expected:

```text
node is Ready
coredns is Running
local-path-provisioner is Running, unless replaced with production storage
traefik is Running, unless replaced with another ingress controller
```

## Install Helm

Run:

```bash
curl -fsSL https://raw.githubusercontent.com/helm/helm/main/scripts/get-helm-3 | bash
helm version
```

Always export the k3s kubeconfig before running Helm:

```bash
export KUBECONFIG=/etc/rancher/k3s/k3s.yaml
```

If you forget this, Helm may fail with:

```text
Kubernetes cluster unreachable: Get "http://localhost:8080/version": connect: connection refused
```

## Install cert-manager

Add Jetstack and install cert-manager:

```bash
export KUBECONFIG=/etc/rancher/k3s/k3s.yaml

helm repo add jetstack https://charts.jetstack.io
helm repo update

helm upgrade --install cert-manager jetstack/cert-manager \
  --namespace cert-manager \
  --create-namespace \
  --set crds.enabled=true
```

Wait for rollouts:

```bash
kubectl rollout status deployment/cert-manager -n cert-manager --timeout=180s
kubectl rollout status deployment/cert-manager-webhook -n cert-manager --timeout=180s
kubectl rollout status deployment/cert-manager-cainjector -n cert-manager --timeout=180s
```

Create a production ClusterIssuer:

```bash
cat > /tmp/letsencrypt-prod.yaml <<'EOF'
apiVersion: cert-manager.io/v1
kind: ClusterIssuer
metadata:
  name: letsencrypt-prod
spec:
  acme:
    email: admin@example.com
    server: https://acme-v02.api.letsencrypt.org/directory
    privateKeySecretRef:
      name: letsencrypt-prod-account-key
    solvers:
      - http01:
          ingress:
            class: traefik
EOF

kubectl apply -f /tmp/letsencrypt-prod.yaml
kubectl get clusterissuer letsencrypt-prod
```

Replace `admin@example.com` with the operations email for the production environment.

## Prepare DNS

Create an `A` record before installing the Postal runtime:

```text
smtp.example.com A <PUBLIC_IP>
```

Verify from the server:

```bash
dig +short smtp.example.com
curl -4 -s https://ifconfig.me
```

Both should return the same public IP.

Configure reverse DNS/PTR with the server provider:

```text
<PUBLIC_IP> -> smtp.example.com
```

PTR is not optional for production email. Many receivers treat missing or mismatched PTR as suspicious.

## Copy The Chart To The Server

From the repository root on your workstation:

```bash
tar -C email-service-controller/charts -czf - postal-runtime | \
  ssh root@<PUBLIC_IP> 'mkdir -p /opt/managed-email/charts; tar -C /opt/managed-email/charts -xzf -'
```

On the server, the chart should exist at:

```text
/opt/managed-email/charts/postal-runtime
```

## Create Production Values

Create `/opt/managed-email/postal-values.yaml` on the server. Set the variables first, then generate the file:

```bash
export POSTAL_WORKSPACE_ID=production-workspace
export POSTAL_SERVICE_ID=smtp
export POSTAL_DOMAIN=example.com
export POSTAL_HOST=smtp.example.com
export POSTAL_TLS_SECRET=smtp-example-com-tls
export POSTAL_ORGANIZATION_NAME="Example Production"
export POSTAL_DEFAULT_FROM=no-reply@example.com
export POSTAL_STORAGE_CLASS=local-path
export POSTAL_IMAGE_TAG=3.3.7
export POSTAL_RAILS_SECRET_KEY=$(openssl rand -hex 64)
export POSTAL_DATABASE_PASSWORD=$(openssl rand -base64 32)
export POSTAL_DATABASE_ROOT_PASSWORD=$(openssl rand -base64 32)
export POSTAL_RABBITMQ_PASSWORD=$(openssl rand -base64 32)

umask 077
cat > /opt/managed-email/postal-values.yaml <<EOF
workspaceId: ${POSTAL_WORKSPACE_ID}
serviceId: ${POSTAL_SERVICE_ID}
plan: production
provider: postal
domains:
  - ${POSTAL_DOMAIN}

postal:
  version: "${POSTAL_IMAGE_TAG}"
  image:
    repository: ghcr.io/postalserver/postal
    tag: "${POSTAL_IMAGE_TAG}"
    pullPolicy: IfNotPresent
  web:
    replicas: 1
    port: 5000
  smtp:
    replicas: 1
    host: ${POSTAL_HOST}
    port: 25
    submissionPort: 587
    serviceType: LoadBalancer
    starttls: true
  worker:
    replicas: 1
  ingress:
    enabled: true
    host: ${POSTAL_HOST}
    tlsSecret: ${POSTAL_TLS_SECRET}
    certIssuer: letsencrypt-prod
    annotations: {}
  storage:
    className: ${POSTAL_STORAGE_CLASS}
    size: 25Gi
  config:
    organizationName: ${POSTAL_ORGANIZATION_NAME}
    webHostname: ${POSTAL_HOST}
    smtpHostname: ${POSTAL_HOST}
    webProtocol: https
    defaultFromAddress: ${POSTAL_DEFAULT_FROM}
    railsSecretKey: ${POSTAL_RAILS_SECRET_KEY}
  monitoring:
    serviceMonitor: false
    prometheusRule: false
  backup:
    enabled: true
    schedule: "0 */6 * * *"
  networkPolicy:
    enabled: false
  initialize:
    enabled: true
    createAdmin: false

mariadb:
  enabled: true
  auth:
    database: postal
    username: postal
    password: ${POSTAL_DATABASE_PASSWORD}
    rootPassword: ${POSTAL_DATABASE_ROOT_PASSWORD}
  storage:
    className: ${POSTAL_STORAGE_CLASS}
    size: 20Gi

rabbitmq:
  enabled: true
  auth:
    username: postal
    password: ${POSTAL_RABBITMQ_PASSWORD}
    vhost: postal
  storage:
    className: ${POSTAL_STORAGE_CLASS}
    size: 10Gi
EOF

chmod 600 /opt/managed-email/postal-values.yaml
```

Review the file before installing:

```bash
grep -nE 'workspaceId|serviceId|host:|tlsSecret|className|tag:' /opt/managed-email/postal-values.yaml
```

For the live `smtp.idlistack.com` server, the same file exists at `/opt/managed-email/postal-values.yaml` with secrets redacted here:

```yaml
workspaceId: idlistack
serviceId: smtp
plan: starter
provider: postal
domains:
  - idlistack.com

postal:
  version: latest
  image:
    repository: ghcr.io/postalserver/postal
    tag: latest
    pullPolicy: IfNotPresent
  web:
    replicas: 1
    port: 5000
  smtp:
    replicas: 1
    host: smtp.idlistack.com
    port: 25
    serviceType: LoadBalancer
    starttls: true
  worker:
    replicas: 1
  ingress:
    enabled: true
    host: smtp.idlistack.com
    tlsSecret: smtp-idlistack-com-tls
    certIssuer: letsencrypt-prod
    annotations: {}
  storage:
    className: local-path
    size: 25Gi
  config:
    organizationName: IdliStack
    webHostname: smtp.idlistack.com
    smtpHostname: smtp.idlistack.com
    webProtocol: https
    defaultFromAddress: no-reply@idlistack.com
    railsSecretKey: REDACTED
  monitoring:
    serviceMonitor: false
    prometheusRule: false
  backup:
    enabled: true
    schedule: "0 */6 * * *"
  networkPolicy:
    enabled: false
  initialize:
    enabled: true
    createAdmin: false

mariadb:
  enabled: true
  storage:
    className: local-path
    size: 20Gi

rabbitmq:
  enabled: true
  storage:
    className: local-path
    size: 10Gi
```

## Install Postal Runtime

Run on the server:

```bash
export KUBECONFIG=/etc/rancher/k3s/k3s.yaml

helm lint /opt/managed-email/charts/postal-runtime \
  -f /opt/managed-email/postal-values.yaml

helm upgrade --install postal-runtime /opt/managed-email/charts/postal-runtime \
  --namespace workspace-production \
  --create-namespace \
  -f /opt/managed-email/postal-values.yaml
```

For the live server, the namespace is:

```text
workspace-idlistack
```

## Verify Runtime

Check release:

```bash
helm status postal-runtime -n workspace-production
```

Check resources:

```bash
kubectl get pods,svc,ingress,certificate,pvc -n workspace-production -o wide
```

Expected:

```text
Postal web pod: Running and Ready
Postal SMTP pod: Running and Ready
Postal worker pod: Running and Ready
MariaDB pod: Running and Ready
RabbitMQ pod: Running and Ready
SMTP LoadBalancer: external IP assigned
Ingress: hostname and address assigned
Certificate: Ready=True
PVCs: Bound
```

Check HTTPS:

```bash
curl -I --max-time 20 https://smtp.example.com
```

Expected before login:

```text
HTTP/2 302
location: https://smtp.example.com/login?return_to=%2F
```

Check SMTP:

```bash
timeout 10 bash -lc 'exec 3<>/dev/tcp/smtp.example.com/25; head -n 1 <&3'
timeout 10 bash -lc 'exec 3<>/dev/tcp/smtp.example.com/587; head -n 1 <&3'
```

Expected:

```text
220 smtp.example.com ESMTP Postal/<token>
```

Check outbound TCP/25:

```bash
timeout 10 bash -lc '</dev/tcp/gmail-smtp-in.l.google.com/25' && echo outbound_25_open || echo outbound_25_failed
```

Production mail delivery requires this to succeed from the Postal node or egress gateway.

## Create Initial Postal Admin User

Run after Postal web is Running:

```bash
export KUBECONFIG=/etc/rancher/k3s/k3s.yaml
NAMESPACE=workspace-production
POD=$(kubectl get pod -n "$NAMESPACE" -l app.kubernetes.io/component=web -o jsonpath='{.items[0].metadata.name}')
PASS=$(openssl rand -base64 24)

printf "admin@example.com\nExample\nAdmin\n%s\n%s\n" "$PASS" "$PASS" | \
  kubectl exec -i -n "$NAMESPACE" "$POD" -- postal make-user

umask 077
printf "Postal admin URL: https://smtp.example.com/login\nEmail: admin@example.com\nPassword: %s\n" "$PASS" \
  > /opt/managed-email/postal-admin-credentials.txt
chmod 600 /opt/managed-email/postal-admin-credentials.txt
```

Retrieve credentials:

```bash
cat /opt/managed-email/postal-admin-credentials.txt
```

Rotate the password in the Postal UI after first login.

## Configure Postal For Sending

Inside Postal:

1. Log in to `https://smtp.example.com/login`.
2. Create an organization.
3. Create a mail server.
4. Add the sending domain, for example `example.com`.
5. Publish Postal's DNS records for verification, SPF, DKIM, return path, and tracking.
6. Verify the domain in Postal.
7. Create SMTP credentials.

Postal will reject outgoing mail with:

```text
530 From/Sender name is not valid
```

when the message `From:` domain is not verified on the mail server or organization.

## Test Email Submission

Install `swaks` locally:

```bash
brew install swaks
```

Test port `587`:

```bash
nc -vz smtp.example.com 587
```

Send a test message after the domain is verified:

```bash
swaks \
  --server smtp.example.com \
  --port 587 \
  --auth LOGIN \
  --auth-user 'organization-permalink/server-permalink' \
  --auth-password 'POSTAL_SMTP_CREDENTIAL' \
  --from 'no-reply@example.com' \
  --to 'recipient@example.net' \
  --header 'Subject: Postal production test' \
  --body 'Hello from the k3s Postal runtime.'
```

If `25` times out from a laptop or office network but `587` works, that is normal. Port `25` is commonly blocked by access networks and should be reserved for server-to-server SMTP delivery.

## Important Chart Behaviors

The chart includes production fixes discovered from the live deployment:

- Postal config is rendered as `version: 2` YAML.
- Postal web and SMTP containers set `BIND_ADDRESS=0.0.0.0`.
- The initialize Job runs on `post-install` and `post-upgrade`.
- MariaDB fresh installs receive a grant for Postal's dynamic message databases:

```sql
GRANT ALL PRIVILEGES ON `postal-server-%`.* TO 'postal'@'%';
FLUSH PRIVILEGES;
```

- The SMTP Service exposes both `25` and `587`.
- `postal.config.railsSecretKey` renders to `rails.secret_key` so sessions survive pod restarts.

## Upgrade Procedure

Copy the new chart to the server:

```bash
tar -C email-service-controller/charts -czf - postal-runtime | \
  ssh root@<PUBLIC_IP> 'mkdir -p /opt/managed-email/charts; tar -C /opt/managed-email/charts -xzf -'
```

Run:

```bash
export KUBECONFIG=/etc/rancher/k3s/k3s.yaml

helm lint /opt/managed-email/charts/postal-runtime \
  -f /opt/managed-email/postal-values.yaml

helm upgrade --install postal-runtime /opt/managed-email/charts/postal-runtime \
  -n workspace-production \
  -f /opt/managed-email/postal-values.yaml
```

Verify:

```bash
helm status postal-runtime -n workspace-production
kubectl rollout status deployment/postal-runtime-postal-runtime-web -n workspace-production --timeout=180s
kubectl rollout status deployment/postal-runtime-postal-runtime-smtp -n workspace-production --timeout=180s
kubectl rollout status deployment/postal-runtime-postal-runtime-worker -n workspace-production --timeout=180s
```

## Rollback Procedure

List revisions:

```bash
helm history postal-runtime -n workspace-production
```

Rollback:

```bash
helm rollback postal-runtime <REVISION> -n workspace-production
```

Verify:

```bash
kubectl get pods,svc,ingress,certificate -n workspace-production -o wide
curl -I --max-time 20 https://smtp.example.com
timeout 10 bash -lc 'exec 3<>/dev/tcp/smtp.example.com/587; head -n 1 <&3'
```

## Backup And Recovery

The current chart includes backup CronJobs that only prove scheduling and wiring. Production must replace them with real backup commands before accepting customer traffic.

Minimum production backup requirements:

- MariaDB logical backup with point-in-time metadata.
- RabbitMQ definitions export.
- Kubernetes Secrets backup through a secure encrypted mechanism.
- Helm values backup with secrets encrypted.
- Postal signing key backup.
- Object storage for backup artifacts.
- Restore test at least once before go-live.

Manual MariaDB backup example:

```bash
export KUBECONFIG=/etc/rancher/k3s/k3s.yaml
NAMESPACE=workspace-production
STAMP=$(date -u +%Y%m%dT%H%M%SZ)

kubectl exec -n "$NAMESPACE" postal-runtime-postal-runtime-mariadb-0 -- \
  mariadb-dump -uroot -p'ROOT_PASSWORD_FROM_SECRET' --all-databases \
  > "postal-mariadb-$STAMP.sql"
```

Do not leave plaintext dumps on shared machines. Encrypt and upload them to controlled object storage.

## Monitoring

Baseline checks:

```bash
kubectl get pods -n workspace-production
kubectl logs -n workspace-production deploy/postal-runtime-postal-runtime-web --tail=100
kubectl logs -n workspace-production deploy/postal-runtime-postal-runtime-smtp --tail=100
kubectl logs -n workspace-production deploy/postal-runtime-postal-runtime-worker --tail=100
kubectl get events -n workspace-production --sort-by=.lastTimestamp | tail -80
```

Production alerts should cover:

- Postal web pod unavailable.
- Postal SMTP pod unavailable.
- Postal worker pod unavailable.
- MariaDB pod unavailable.
- RabbitMQ pod unavailable.
- PVC free space below threshold.
- Certificate expiration.
- SMTP port `25` or `587` unreachable.
- Outbound TCP/25 blocked.
- Queue depth rising.
- Bounce rate rising.
- Spam complaint rate rising.

## Security Hardening

Before production:

- Pin Postal image tags.
- Remove secrets from ConfigMaps by rendering `/config/postal.yml` from Secrets in an init container.
- Enable NetworkPolicies after testing traffic paths.
- Use non-default MariaDB and RabbitMQ credentials.
- Set file mode `0600` on `/opt/managed-email/postal-values.yaml`.
- Restrict SSH access to trusted operators.
- Enable host firewall rules for only required ports.
- Use a managed or replicated storage layer.
- Keep admin credentials in a password manager.
- Rotate the initial Postal admin password after first login.
- Run vulnerability scans for Postal, MariaDB, RabbitMQ, and base images.

## Troubleshooting

### Helm Cannot Reach k3s

Symptom:

```text
Kubernetes cluster unreachable: Get "http://localhost:8080/version": connect: connection refused
```

Fix:

```bash
export KUBECONFIG=/etc/rancher/k3s/k3s.yaml
```

### Web Ingress Returns 502

Check web logs:

```bash
kubectl logs -n workspace-production deploy/postal-runtime-postal-runtime-web --tail=120
```

If Postal is listening on `127.0.0.1:5000`, ensure the chart sets:

```text
BIND_ADDRESS=0.0.0.0
```

### Web Returns 500 After Install

Check for missing database tables:

```bash
kubectl logs -n workspace-production deploy/postal-runtime-postal-runtime-web --tail=160
```

If `authie_sessions` or other tables are missing, run the Helm upgrade again so the initialize hook completes:

```bash
helm upgrade --install postal-runtime /opt/managed-email/charts/postal-runtime \
  -n workspace-production \
  -f /opt/managed-email/postal-values.yaml
```

### Mail Server Creation Fails

Symptom:

```text
Access denied for user 'postal'@'%' to database 'postal-server-N'
```

Fix:

```bash
kubectl exec -n workspace-production postal-runtime-postal-runtime-mariadb-0 -- \
  mariadb -uroot -p'ROOT_PASSWORD_FROM_SECRET' \
  -e "GRANT ALL PRIVILEGES ON \`postal-server-%\`.* TO \`postal\`@\`%\`; FLUSH PRIVILEGES; SHOW GRANTS FOR postal;"
```

Fresh installs from the updated chart already include this grant.

### Laptop Cannot Connect To Port 25

Use port `587`:

```bash
nc -vz smtp.example.com 587
```

Many local networks block outbound TCP/25.

### SMTP Fails With 530 From/Sender Name Is Not Valid

Add and verify the sender domain in Postal:

```text
Organization -> Mail Server -> Domains -> Add Domain
```

Then publish the DNS records shown by Postal and retry with a `From:` address at that verified domain.

## Production Go-Live Checklist

- k3s node is healthy.
- Helm release is `deployed`.
- All pods are Running and Ready.
- Web URL returns `302` to `/login`.
- SMTP ports `25` and `587` return Postal ESMTP banners.
- TLS certificate is Ready.
- DNS `A` record points to the production IP.
- Reverse DNS/PTR points to the Postal hostname.
- Sending domain is verified in Postal.
- SPF is published.
- DKIM is published.
- DMARC is published.
- Return-path DNS is published.
- SMTP credentials are created per application.
- Test email succeeds through port `587`.
- Delivery appears in Postal message activity.
- Backups are implemented and restore-tested.
- Monitoring and alerts are active.
- Admin credentials are rotated and stored securely.
