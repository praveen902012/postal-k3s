# Live Deployment Log: smtp.idlistack.com

## Target
- Server: `178.236.185.87`
- SSH user: `root`
- DNS: `smtp.idlistack.com`
- DNS check result: `smtp.idlistack.com -> 178.236.185.87`
- Goal: run the managed email runtime on k3s and expose Postal SMTP for `smtp.idlistack.com`.

## Safety Notes
- This is a live root server deployment.
- Commands are executed incrementally and validated after each major step.
- Postal deployment can create pods and services, but real email delivery still requires correct DNS, reverse DNS/PTR, outbound port 25, IP reputation, and provider/network allowance.

## Actions Completed

### 1. Server Reachability
Command:

```bash
ssh root@178.236.185.87 'hostname; uname -a'
```

Result:

```text
hostname: db-prod
OS: Ubuntu Linux, kernel 5.15
public IPv4: 178.236.185.87
```

### 2. Initial k3s/Helm Check
Command:

```bash
ssh root@178.236.185.87 'systemctl is-active k3s; command -v helm; command -v kubectl'
```

Result:

```text
k3s inactive/not available in PATH
helm not installed
kubectl not installed before k3s bootstrap
```

### 3. DNS Verification
Command:

```bash
ssh root@178.236.185.87 'dig +short smtp.idlistack.com; curl -4 -s https://ifconfig.me'
```

Result:

```text
smtp.idlistack.com resolves to 178.236.185.87
server public IPv4 is 178.236.185.87
```

### 4. k3s And Helm Bootstrap
Command:

```bash
ssh root@178.236.185.87 'curl -sfL https://get.k3s.io | INSTALL_K3S_EXEC="--write-kubeconfig-mode 644" sh -'
ssh root@178.236.185.87 'curl -fsSL https://raw.githubusercontent.com/helm/helm/main/scripts/get-helm-3 | bash'
```

Result:

```text
k3s active
node db-prod Ready
Helm v3.21.3 installed
```

### 5. Cluster Baseline
Command:

```bash
ssh root@178.236.185.87 'kubectl get sc; kubectl get pods -A; kubectl get svc -A'
```

Result:

```text
default StorageClass: local-path
k3s system pods were starting normally
Traefik installation was in progress through k3s helm jobs
```

### 6. Postal Runtime Chart Copied
Command:

```bash
tar -C email-service-controller/charts -czf - postal-runtime | \
  ssh root@178.236.185.87 'mkdir -p /opt/managed-email/charts; tar -C /opt/managed-email/charts -xzf -'
```

Result:

```text
/opt/managed-email/charts/postal-runtime exists on the server
/opt/managed-email/postal-values.yaml created for smtp.idlistack.com
```

## Current Status
- k3s is installed.
- Helm is installed.
- Postal runtime chart is on the server.
- Values file for `smtp.idlistack.com` is on the server.
- kube-system is healthy.
- Traefik is running as a `LoadBalancer` with external IP `178.236.185.87`.
- cert-manager is installed.
- `letsencrypt-prod` ClusterIssuer has been created.
- Next step: install `postal-runtime` into the workspace namespace.

### 7. k3s System Components Ready
Command:

```bash
ssh root@178.236.185.87 'kubectl get pods -A; kubectl get svc -A'
```

Result:

```text
coredns: Running
local-path-provisioner: Running
metrics-server: Running
traefik: Running
traefik LoadBalancer external IP: 178.236.185.87
```

### 8. Helm Kubeconfig Issue
Command attempted:

```bash
helm upgrade --install cert-manager jetstack/cert-manager -n cert-manager --create-namespace --set crds.enabled=true
```

Result:

```text
Error: Kubernetes cluster unreachable: Get "http://localhost:8080/version": connect: connection refused
```

Cause:

```text
Helm did not automatically use the k3s kubeconfig.
```

Fix:

```bash
export KUBECONFIG=/etc/rancher/k3s/k3s.yaml
```

### 9. cert-manager Installed
Command:

```bash
ssh root@178.236.185.87 'export KUBECONFIG=/etc/rancher/k3s/k3s.yaml; helm upgrade --install cert-manager jetstack/cert-manager -n cert-manager --create-namespace --set crds.enabled=true'
```

Result:

```text
cert-manager v1.21.1 deployed
cert-manager rollout succeeded
cert-manager-webhook rollout succeeded
cert-manager-cainjector rollout succeeded
ClusterIssuer letsencrypt-prod created
```

