# API Documentation

## Authentication
Phase 1 defines the route surface. JWT validation middleware is added in a later phase and must validate issuer, audience, workspace role, and RBAC permissions before mutations.

## Routes
| Method | Path | Purpose |
| --- | --- | --- |
| POST | `/email-services` | Create email service product record |
| GET | `/email-services` | List email services |
| GET | `/email-services/{id}` | Get email service |
| DELETE | `/email-services/{id}` | Delete email service |
| PATCH | `/email-services/{id}` | Patch desired state |
| POST | `/email-services/{id}/deploy` | Deploy provider runtime |
| POST | `/email-services/{id}/upgrade` | Upgrade provider runtime |
| POST | `/email-services/{id}/scale` | Scale provider runtime |
| POST | `/email-services/{id}/backup` | Request backup |
| POST | `/email-services/{id}/restore` | Restore backup |
| POST | `/email-services/{id}/restart` | Restart runtime |
| POST | `/email-services/{id}/verify-domain` | Verify DNS records |
| GET | `/email-services/{id}/status` | Provider status |
| GET | `/email-services/{id}/metrics` | Provider metrics |
| GET | `/email-services/{id}/events` | Domain events |
| GET | `/email-services/{id}/logs` | Runtime logs |
| POST | `/email-services/{id}/rotate-credentials` | Rotate SMTP/API credentials |
| GET | `/metrics` | Prometheus metrics |

## Example
```bash
curl -X POST http://localhost:8080/email-services \
  -H 'Content-Type: application/json' \
  -d '{"workspaceId":"ws_123","plan":"starter","provider":"postal","domains":["example.com"]}'
```

## Deploy With Resource And Ingress Hints
```bash
curl -X POST http://localhost:8080/email-services/es_123/deploy \
  -H 'Content-Type: application/json' \
  -H 'X-Workspace-ID: ws_123' \
  -H 'X-Workspace-Namespace: workspace-ws-123' \
  -d '{
    "workspaceId":"ws_123",
    "plan":"starter",
    "provider":"postal",
    "domains":["example.com"],
    "resources":{"webReplicas":2,"workerReplicas":2,"smtpReplicas":2},
    "storage":{"storageClass":"longhorn","size":"20Gi"},
    "ingress":{"host":"email.ws_123.example.com","smtpHost":"smtp.ws_123.example.com"}
  }'
```

## Error Shape
```json
{
  "error": "provider_error",
  "message": "operation failed"
}
```
