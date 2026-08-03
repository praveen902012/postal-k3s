# Examples

## Create Service
```bash
curl -s -X POST http://localhost:8080/email-services \
  -H 'Content-Type: application/json' \
  -d '{"workspaceId":"ws_123","provider":"postal","plan":"starter","domains":["example.com"]}'
```

## Deploy Service
```bash
curl -s -X POST http://localhost:8080/email-services/es_123/deploy \
  -H 'Content-Type: application/json' \
  -H 'X-Workspace-ID: ws_123' \
  -d '{"workspaceId":"ws_123","provider":"postal","plan":"starter","domains":["example.com"]}'
```

## Verify Domain
```bash
curl -s -X POST http://localhost:8080/email-services/es_123/verify-domain \
  -H 'Content-Type: application/json' \
  -H 'X-Workspace-ID: ws_123' \
  -d '{"domain":"example.com"}'
```

## Apply EmailService CRD
```bash
kubectl apply -f deploy/crds/emailservices.email.managed.example.com.yaml
kubectl create namespace workspace-ws-123
kubectl apply -f examples/emailservice.yaml
kubectl get emailservices -n workspace-ws-123
```

## Request Manual Backup
```bash
kubectl annotate emailservice transactional \
  -n workspace-ws-123 \
  email.managed.example.com/backup-requested-at="$(date -u +%Y%m%dT%H%M%SZ)" \
  --overwrite
```

## Request Restore
```bash
kubectl annotate emailservice transactional \
  -n workspace-ws-123 \
  email.managed.example.com/restore-backup-id="backup_transactional_1700000000" \
  --overwrite
```
