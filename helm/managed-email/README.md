# managed-email Helm Chart

## Purpose
Install the managed-email component for the managed email platform. This scaffold is intentionally minimal for the documentation milestone and will gain workload templates only after module documentation is complete.

## Install
```bash
helm upgrade --install managed-email ./helm/managed-email --namespace managed-email-system --create-namespace -f ./helm/managed-email/values-dev.yaml
```

## Production
```bash
helm upgrade --install managed-email ./helm/managed-email --namespace managed-email-system -f ./helm/managed-email/values-production.yaml --atomic --timeout 20m
```

## Rollback
```bash
helm history managed-email -n managed-email-system
helm rollback managed-email <REVISION> -n managed-email-system
```

## Helm Unit Test Example
```yaml
suite: managed-email configmap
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
