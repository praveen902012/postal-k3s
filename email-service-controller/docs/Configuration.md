# Configuration

## Environment Variables
| Variable | Required | Description |
| --- | --- | --- |
| `EMAIL_CONTROLLER_SERVER_ADDRESS` | No | API bind address. Default `:8080`. |
| `EMAIL_CONTROLLER_LOG_LEVEL` | No | Zap log level. Default `info`. |
| `EMAIL_CONTROLLER_LOG_DEVELOPMENT` | No | Development logging mode. Default `false`. |
| `EMAIL_CONTROLLER_DATABASE_DSN` | Yes | PostgreSQL DSN for GORM. |
| `EMAIL_CONTROLLER_JWT_ISSUER` | Later phase | Expected JWT issuer. |
| `EMAIL_CONTROLLER_JWT_AUDIENCE` | Later phase | Expected JWT audience. |
| `EMAIL_CONTROLLER_POSTAL_CHART_REF` | No | Postal chart reference hidden inside provider config. |
| `EMAIL_CONTROLLER_POSTAL_VERSION` | No | Default Postal provider chart version. |
| `EMAIL_CONTROLLER_POSTAL_BASE_DOMAIN` | No | Base domain for managed dashboard and SMTP hostnames. |
| `EMAIL_CONTROLLER_POSTAL_CERT_ISSUER` | No | cert-manager ClusterIssuer name used by provider-generated ingress values. |
| `EMAIL_CONTROLLER_POSTAL_STORAGE_CLASS` | No | StorageClass used by provider-generated persistent storage values. |
| `EMAIL_CONTROLLER_HELM_NAMESPACE` | No | Default Helm namespace. |
| `EMAIL_CONTROLLER_HELM_OPERATION_TIMEOUT` | No | Helm timeout duration. |

## Secrets
Store database credentials, JWT keys, provider credentials, SMTP passwords, and DKIM private keys in the existing secret management system and Kubernetes Secrets where runtime access is required.

## Metrics
The API exposes Prometheus metrics at:

```bash
curl http://localhost:8080/metrics
```
