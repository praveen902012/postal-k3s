import fs from "node:fs";
import path from "node:path";

const root = process.cwd();
const required = [
  "README.md",
  "docs/product/Product-Requirements.md",
  "docs/api/API.md",
  "docs/deployment/Deployment-Guides.md",
  "docs/operations/SMTP.md",
  "docs/security/Security.md",
  "docs/runbooks/Runbooks.md",
  "docs/adr/ADR-0001-Managed-Email-Platform-Architecture.md",
  "docs/design/Product-Design-Document.md",
  "docs/design/Software-Design-Document.md",
  "docs/design/Engineering-Documentation.md",
  ...[
    "System-Architecture.md",
    "Logical-Architecture.md",
    "Physical-Architecture.md",
    "Deployment-Architecture.md",
    "Networking.md",
    "DNS-Flow.md",
    "SMTP-Flow.md",
    "Mail-Delivery-Flow.md",
    "Billing-Flow.md",
    "Queue-Flow.md",
    "Worker-Flow.md",
    "Webhook-Flow.md",
    "Backup-Flow.md",
    "Upgrade-Flow.md",
    "Disaster-Recovery-Flow.md",
    "High-Availability-Flow.md",
    "Autoscaling-Flow.md"
  ].map((file) => `docs/architecture/${file}`)
];

const moduleDirs = ["postal", "controller", "backend", "frontend", "workers", "sdk", "terraform", "tests", "examples"];
const moduleDocs = ["README.md", "Architecture.md", "Deployment.md", "Configuration.md", "Troubleshooting.md", "Security.md", "FAQ.md", "Upgrade.md", "API.md", "Monitoring.md", "Backup.md", "Recovery.md", "Scaling.md", "Limitations.md"];
for (const dir of moduleDirs) {
  for (const doc of moduleDocs) required.push(`${dir}/${doc}`);
}

const charts = ["postal", "managed-email", "postgres", "rabbitmq", "redis", "worker", "web", "controller", "monitoring"];
const chartFiles = ["Chart.yaml", "values.yaml", "values-production.yaml", "values-dev.yaml", "templates/_helpers.tpl", "templates/configmap.yaml", "NOTES.txt", "README.md"];
for (const chart of charts) {
  for (const file of chartFiles) required.push(`helm/${chart}/${file}`);
}

const failures = [];
for (const file of required) {
  const absolute = path.join(root, file);
  if (!fs.existsSync(absolute)) {
    failures.push(`${file}: missing`);
    continue;
  }
  const content = fs.readFileSync(absolute, "utf8");
  if (content.trim().length < 80) failures.push(`${file}: too short`);
  if (/TODO|TBD|placeholder/i.test(content)) failures.push(`${file}: contains placeholder language`);
  if (file.startsWith("docs/architecture/") && !content.includes("```mermaid")) {
    failures.push(`${file}: missing Mermaid diagram`);
  }
}

if (failures.length > 0) {
  console.error("Documentation validation failed:");
  for (const failure of failures) console.error(`- ${failure}`);
  process.exit(1);
}

console.log(`Documentation validation passed for ${required.length} required files.`);
