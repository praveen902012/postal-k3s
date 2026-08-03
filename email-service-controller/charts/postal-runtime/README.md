# Postal Runtime Chart

## Purpose
Deploy a workspace-scoped Postal runtime for the managed email platform. The chart runs the official Postal container image as three independent processes: web, SMTP, and worker.

## Sources
Postal's official documentation states that the container is hosted at `ghcr.io/postalserver/postal`, that version tags should be pinned for production, and that successful installations run `postal web-server`, `postal smtp-server`, and `postal worker`. Postal expects configuration mounted under `/config`, including `postal.yml` and `signing.key`.

## Install Locally
```bash
helm upgrade --install postal-runtime ./charts/postal-runtime \
  -n workspace-ws-123 \
  --create-namespace \
  --set workspaceId=ws-123 \
  --set serviceId=transactional \
  --set postal.ingress.host=postal.local.example.test \
  --set postal.smtp.host=smtp.local.example.test
```

## Render
```bash
helm lint charts/postal-runtime
helm template postal-runtime charts/postal-runtime > /tmp/postal-runtime.yaml
```

## Production Notes
- Use external MariaDB/RabbitMQ or operator-managed resources.
- Replace the development signing key.
- Configure real DNS records and reverse DNS.
- Confirm outbound port 25 is not blocked by the infrastructure provider.
- Use pinned Postal image tags.
