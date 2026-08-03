#!/usr/bin/env bash
set -Eeuo pipefail

log() {
  printf '[%s] %s\n' "$(date -u +%Y-%m-%dT%H:%M:%SZ)" "$*"
}

fail() {
  printf 'ERROR: %s\n' "$*" >&2
  exit 1
}

require_cmd() {
  command -v "$1" >/dev/null 2>&1 || fail "missing required command: $1"
}

usage() {
  cat <<'EOF'
Deploy Postal runtime on a k3s server.

Remote mode, run from this repository:

  TARGET_HOST=root@203.0.113.10 \
  POSTAL_HOST=smtp.example.com \
  POSTAL_DOMAIN=example.com \
  ACME_EMAIL=admin@example.com \
  ./scripts/deploy-postal-k3s.sh

Local mode, run on the k3s server from this repository or with CHART_SOURCE set:

  POSTAL_HOST=smtp.example.com \
  POSTAL_DOMAIN=example.com \
  ACME_EMAIL=admin@example.com \
  sudo -E ./scripts/deploy-postal-k3s.sh

Required variables:
  POSTAL_HOST       Public hostname, for example smtp.example.com
  POSTAL_DOMAIN     Sending domain to configure in values, for example example.com
  ACME_EMAIL        Email address for Let's Encrypt account registration

Optional variables:
  TARGET_HOST       SSH target. If set, this script deploys remotely.
  SSH_OPTS          Extra SSH options.
  WORKSPACE_ID      Default: derived from POSTAL_DOMAIN
  SERVICE_ID        Default: smtp
  NAMESPACE         Default: workspace-${WORKSPACE_ID}
  RELEASE_NAME      Default: postal-runtime
  POSTAL_IMAGE_TAG  Default: 3.3.7
  STORAGE_CLASS     Default: local-path
  WEB_REPLICAS      Default: 1
  SMTP_REPLICAS     Default: 1
  WORKER_REPLICAS   Default: 1
  SMTP_PORT         Default: 25
  SUBMISSION_PORT   Default: 587
  WEB_PORT          Default: 5000
  VALUES_PATH       Default: /opt/managed-email/postal-values.yaml
  CHART_DEST        Default: /opt/managed-email/charts/postal-runtime
  CHART_SOURCE      Default local chart path when running locally
  INSTALL_K3S       Default: true
  INSTALL_HELM      Default: true
  INSTALL_CERT_MANAGER Default: true
  CREATE_ADMIN      Default: true
  ADMIN_EMAIL       Default: admin@${POSTAL_DOMAIN}
  ADMIN_FIRST_NAME  Default: Postal
  ADMIN_LAST_NAME   Default: Admin
  ADMIN_CREDS_PATH  Default: /opt/managed-email/postal-admin-credentials.txt
  BACKUP_ENABLED    Default: true
  NETWORK_POLICY_ENABLED Default: false
  MONITORING_ENABLED Default: false

The script writes generated secrets to VALUES_PATH with mode 0600.
EOF
}

if [[ "${1:-}" == "-h" || "${1:-}" == "--help" ]]; then
  usage
  exit 0
fi

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
DEFAULT_CHART_SOURCE="$REPO_ROOT/email-service-controller/charts/postal-runtime"

