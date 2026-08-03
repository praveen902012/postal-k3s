# Email Delivery Guide: smtp.idlistack.com

This guide explains how to use the live Postal deployment on k3s for email delivery through `smtp.idlistack.com`.

## Current Deployment

| Item | Value |
| --- | --- |
| Postal web URL | `https://smtp.idlistack.com/login` |
| SMTP hostname | `smtp.idlistack.com` |
| SMTP ports exposed now | `25`, `587` |
| Kubernetes namespace | `workspace-idlistack` |
| Server IP | `178.236.185.87` |
| Admin credential file | `/opt/managed-email/postal-admin-credentials.txt` on the server |

Validated behavior:

```text
https://smtp.idlistack.com redirects to /login
smtp.idlistack.com:25 and smtp.idlistack.com:587 return Postal ESMTP banners
outbound TCP/25 from the server is open
TLS certificate smtp-idlistack-com-tls is Ready
```

## 1. Retrieve Postal Admin Credentials

Run this from your local machine:

```bash
ssh root@178.236.185.87 'cat /opt/managed-email/postal-admin-credentials.txt'
```

Expected output format:

```text
Postal admin URL: https://smtp.idlistack.com/login
Email: admin@idlistack.com
Password: generated-password
```

Keep this password private. After logging in, rotate it from the Postal UI if other people have terminal access to the server.

## 2. Log In To Postal

1. Open `https://smtp.idlistack.com/login`.
2. Sign in with `admin@idlistack.com` and the generated password.
3. Create an organization if Postal asks for one.
4. Create a mail server inside Postal if no server exists yet.

Use a clear server name such as:

```text
idlistack-production
```

## 3. Add A Sending Domain

Inside Postal:

1. Open the mail server.
2. Go to domains.
3. Add the domain you want to send from.

For example:

```text
idlistack.com
```

Use this domain only if you control its DNS. If you want to send from `app.idlistack.com`, add that exact domain instead.

## 4. Publish DNS Records

Postal will show the exact DNS records required for the domain. Add those records in your DNS provider.

At minimum, configure:

| Record | Purpose |
| --- | --- |
| SPF | Authorizes Postal to send mail for the domain |
| DKIM | Cryptographically signs outbound mail |
| DMARC | Defines domain policy and reporting |
| Return-Path | Handles bounce tracking and alignment |
| Postal verification record | Proves domain ownership |
| Tracking domain, when enabled | Handles open and click tracking |

Typical records look like this, but always use the values shown by Postal:

```text
idlistack.com TXT "v=spf1 mx a ip4:178.236.185.87 ~all"
_dmarc.idlistack.com TXT "v=DMARC1; p=quarantine; rua=mailto:dmarc@idlistack.com"
postal._domainkey.idlistack.com TXT "value-generated-by-postal"
psrp.idlistack.com CNAME smtp.idlistack.com
```

Also configure reverse DNS with your VPS/provider:

```text
178.236.185.87 -> smtp.idlistack.com
```

Without PTR/reverse DNS, many providers will reject or spam-folder your mail even if Postal is working.

## 5. Verify The Domain In Postal

After DNS is published, wait for propagation and click verify in Postal.

You can check DNS from your computer:

```bash
dig TXT idlistack.com
dig TXT _dmarc.idlistack.com
dig TXT postal._domainkey.idlistack.com
dig CNAME psrp.idlistack.com
```

You can also check from the server:

```bash
ssh root@178.236.185.87 'dig TXT idlistack.com; dig TXT _dmarc.idlistack.com'
```

Do not send production email until Postal shows the domain as verified.

## 6. Create SMTP Credentials

Inside Postal:

1. Open the mail server.
2. Go to credentials.
3. Create an SMTP credential.
4. Store the generated username and password in your app secret manager.

Recommended application environment variables:

```bash
SMTP_HOST=smtp.idlistack.com
SMTP_PORT=587
SMTP_USERNAME=postal-generated-username
SMTP_PASSWORD=postal-generated-password
SMTP_FROM=no-reply@idlistack.com
```

For application submission, use port `587`. Port `25` is mainly for server-to-server SMTP delivery and is often blocked by residential networks, office networks, and cloud providers.

## 7. Send A Test Email With swaks

Install `swaks` locally:

