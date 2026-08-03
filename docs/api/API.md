# Managed Email Platform API

## Authentication
All endpoints require the existing platform JWT:

```http
Authorization: Bearer <jwt>
```

The backend must validate workspace membership, role authorization, subscription state, and plan limits through existing platform services.

## Rate Limits
- Deployment mutations: 10 requests per workspace per minute.
- Domain verification checks: 30 requests per workspace per hour.
- Logs and analytics reads: 120 requests per user per minute.
- Credential creation: 10 active credentials per deployment unless the plan allows more.

## Error Shape
```json
{
  "error": {
    "code": "workspace_not_found",
    "message": "Workspace was not found or is not accessible",
    "requestId": "req_123"
  }
}
```

## Endpoints
| Method | Path | Purpose |
| --- | --- | --- |
| POST | /v1/workspaces/:workspaceId/email/deployments | Create one-click Postal deployment |
| GET | /v1/workspaces/:workspaceId/email/deployments | List deployments |
| GET | /v1/workspaces/:workspaceId/email/deployments/:deploymentId | Get deployment status |
| PATCH | /v1/workspaces/:workspaceId/email/deployments/:deploymentId | Update plan/configuration |
| DELETE | /v1/workspaces/:workspaceId/email/deployments/:deploymentId | Delete deployment |
| POST | /v1/workspaces/:workspaceId/email/domains | Add sending domain |
| GET | /v1/workspaces/:workspaceId/email/domains | List domains |
| POST | /v1/workspaces/:workspaceId/email/domains/:domainId/verify | Recheck DNS verification |
| POST | /v1/workspaces/:workspaceId/email/credentials | Create SMTP/API credential |
| GET | /v1/workspaces/:workspaceId/email/messages | List messages |
| GET | /v1/workspaces/:workspaceId/email/messages/:messageId | Get message details |
| GET | /v1/workspaces/:workspaceId/email/analytics | Read delivery analytics |
| GET | /v1/workspaces/:workspaceId/email/logs | Read normalized logs |
| POST | /v1/workspaces/:workspaceId/email/plans/change | Change plan |

## Request And Response Contracts
Deployment create request:
```json
{
  "planId": "starter",
  "region": "us-east-1",
  "hostname": "smtp.workspace-a.example.com"
}
```

Deployment response:
```json
{
  "deploymentId": "emd_123",
  "workspaceId": "ws_123",
  "status": "provisioning",
  "namespace": "workspace-a",
  "planId": "starter"
}
```

Domain create request:
```json
{
  "domain": "example.com"
}
```

Domain response:
```json
{
  "domainId": "dom_123",
  "status": "pending_verification",
  "records": [
    {"type":"TXT","name":"example.com","value":"v=spf1 include:mail.example.net ~all"},
    {"type":"TXT","name":"postal._domainkey.example.com","value":"v=DKIM1; k=rsa; p=..."},
    {"type":"TXT","name":"_dmarc.example.com","value":"v=DMARC1; p=none"}
  ]
}
```

Credential create response:
```json
{
  "credentialId": "cred_123",
  "smtpUsername": "ws_123:cred_123",
  "smtpPassword": "shown-once",
  "apiKey": "shown-once"
}
```

## Examples

### curl
```bash
curl -X POST "$BASE_URL/v1/workspaces/ws_123/email/deployments" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"planId":"starter","region":"us-east-1"}'
```

### Python
```python
import requests
requests.post(f"{base_url}/v1/workspaces/ws_123/email/deployments", headers={"Authorization": f"Bearer {token}"}, json={"planId": "starter", "region": "us-east-1"})
```

### Node
```js
await fetch(`${baseUrl}/v1/workspaces/ws_123/email/deployments`, { method: "POST", headers: { Authorization: `Bearer ${token}`, "Content-Type": "application/json" }, body: JSON.stringify({ planId: "starter", region: "us-east-1" }) });
```

### Go
```go
req, _ := http.NewRequest("POST", baseURL+"/v1/workspaces/ws_123/email/deployments", strings.NewReader(`{"planId":"starter","region":"us-east-1"}`))
req.Header.Set("Authorization", "Bearer "+token)
req.Header.Set("Content-Type", "application/json")
```

### PHP
```php
$client->post("$baseUrl/v1/workspaces/ws_123/email/deployments", ["headers" => ["Authorization" => "Bearer $token"], "json" => ["planId" => "starter", "region" => "us-east-1"]]);
```

### Java
```java
HttpRequest request = HttpRequest.newBuilder(URI.create(baseUrl + "/v1/workspaces/ws_123/email/deployments")).header("Authorization", "Bearer " + token).POST(HttpRequest.BodyPublishers.ofString("{\"planId\":\"starter\",\"region\":\"us-east-1\"}")).build();
```
