# monitoring Helm Chart

## Purpose
Install the monitoring component for the managed email platform. This scaffold is intentionally minimal for the documentation milestone and will gain workload templates only after module documentation is complete.

## Install
```bash
helm upgrade --install monitoring ./helm/monitoring --namespace managed-email-system --create-namespace -f ./helm/monitoring/values-dev.yaml
```

## Production
```bash
helm upgrade --install monitoring ./helm/monitoring --namespace managed-email-system -f ./helm/monitoring/values-production.yaml --atomic --timeout 20m
```

## Rollback
```bash
helm history monitoring -n managed-email-system
helm rollback monitoring <REVISION> -n managed-email-system
```

## Helm Unit Test Example
```yaml
suite: monitoring configmap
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