### 10. Postal Runtime Install Attempt
Command:

```bash
ssh root@178.236.185.87 'export KUBECONFIG=/etc/rancher/k3s/k3s.yaml; helm lint /opt/managed-email/charts/postal-runtime -f /opt/managed-email/postal-values.yaml; helm upgrade --install postal-runtime /opt/managed-email/charts/postal-runtime -n workspace-idlistack --create-namespace -f /opt/managed-email/postal-values.yaml'
```

Result:

```text
helm lint passed
helm install failed during the post-install initialize hook
initialize Job reached BackoffLimitExceeded
MariaDB pod became Running
RabbitMQ pod became Running
Postal web, SMTP, and worker pods entered CrashLoopBackOff
```

### 11. Postal Crash Diagnosis
Command:

```bash
ssh root@178.236.185.87 'export KUBECONFIG=/etc/rancher/k3s/k3s.yaml; kubectl logs -n workspace-idlistack deploy/postal-runtime-postal-runtime-web --tail=160'
```

Result:

```text
Postal failed while parsing generated Rails database configuration.
The visible error was:
Cannot load database configuration:
YAML syntax error occurred while parsing /opt/postal/app/config/database.yml
did not find expected key while parsing a block mapping at line 2 column 3
```

Cause:

```text
The chart rendered ERB expressions such as <%= ENV.fetch("POSTAL_DB_PASSWORD") %>
inside /config/postal.yml. Postal's startup path generated or loaded database
configuration before those values were safe as YAML.
```

Remediation:

```text
The local Helm chart now renders Postal v2 configuration with version: 2 and
quoted password values from Helm values. This unblocks the live bootstrap.
The production hardening follow-up is to replace this with a generated Secret
or init-rendered config file so credentials are not stored in ConfigMaps.
```

### 12. Postal Runtime Deployed After Config Fix
Command:

```bash
ssh root@178.236.185.87 'export KUBECONFIG=/etc/rancher/k3s/k3s.yaml; helm upgrade --install postal-runtime /opt/managed-email/charts/postal-runtime -n workspace-idlistack --create-namespace -f /opt/managed-email/postal-values.yaml'
```

Result:

```text
Release postal-runtime upgraded successfully
status: deployed
revision: 2
cert-manager certificate smtp-idlistack-com-tls is Ready
SMTP service has external IP 178.236.185.87 on port 25
MariaDB, RabbitMQ, Postal web, Postal SMTP, and Postal worker pods are Running
```

Validation:

```text
smtp.idlistack.com:25 is reachable from the server
outbound TCP/25 to gmail-smtp-in.l.google.com is reachable from the server
https://smtp.idlistack.com initially returned HTTP 502
```

### 13. Postal Web 502 Diagnosis
Command:

```bash
ssh root@178.236.185.87 'export KUBECONFIG=/etc/rancher/k3s/k3s.yaml; kubectl logs -n workspace-idlistack deploy/postal-runtime-postal-runtime-web --tail=120'
```

Result:

```text
Puma was listening on http://127.0.0.1:5000 inside the pod.
Kubernetes Service and Traefik route to the pod IP, so localhost-only binding
caused the web ingress to return 502.
```

Remediation:

```text
The local Helm chart now sets BIND_ADDRESS=0.0.0.0 for Postal web and SMTP
containers. This matches the container runtime model where Kubernetes Services
connect through pod IPs.
```

### 14. Postal Web 500 Diagnosis
Command:

```bash
ssh root@178.236.185.87 'export KUBECONFIG=/etc/rancher/k3s/k3s.yaml; kubectl logs -n workspace-idlistack deploy/postal-runtime-postal-runtime-web --tail=160'
```

Result:

```text
https://smtp.idlistack.com changed from HTTP 502 to HTTP 500 after binding to
0.0.0.0, proving Traefik could reach the Postal web process.
The Postal application error was:
Mysql2::Error: Table 'postal.authie_sessions' doesn't exist
```

Cause:

```text
The first Helm post-install initialize hook failed before the config fix, so
Postal's database schema was never created. The chart originally ran the
initialize hook only on post-install.
```

Remediation:

```text
The local Helm chart now runs the initialize hook on post-install and
post-upgrade. The next Helm upgrade should create the missing Postal tables.
```

### 15. Postal Initialized And Admin User Created
Commands:

