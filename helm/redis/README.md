# redis Helm Chart

## Purpose
Install the redis component for the managed email platform. This scaffold is intentionally minimal for the documentation milestone and will gain workload templates only after module documentation is complete.

## Install
```bash
helm upgrade --install redis ./helm/redis --namespace managed-email-system --create-namespace -f ./helm/redis/values-dev.yaml
```

## Production
```bash
helm upgrade --install redis ./helm/redis --namespace managed-email-system -f ./helm/redis/values-production.yaml --atomic --timeout 20m
```

## Rollback
```bash
helm history redis -n managed-email-system
helm rollback redis <REVISION> -n managed-email-system
```

## Helm Unit Test Example
```yaml
suite: redis configmap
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
