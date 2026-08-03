# web Helm Chart

## Purpose
Install the web component for the managed email platform. This scaffold is intentionally minimal for the documentation milestone and will gain workload templates only after module documentation is complete.

## Install
```bash
helm upgrade --install web ./helm/web --namespace managed-email-system --create-namespace -f ./helm/web/values-dev.yaml
```

## Production
```bash
helm upgrade --install web ./helm/web --namespace managed-email-system -f ./helm/web/values-production.yaml --atomic --timeout 20m
```

## Rollback
```bash
helm history web -n managed-email-system
helm rollback web <REVISION> -n managed-email-system
```

## Helm Unit Test Example
```yaml
suite: web configmap
templates:
  - templates/configmap.yaml
tests:
  - it: renders a ConfigMap
    asserts:
      - isKind:
          of: ConfigMap
```

## Dependencies
Document chart dependencies before adding them. Platform dependencies such as ingress, ExternalDNS, cert-manager, monitoring, logging, PostgreSQL operator, Redis, object storage, auth, billing, and workspace provisioning are expected to exist.