```bash
ssh root@178.236.185.87 'export KUBECONFIG=/etc/rancher/k3s/k3s.yaml; helm upgrade --install postal-runtime /opt/managed-email/charts/postal-runtime -n workspace-idlistack --create-namespace -f /opt/managed-email/postal-values.yaml'
ssh root@178.236.185.87 'export KUBECONFIG=/etc/rancher/k3s/k3s.yaml; POD=$(kubectl get pod -n workspace-idlistack -l app.kubernetes.io/component=web -o jsonpath="{.items[0].metadata.name}"); PASS=$(openssl rand -base64 18); printf "admin@idlistack.com\nIdliStack\nAdmin\n%s\n%s\n" "$PASS" "$PASS" | kubectl exec -i -n workspace-idlistack "$POD" -- postal make-user'
```

Result:

```text
Postal database schema initialized successfully.
Initial admin user admin@idlistack.com created.
Generated credentials were saved on the server at:
/opt/managed-email/postal-admin-credentials.txt
File mode is 0600 and owned by root.
```

### 16. Stable Rails Secret Key
Change:

```text
The chart now supports postal.config.railsSecretKey and renders it to
rails.secret_key in /config/postal.yml.
```

Live server action:

```text
A generated railsSecretKey was added to:
/opt/managed-email/postal-values.yaml
File mode is 0600 and owned by root.
```

Reason:

```text
Postal warned that it was using an ephemeral secret key for sessions. A stable
secret key is required so browser sessions and signed/encrypted Rails data
survive pod restarts.
```

### 17. Final Runtime Verification
Command:

```bash
ssh root@178.236.185.87 'export KUBECONFIG=/etc/rancher/k3s/k3s.yaml; kubectl get pods,svc,ingress,certificate -n workspace-idlistack -o wide; curl -I --max-time 20 https://smtp.idlistack.com; timeout 10 bash -lc "exec 3<>/dev/tcp/smtp.idlistack.com/25; head -n 1 <&3"; timeout 10 bash -lc "</dev/tcp/gmail-smtp-in.l.google.com/25"'
```

Result:

```text
All workspace-idlistack pods are Running and Ready.
Postal web: https://smtp.idlistack.com returns HTTP 302 to /login.
Postal SMTP: smtp.idlistack.com:25 returns a Postal ESMTP banner.
Outbound TCP/25 from the server to gmail-smtp-in.l.google.com is open.
cert-manager certificate smtp-idlistack-com-tls is Ready.
```

### 18. Mail Server Creation Failure Diagnosis
Context:

```text
After admin login, a Postal organization was created through the UI and mail
server creation was attempted for the organization permalink
tech4good-community.
```

Commands:

```bash
ssh root@178.236.185.87 'export KUBECONFIG=/etc/rancher/k3s/k3s.yaml; kubectl logs -n workspace-idlistack deploy/postal-runtime-postal-runtime-web --since=45m --tail=300'
ssh root@178.236.185.87 'export KUBECONFIG=/etc/rancher/k3s/k3s.yaml; kubectl logs -n workspace-idlistack deploy/postal-runtime-postal-runtime-worker --since=45m --tail=300'
ssh root@178.236.185.87 'export KUBECONFIG=/etc/rancher/k3s/k3s.yaml; kubectl exec -n workspace-idlistack postal-runtime-postal-runtime-mariadb-0 -- mariadb -uroot -ppostal-root -e "SHOW DATABASES; SHOW GRANTS FOR postal;"'
```

Findings:

```text
Kubernetes pods stayed Running and Ready.
Worker and SMTP processes stayed healthy.
Organization creation succeeded:
POST /organizations returned 200.
Mail server creation failed:
POST /org/tech4good-community/servers returned 500.
Postal error:
Access denied for user 'postal'@'%' to database 'postal-server-1'
and later 'postal-server-2'.
```

Cause:

```text
Postal stores each mail server's message data in per-server MariaDB databases
named with the configured message_db prefix, for example postal-server-1 and
postal-server-2. The MariaDB bootstrap user only had privileges on postal.*,
so Postal could not create or use the per-server message databases.
```

Live remediation:

```bash
ssh root@178.236.185.87 'export KUBECONFIG=/etc/rancher/k3s/k3s.yaml; kubectl exec -n workspace-idlistack postal-runtime-postal-runtime-mariadb-0 -- mariadb -uroot -ppostal-root -e "GRANT ALL PRIVILEGES ON \`postal-server-%\`.* TO \`postal\`@\`%\`; FLUSH PRIVILEGES; SHOW GRANTS FOR postal;"'
```