```bash
brew install swaks
```

Send a test message:

```bash
swaks \
  --server smtp.idlistack.com \
  --port 587 \
  --auth LOGIN \
  --auth-user "$SMTP_USERNAME" \
  --auth-password "$SMTP_PASSWORD" \
  --from no-reply@idlistack.com \
  --to you@example.com \
  --header "Subject: Postal delivery test" \
  --body "This is a test email from the managed email platform."
```

If the server requires STARTTLS after you enable submission port `587`, use:

```bash
swaks \
  --server smtp.idlistack.com \
  --port 587 \
  --tls \
  --auth LOGIN \
  --auth-user "$SMTP_USERNAME" \
  --auth-password "$SMTP_PASSWORD" \
  --from no-reply@idlistack.com \
  --to you@example.com \
  --header "Subject: Postal STARTTLS test" \
  --body "This is a STARTTLS test email."
```

## 8. Send From Node.js

Install Nodemailer:

```bash
npm install nodemailer
```

Example:

```js
import nodemailer from "nodemailer";

const transporter = nodemailer.createTransport({
  host: process.env.SMTP_HOST,
  port: Number(process.env.SMTP_PORT || 587),
  secure: false,
  auth: {
    user: process.env.SMTP_USERNAME,
    pass: process.env.SMTP_PASSWORD
  }
});

await transporter.sendMail({
  from: process.env.SMTP_FROM,
  to: "you@example.com",
  subject: "Managed email platform test",
  text: "Hello from Postal on k3s."
});
```

Run it with:

```bash
SMTP_HOST=smtp.idlistack.com \
SMTP_PORT=587 \
SMTP_USERNAME='postal-generated-username' \
SMTP_PASSWORD='postal-generated-password' \
SMTP_FROM='no-reply@idlistack.com' \
node send-test.js
```

## 9. Send From Python

Example:

```python
import os
import smtplib
from email.message import EmailMessage

message = EmailMessage()
message["From"] = os.environ["SMTP_FROM"]
message["To"] = "you@example.com"
message["Subject"] = "Managed email platform test"
message.set_content("Hello from Postal on k3s.")

with smtplib.SMTP(os.environ["SMTP_HOST"], int(os.environ.get("SMTP_PORT", "587"))) as smtp:
    smtp.login(os.environ["SMTP_USERNAME"], os.environ["SMTP_PASSWORD"])
    smtp.send_message(message)
```

Run it with:

```bash
SMTP_HOST=smtp.idlistack.com \
SMTP_PORT=587 \
SMTP_USERNAME='postal-generated-username' \
SMTP_PASSWORD='postal-generated-password' \
SMTP_FROM='no-reply@idlistack.com' \
python3 send_test.py
```

## 10. Check Delivery In Postal

After sending a test:

1. Open `https://smtp.idlistack.com/login`.
2. Open the mail server.
3. Check message activity.
4. Review delivery status, bounce status, retry state, and SMTP response.

If a message was accepted by Postal but not delivered, check the delivery log first. Recipient providers often reject new IPs for missing PTR, poor reputation, strict DMARC, or unaligned SPF/DKIM.

## 11. Check Kubernetes Logs

Postal web logs:

```bash
ssh root@178.236.185.87 'export KUBECONFIG=/etc/rancher/k3s/k3s.yaml; kubectl logs -n workspace-idlistack deploy/postal-runtime-postal-runtime-web --tail=100'
```

Postal SMTP logs:

```bash
ssh root@178.236.185.87 'export KUBECONFIG=/etc/rancher/k3s/k3s.yaml; kubectl logs -n workspace-idlistack deploy/postal-runtime-postal-runtime-smtp --tail=100'
```

Postal worker logs:

```bash
ssh root@178.236.185.87 'export KUBECONFIG=/etc/rancher/k3s/k3s.yaml; kubectl logs -n workspace-idlistack deploy/postal-runtime-postal-runtime-worker --tail=100'
```

Runtime resources:

```bash
ssh root@178.236.185.87 'export KUBECONFIG=/etc/rancher/k3s/k3s.yaml; kubectl get pods,svc,ingress,certificate -n workspace-idlistack -o wide'
```

## 12. Common Problems

### SMTP Connection Refused

