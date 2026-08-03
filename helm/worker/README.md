# worker Helm Chart

## Purpose
Install the worker component for the managed email platform. This scaffold is intentionally minimal for the documentation milestone and will gain workload templates only after module documentation is complete.

## Install
```bash
helm upgrade --install worker ./helm/worker --namespace managed-email-system --create-namespace -f ./helm/worker/values-dev.yaml
```

## Production
```bash
helm upgrade --install worker ./helm/worker --namespace managed-email-system -f ./helm/worker/values-production.yaml --atomic --timeout 20m
```

## Rollback
```bash
helm history worker -n managed-email-system
helm rollback worker <REVISION> -n managed-email-system
```

## Helm Unit Test Example
```yaml
suite: worker configmap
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