Result:

```text
The postal user now has:
GRANT ALL PRIVILEGES ON `postal`.* TO `postal`@`%`
GRANT ALL PRIVILEGES ON `postal-server-%`.* TO `postal`@`%`
```

Repository/chart remediation:

```text
The postal-runtime Helm chart now includes postal-grants.sql and mounts it into
MariaDB's /docker-entrypoint-initdb.d directory for fresh in-chart MariaDB
installations. The chart update has been copied to:
/opt/managed-email/charts/postal-runtime
```

Retry guidance:

```text
No successful mail server row existed after the failed attempts. Retry mail
server creation from the Postal UI. If the UI still shows an error, inspect web
logs again for the new request_id and database name.
```

### 19. SMTP Submission Port Exposed
Context:

```text
A local swaks test from the user's computer to smtp.idlistack.com:25 timed out.
The server could still connect to smtp.idlistack.com:25 and receive a Postal
ESMTP banner, which indicates the live SMTP service was healthy and the likely
problem was client-side or network-path blocking of outbound TCP/25.
```

Change:

```text
The postal-runtime Service now exposes port 587 in addition to port 25.
Both external ports route to the Postal SMTP container.
```

Validation:

```text
postal-runtime-postal-runtime-smtp service ports:
25:30923/TCP
587:30395/TCP

smtp.idlistack.com:25 returned a Postal ESMTP banner from the server.
smtp.idlistack.com:587 returned a Postal ESMTP banner from the server.
```

Recommendation:

```text
Use smtp.idlistack.com:587 for application/client submission tests. Keep port
25 available for server-to-server SMTP delivery.
```

### 20. SMTP Test Reached Sender Validation
Context:

```text
The user retried swaks against smtp.idlistack.com:587 using the
tech4good-community/idli-staging SMTP credential.
```

Observed SMTP transcript:

```text
Connection to smtp.idlistack.com:587 succeeded.
AUTH LOGIN succeeded.
MAIL FROM:<no-reply@idlistack.com> returned 250 OK.
RCPT TO:<vidya@tech4goodcommunity.com> returned 250 OK.
DATA was accepted with 354 Go ahead.
Final message submission failed with:
530 From/Sender name is not valid.
```

Diagnosis:

```text
Postal rejected the message after parsing the From header. Postal requires the
From domain to match a verified domain on the mail server or organization.
Database inspection showed the mail server exists, but no domains are currently
registered in the Postal domains table.
```

Current database state:

```text
organizations:
1 Tech4Good Community tech4good-community

servers:
3 Idli-staging idli-staging organization_id=1

domains:
empty
```

Required next step:

```text
Add idlistack.com, or the exact sender domain, in Postal under:
Tech4Good Community -> Idli-staging -> Domains

Publish the DNS records shown by Postal and verify the domain. Then retry swaks
using a From address at that verified domain.
```

## Remaining Work Before Production Sending

### Postal Application Setup
- Log in to `https://smtp.idlistack.com/login` using the admin credentials saved on the server.
- Create an organization/server in Postal if the UI does not already contain one.
- Add and verify `idlistack.com` or the exact sending domain.
- Create SMTP credentials or API credentials inside Postal.

### DNS And Deliverability
- Add Postal-provided SPF, DKIM, return-path, and verification TXT/CNAME records for the sending domain.
- Configure DMARC for the domain.
- Configure reverse DNS/PTR for `178.236.185.87` to match `smtp.idlistack.com`.
- Confirm the server provider permits sustained outbound email on TCP/25.
- Warm the sending IP and monitor bounces/complaints before production traffic.

### Platform Hardening
- Move database, RabbitMQ, and Rails secret values out of ConfigMaps and into Secret-backed rendered config.
- Add checksum annotations so ConfigMap/Secret changes automatically roll Postal pods.
- Replace in-chart MariaDB/RabbitMQ with the platform PostgreSQL/operator-compatible and managed queue strategy if required by the final architecture.
- Add backup jobs that actually export database and object data to managed object storage.
- Add ServiceMonitor and PrometheusRule once CRDs are available on the live cluster.

## Next Planned Commands

```bash
kubectl get pods -n workspace-idlistack
kubectl logs -n workspace-idlistack deploy/postal-runtime-postal-runtime-web --tail=100
kubectl logs -n workspace-idlistack deploy/postal-runtime-postal-runtime-smtp --tail=100
cat /opt/managed-email/postal-admin-credentials.txt
```
