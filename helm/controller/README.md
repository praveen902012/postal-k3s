# controller Helm Chart

## Purpose
Install the controller component for the managed email platform. This scaffold is intentionally minimal for the documentation milestone and will gain workload templates only after module documentation is complete.

## Install
```bash
helm upgrade --install controller ./helm/controller --namespace managed-email-system --create-namespace -f ./helm/controller/values-dev.yaml
```

## Production
```bash
helm upgrade --install controller ./helm/controller --namespace managed-email-system -f ./helm/controller/values-production.yaml --atomic --timeout 20m
```

## Rollback
```bash
helm history controller -n managed-email-system
helm rollback controller <REVISION> -n managed-email-system
```

## Helm Unit Test Example
```yaml
suite: controller configmap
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
