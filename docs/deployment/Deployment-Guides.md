# Deployment Guides

## Current Postal Runtime On k3s
Use [Production-k3s-Postal-Runtime.md](Production-k3s-Postal-Runtime.md) to reproduce the working `smtp.idlistack.com` Postal runtime deployment on a production k3s server. It includes the live architecture, server layout, values file, install commands, verification commands, upgrade/rollback, troubleshooting, and production hardening checklist.

## Local Deployment
```bash
npm install
npm run docs:validate
helm lint helm/postal
helm template postal-dev helm/postal -f helm/postal/values-dev.yaml
```

## Production Deployment
```bash
helm dependency update helm/managed-email
helm upgrade --install managed-email helm/managed-email \
  --namespace managed-email-system \
  --create-namespace \
  -f helm/managed-email/values-production.yaml
```

## HA Deployment
Use production values with at least three replicas for backend, workers, controller, and frontend. Require PDBs, anti-affinity, HPAs, and durable managed PostgreSQL/RabbitMQ.

## Air-Gapped Deployment
Mirror container images and Helm dependencies into the private registry, set image repositories in values files, and disable dynamic dependency downloads in CI/CD.

## Zero Downtime Update
```bash
helm upgrade managed-email helm/managed-email -n managed-email-system -f helm/managed-email/values-production.yaml --atomic --timeout 20m
```

## Rollback
```bash
helm history managed-email -n managed-email-system
helm rollback managed-email <REVISION> -n managed-email-system
```

## Disaster Recovery
Restore database backups first, restore object storage artifacts, reinstall chart versions matching backup metadata, then reconcile workspace deployments.