Check that the SMTP pod is Ready and the LoadBalancer service still exposes `178.236.185.87`.

```bash
ssh root@178.236.185.87 'export KUBECONFIG=/etc/rancher/k3s/k3s.yaml; kubectl get pods,svc -n workspace-idlistack'
```

### Authentication Failed

Create a new SMTP credential in Postal and update your app secrets. Do not use the Postal admin password as the SMTP password unless Postal explicitly generated it as an SMTP credential.

### Domain Not Verified

Confirm the exact DNS records shown in Postal exist publicly:

```bash
dig TXT idlistack.com
dig TXT postal._domainkey.idlistack.com
dig TXT _dmarc.idlistack.com
```

### Mail Accepted But Not Delivered

Check Postal delivery logs. Then verify:

```bash
dig -x 178.236.185.87
dig TXT idlistack.com
dig TXT _dmarc.idlistack.com
```

Make sure reverse DNS returns `smtp.idlistack.com` and SPF/DKIM/DMARC are aligned with the `From` domain.

### DATA Fails With 530 From/Sender Name Is Not Valid

This means SMTP authentication succeeded, but Postal could not authenticate the domain in the message `From:` header.

Check domains known to Postal:

```bash
ssh root@178.236.185.87 'export KUBECONFIG=/etc/rancher/k3s/k3s.yaml; kubectl exec -n workspace-idlistack postal-runtime-postal-runtime-mariadb-0 -- mariadb -uroot -ppostal-root postal -e "SELECT id,name,owner_type,owner_id,verified_at,outgoing,use_for_any FROM domains ORDER BY id;"'
```

If the result is empty, add the sender domain in Postal before sending:

```text
Postal UI -> Tech4Good Community -> Idli-staging -> Domains -> Add Domain
```

For this deployment, add:

```text
idlistack.com
```

Then publish the DNS verification, SPF, DKIM, and return-path records Postal shows. After Postal marks the domain verified, retry the `swaks` command with:

```text
--from 'no-reply@idlistack.com'
```

### Mail Server Creation Fails With 500

Check the Postal web logs:

```bash
ssh root@178.236.185.87 'export KUBECONFIG=/etc/rancher/k3s/k3s.yaml; kubectl logs -n workspace-idlistack deploy/postal-runtime-postal-runtime-web --tail=200'
```

If the log contains:

```text
Access denied for user 'postal'@'%' to database 'postal-server-N'
```

then the MariaDB user does not have access to Postal's per-server message databases. Apply:

```bash
ssh root@178.236.185.87 'export KUBECONFIG=/etc/rancher/k3s/k3s.yaml; kubectl exec -n workspace-idlistack postal-runtime-postal-runtime-mariadb-0 -- mariadb -uroot -ppostal-root -e "GRANT ALL PRIVILEGES ON \`postal-server-%\`.* TO \`postal\`@\`%\`; FLUSH PRIVILEGES; SHOW GRANTS FOR postal;"'
```

After the grant is present, retry mail server creation in the Postal UI.

### Gmail Or Outlook Spam Folder

New sender IPs need warming. Start with low-volume internal messages, keep bounce rates low, and avoid bulk campaigns until reputation is established.

## 13. Production Readiness Checklist

- Postal web login works.
- Postal domain is verified.
- SMTP credentials are created and stored in a secret manager.
- SPF record includes `178.236.185.87` or the Postal-provided include value.
- DKIM record from Postal is published.
- DMARC record is published.
- PTR/reverse DNS for `178.236.185.87` points to `smtp.idlistack.com`.
- Test email succeeds with `swaks`.
- Postal delivery log shows successful delivery.
- Bounce and complaint addresses are monitored.
- Sending limits are configured.
- Customer apps use dedicated SMTP/API credentials, not the admin account.

## 14. Next Platform Improvements

Before exposing this as a managed SES-like product, implement:

- submission port `587` with STARTTLS for app-to-Postal SMTP
- automatic domain DNS instruction generation in the backend API
- SMTP credential creation and rotation through the platform API
- delivery event ingestion from Postal into platform analytics
- bounce and complaint suppression lists
- per-workspace rate limits
- pod restart checksums for ConfigMap and Secret changes
- Secret-backed Postal config rendering instead of credentials in ConfigMaps