if [[ -n "${TARGET_HOST:-}" && "${REMOTE_EXECUTION:-}" != "1" ]]; then
  require_cmd ssh
  require_cmd tar

  [[ -d "$DEFAULT_CHART_SOURCE" ]] || fail "chart not found at $DEFAULT_CHART_SOURCE"
  [[ -n "${POSTAL_HOST:-}" ]] || fail "POSTAL_HOST is required"
  [[ -n "${POSTAL_DOMAIN:-}" ]] || fail "POSTAL_DOMAIN is required"
  [[ -n "${ACME_EMAIL:-}" ]] || fail "ACME_EMAIL is required"

  REMOTE_DIR="/tmp/postal-k3s-deploy-$(date -u +%Y%m%dT%H%M%SZ)"
  SSH_OPTS_VALUE="${SSH_OPTS:-}"

  log "Preparing remote deployment directory on $TARGET_HOST: $REMOTE_DIR"
  # shellcheck disable=SC2086
  ssh $SSH_OPTS_VALUE "$TARGET_HOST" "mkdir -p '$REMOTE_DIR/charts' '$REMOTE_DIR/scripts'"

  log "Copying postal-runtime chart to $TARGET_HOST"
  tar -C "$REPO_ROOT/email-service-controller/charts" -czf - postal-runtime | \
    ssh $SSH_OPTS_VALUE "$TARGET_HOST" "tar -C '$REMOTE_DIR/charts' -xzf -"

  log "Copying deploy script to $TARGET_HOST"
  tar -C "$SCRIPT_DIR" -czf - "$(basename "$0")" | \
    ssh $SSH_OPTS_VALUE "$TARGET_HOST" "tar -C '$REMOTE_DIR/scripts' -xzf - && chmod +x '$REMOTE_DIR/scripts/$(basename "$0")'"

  log "Starting remote deployment"
  # shellcheck disable=SC2029,SC2086
  ssh $SSH_OPTS_VALUE "$TARGET_HOST" \
    "REMOTE_EXECUTION=1 \
     CHART_SOURCE='$REMOTE_DIR/charts/postal-runtime' \
     POSTAL_HOST='${POSTAL_HOST}' \
     POSTAL_DOMAIN='${POSTAL_DOMAIN}' \
     ACME_EMAIL='${ACME_EMAIL}' \
     WORKSPACE_ID='${WORKSPACE_ID:-}' \
     SERVICE_ID='${SERVICE_ID:-}' \
     NAMESPACE='${NAMESPACE:-}' \
     RELEASE_NAME='${RELEASE_NAME:-}' \
     POSTAL_IMAGE_TAG='${POSTAL_IMAGE_TAG:-}' \
     STORAGE_CLASS='${STORAGE_CLASS:-}' \
     WEB_REPLICAS='${WEB_REPLICAS:-}' \
     SMTP_REPLICAS='${SMTP_REPLICAS:-}' \
     WORKER_REPLICAS='${WORKER_REPLICAS:-}' \
     SMTP_PORT='${SMTP_PORT:-}' \
     SUBMISSION_PORT='${SUBMISSION_PORT:-}' \
     WEB_PORT='${WEB_PORT:-}' \
     VALUES_PATH='${VALUES_PATH:-}' \
     CHART_DEST='${CHART_DEST:-}' \
     INSTALL_K3S='${INSTALL_K3S:-}' \
     INSTALL_HELM='${INSTALL_HELM:-}' \
     INSTALL_CERT_MANAGER='${INSTALL_CERT_MANAGER:-}' \
     CREATE_ADMIN='${CREATE_ADMIN:-}' \
     ADMIN_EMAIL='${ADMIN_EMAIL:-}' \
     ADMIN_FIRST_NAME='${ADMIN_FIRST_NAME:-}' \
     ADMIN_LAST_NAME='${ADMIN_LAST_NAME:-}' \
     ADMIN_CREDS_PATH='${ADMIN_CREDS_PATH:-}' \
     BACKUP_ENABLED='${BACKUP_ENABLED:-}' \
     NETWORK_POLICY_ENABLED='${NETWORK_POLICY_ENABLED:-}' \
     MONITORING_ENABLED='${MONITORING_ENABLED:-}' \
     bash '$REMOTE_DIR/scripts/$(basename "$0")'"
  exit 0
fi

[[ -n "${POSTAL_HOST:-}" ]] || fail "POSTAL_HOST is required"
[[ -n "${POSTAL_DOMAIN:-}" ]] || fail "POSTAL_DOMAIN is required"
[[ -n "${ACME_EMAIL:-}" ]] || fail "ACME_EMAIL is required"

require_cmd curl
require_cmd openssl

WORKSPACE_ID="${WORKSPACE_ID:-$(printf '%s' "$POSTAL_DOMAIN" | tr '[:upper:].' '[:lower:]-' | sed 's/[^a-z0-9-]/-/g; s/--*/-/g; s/^-//; s/-$//')}"
SERVICE_ID="${SERVICE_ID:-smtp}"
NAMESPACE="${NAMESPACE:-workspace-${WORKSPACE_ID}}"
RELEASE_NAME="${RELEASE_NAME:-postal-runtime}"
POSTAL_IMAGE_TAG="${POSTAL_IMAGE_TAG:-3.3.7}"
STORAGE_CLASS="${STORAGE_CLASS:-local-path}"
POSTAL_ORGANIZATION_NAME="${POSTAL_ORGANIZATION_NAME:-$POSTAL_DOMAIN}"
WEB_REPLICAS="${WEB_REPLICAS:-1}"
SMTP_REPLICAS="${SMTP_REPLICAS:-1}"
WORKER_REPLICAS="${WORKER_REPLICAS:-1}"
SMTP_PORT="${SMTP_PORT:-25}"
SUBMISSION_PORT="${SUBMISSION_PORT:-587}"
WEB_PORT="${WEB_PORT:-5000}"
VALUES_PATH="${VALUES_PATH:-/opt/managed-email/postal-values.yaml}"
CHART_DEST="${CHART_DEST:-/opt/managed-email/charts/postal-runtime}"
CHART_SOURCE="${CHART_SOURCE:-$DEFAULT_CHART_SOURCE}"
INSTALL_K3S="${INSTALL_K3S:-true}"
INSTALL_HELM="${INSTALL_HELM:-true}"
INSTALL_CERT_MANAGER="${INSTALL_CERT_MANAGER:-true}"
CREATE_ADMIN="${CREATE_ADMIN:-true}"
ADMIN_EMAIL="${ADMIN_EMAIL:-admin@${POSTAL_DOMAIN}}"
ADMIN_FIRST_NAME="${ADMIN_FIRST_NAME:-Postal}"
ADMIN_LAST_NAME="${ADMIN_LAST_NAME:-Admin}"
ADMIN_CREDS_PATH="${ADMIN_CREDS_PATH:-/opt/managed-email/postal-admin-credentials.txt}"
BACKUP_ENABLED="${BACKUP_ENABLED:-true}"
NETWORK_POLICY_ENABLED="${NETWORK_POLICY_ENABLED:-false}"
MONITORING_ENABLED="${MONITORING_ENABLED:-false}"
TLS_SECRET="${TLS_SECRET:-$(printf '%s' "$POSTAL_HOST" | tr '[:upper:].' '[:lower:]-' | sed 's/[^a-z0-9-]/-/g; s/--*/-/g; s/^-//; s/-$//')-tls}"

for yaml_value in POSTAL_HOST POSTAL_DOMAIN WORKSPACE_ID SERVICE_ID POSTAL_IMAGE_TAG STORAGE_CLASS POSTAL_ORGANIZATION_NAME TLS_SECRET ADMIN_EMAIL; do
  value="${!yaml_value}"
  if [[ "$value" == *'"'* || "$value" == *$'\n'* ]]; then
    fail "$yaml_value must not contain double quotes or newlines"
  fi
done

if [[ "$(id -u)" -ne 0 ]]; then
  fail "run as root on the target server, or use TARGET_HOST=root@server from your workstation"
fi

if [[ "$INSTALL_K3S" == "true" ]] && ! command -v k3s >/dev/null 2>&1; then
  log "Installing k3s"
  curl -sfL https://get.k3s.io | INSTALL_K3S_EXEC="--write-kubeconfig-mode 644" sh -
else
  log "k3s already installed or INSTALL_K3S=false"
fi

export KUBECONFIG=/etc/rancher/k3s/k3s.yaml
require_cmd kubectl

log "Waiting for k3s node readiness"
kubectl wait --for=condition=Ready node --all --timeout=180s

if [[ "$INSTALL_HELM" == "true" ]] && ! command -v helm >/dev/null 2>&1; then
  log "Installing Helm"
  curl -fsSL https://raw.githubusercontent.com/helm/helm/main/scripts/get-helm-3 | bash
else
  log "Helm already installed or INSTALL_HELM=false"
fi
require_cmd helm

if [[ "$INSTALL_CERT_MANAGER" == "true" ]]; then
  log "Installing or upgrading cert-manager"
  helm repo add jetstack https://charts.jetstack.io >/dev/null 2>&1 || true
  helm repo update
  helm upgrade --install cert-manager jetstack/cert-manager \
    --namespace cert-manager \
    --create-namespace \
    --set crds.enabled=true

  kubectl rollout status deployment/cert-manager -n cert-manager --timeout=180s
  kubectl rollout status deployment/cert-manager-webhook -n cert-manager --timeout=180s
  kubectl rollout status deployment/cert-manager-cainjector -n cert-manager --timeout=180s
else
  log "Skipping cert-manager install because INSTALL_CERT_MANAGER=false"
fi

log "Applying letsencrypt-prod ClusterIssuer"
cat >/tmp/letsencrypt-prod.yaml <<EOF
apiVersion: cert-manager.io/v1
kind: ClusterIssuer
metadata:
  name: letsencrypt-prod
spec:
  acme:
    email: ${ACME_EMAIL}
    server: https://acme-v02.api.letsencrypt.org/directory
    privateKeySecretRef:
      name: letsencrypt-prod-account-key
    solvers:
      - http01:
          ingress:
            class: traefik
EOF
kubectl apply -f /tmp/letsencrypt-prod.yaml

[[ -d "$CHART_SOURCE" ]] || fail "chart source not found: $CHART_SOURCE"
log "Installing chart files to $CHART_DEST"
mkdir -p "$(dirname "$CHART_DEST")"
rm -rf "$CHART_DEST"
cp -R "$CHART_SOURCE" "$CHART_DEST"

log "Writing values to $VALUES_PATH"
mkdir -p "$(dirname "$VALUES_PATH")"
POSTAL_RAILS_SECRET_KEY="${POSTAL_RAILS_SECRET_KEY:-$(openssl rand -hex 64)}"
POSTAL_DATABASE_PASSWORD="${POSTAL_DATABASE_PASSWORD:-$(openssl rand -base64 32)}"
POSTAL_DATABASE_ROOT_PASSWORD="${POSTAL_DATABASE_ROOT_PASSWORD:-$(openssl rand -base64 32)}"
POSTAL_RABBITMQ_PASSWORD="${POSTAL_RABBITMQ_PASSWORD:-$(openssl rand -base64 32)}"

umask 077
cat >"$VALUES_PATH" <<EOF
workspaceId: "${WORKSPACE_ID}"
serviceId: "${SERVICE_ID}"
plan: production
provider: postal
domains:
  - "${POSTAL_DOMAIN}"

postal:
  version: "${POSTAL_IMAGE_TAG}"
  image:
    repository: ghcr.io/postalserver/postal
    tag: "${POSTAL_IMAGE_TAG}"
    pullPolicy: IfNotPresent
  web:
    replicas: ${WEB_REPLICAS}
    port: ${WEB_PORT}
  smtp:
    replicas: ${SMTP_REPLICAS}
    host: "${POSTAL_HOST}"
    port: ${SMTP_PORT}
    submissionPort: ${SUBMISSION_PORT}
    serviceType: LoadBalancer
    starttls: true
  worker:
    replicas: ${WORKER_REPLICAS}
  ingress:
    enabled: true
    host: "${POSTAL_HOST}"
    tlsSecret: "${TLS_SECRET}"
    certIssuer: letsencrypt-prod
    annotations: {}
  storage:
    className: "${STORAGE_CLASS}"
    size: 25Gi
  config:
    organizationName: "${POSTAL_ORGANIZATION_NAME}"
    webHostname: "${POSTAL_HOST}"
    smtpHostname: "${POSTAL_HOST}"
    webProtocol: https
    defaultFromAddress: "no-reply@${POSTAL_DOMAIN}"
    railsSecretKey: "${POSTAL_RAILS_SECRET_KEY}"
  monitoring:
    serviceMonitor: ${MONITORING_ENABLED}
    prometheusRule: ${MONITORING_ENABLED}
  backup:
    enabled: ${BACKUP_ENABLED}
    schedule: "0 */6 * * *"
  networkPolicy:
    enabled: ${NETWORK_POLICY_ENABLED}
  initialize:
    enabled: true
    createAdmin: false

mariadb:
  enabled: true
  auth:
    database: postal
    username: postal
    password: "${POSTAL_DATABASE_PASSWORD}"
    rootPassword: "${POSTAL_DATABASE_ROOT_PASSWORD}"
  storage:
    className: "${STORAGE_CLASS}"
    size: 20Gi

rabbitmq:
  enabled: true
  auth:
    username: postal
    password: "${POSTAL_RABBITMQ_PASSWORD}"
    vhost: postal
  storage:
    className: "${STORAGE_CLASS}"
    size: 10Gi
EOF
chmod 600 "$VALUES_PATH"

log "Checking DNS alignment"
SERVER_IP="$(curl -4 -s --max-time 10 https://ifconfig.me || true)"
DNS_IP="$(dig +short "$POSTAL_HOST" A 2>/dev/null | tail -n 1 || true)"
log "Server public IPv4: ${SERVER_IP:-unknown}"
log "DNS A record for $POSTAL_HOST: ${DNS_IP:-not-found}"
if [[ -n "$SERVER_IP" && -n "$DNS_IP" && "$SERVER_IP" != "$DNS_IP" ]]; then
  log "WARNING: DNS A record does not match server public IP. TLS issuance may fail."
fi

log "Deploying Postal runtime"
helm lint "$CHART_DEST" -f "$VALUES_PATH"
helm upgrade --install "$RELEASE_NAME" "$CHART_DEST" \
  --namespace "$NAMESPACE" \
  --create-namespace \
  -f "$VALUES_PATH"

log "Waiting for Postal rollouts"
kubectl rollout status "deployment/${RELEASE_NAME}-postal-runtime-web" -n "$NAMESPACE" --timeout=240s
kubectl rollout status "deployment/${RELEASE_NAME}-postal-runtime-smtp" -n "$NAMESPACE" --timeout=240s
kubectl rollout status "deployment/${RELEASE_NAME}-postal-runtime-worker" -n "$NAMESPACE" --timeout=240s

log "Waiting for stateful dependencies"
kubectl rollout status "statefulset/${RELEASE_NAME}-postal-runtime-mariadb" -n "$NAMESPACE" --timeout=240s
kubectl rollout status "statefulset/${RELEASE_NAME}-postal-runtime-rabbitmq" -n "$NAMESPACE" --timeout=240s

if [[ "$CREATE_ADMIN" == "true" && ! -f "$ADMIN_CREDS_PATH" ]]; then
  log "Creating initial Postal admin user $ADMIN_EMAIL"
  POD="$(kubectl get pod -n "$NAMESPACE" -l app.kubernetes.io/component=web -o jsonpath='{.items[0].metadata.name}')"
  ADMIN_PASSWORD="${ADMIN_PASSWORD:-$(openssl rand -base64 24)}"
  printf "%s\n%s\n%s\n%s\n%s\n" "$ADMIN_EMAIL" "$ADMIN_FIRST_NAME" "$ADMIN_LAST_NAME" "$ADMIN_PASSWORD" "$ADMIN_PASSWORD" | \
    kubectl exec -i -n "$NAMESPACE" "$POD" -- postal make-user

  umask 077
  mkdir -p "$(dirname "$ADMIN_CREDS_PATH")"
  {
    printf 'Postal admin URL: https://%s/login\n' "$POSTAL_HOST"
    printf 'Email: %s\n' "$ADMIN_EMAIL"
    printf 'Password: %s\n' "$ADMIN_PASSWORD"
  } >"$ADMIN_CREDS_PATH"
  chmod 600 "$ADMIN_CREDS_PATH"
else
  log "Skipping admin creation because CREATE_ADMIN=$CREATE_ADMIN or credentials file already exists"
fi

log "Final resource state"
kubectl get pods,svc,ingress,certificate,pvc -n "$NAMESPACE" -o wide

log "Checking HTTPS endpoint"
curl -k -I --max-time 20 "https://${POSTAL_HOST}" || true

log "Checking SMTP banners from server network"
timeout 10 bash -lc "exec 3<>/dev/tcp/${POSTAL_HOST}/${SMTP_PORT}; head -n 1 <&3" || true
timeout 10 bash -lc "exec 3<>/dev/tcp/${POSTAL_HOST}/${SUBMISSION_PORT}; head -n 1 <&3" || true

log "Checking outbound TCP/25"
timeout 10 bash -lc '</dev/tcp/gmail-smtp-in.l.google.com/25' && log "outbound_25_open" || log "outbound_25_failed"

cat <<EOF

Deployment complete.

Postal web:
  https://${POSTAL_HOST}/login

Namespace:
  ${NAMESPACE}

Admin credentials:
  ${ADMIN_CREDS_PATH}

Values file:
  ${VALUES_PATH}

Next steps:
  1. Log in to Postal.
  2. Create organization and mail server if needed.
  3. Add and verify ${POSTAL_DOMAIN}.
  4. Publish SPF, DKIM, DMARC, return-path, and PTR DNS records.
  5. Create SMTP credentials.
  6. Test with swaks on port ${SUBMISSION_PORT}.

EOF
