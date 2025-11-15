# GCP Configuration & Deployment Design

## Overview

This document defines the Google Cloud Platform (GCP) architecture, deployment strategy, and configuration for ezoffer.

---

## GCP Project Structure

### Projects
- **ezoffer-dev** - Development/testing (optional)
- **ezoffer-staging** - Staging environment
- **ezoffer-prod** - Production environment

### Resource Naming Convention
```
<service>-<environment>-<identifier>
```

Examples:
- `ezoffer-backend-prod`
- `ezoffer-db-staging`
- `ezoffer-storage-prod`

---

## Architecture

### High-Level Components

```
┌─────────────────────────────────────────────────────────────┐
│                    Chrome Extension                          │
│  (sidebar.js, content.js, background.js)                    │
└──────────────────┬──────────────────────────────────────────┘
                   │ HTTPS
                   ▼
┌─────────────────────────────────────────────────────────────┐
│              Cloud Load Balancer (HTTPS)                     │
│              + Cloud Armor (DDoS protection)                 │
└──────────────────┬──────────────────────────────────────────┘
                   │
                   ▼
┌─────────────────────────────────────────────────────────────┐
│                   Cloud Run Service                          │
│              (Go backend, stateless)                         │
│                                                              │
│  ┌──────────────┐  ┌──────────────┐  ┌─────────────┐       │
│  │   Handlers   │  │  Auth Layer  │  │  DB Client  │       │
│  └──────────────┘  └──────────────┘  └─────────────┘       │
└──────────┬───────────────────────────────────┬──────────────┘
           │                                   │
           │ Unix Socket                       │ HTTPS
           ▼                                   ▼
┌──────────────────────┐          ┌──────────────────────┐
│   Cloud SQL          │          │  Secret Manager      │
│   (PostgreSQL 15)    │          │  (Secrets & Keys)    │
└──────────────────────┘          └──────────────────────┘
           │
           │ Backups
           ▼
┌──────────────────────┐          ┌──────────────────────┐
│  Cloud Storage       │          │  Cloud Logging       │
│  (DB Backups +       │          │  + Monitoring        │
│   Resume Files)      │          │  + Error Reporting   │
└──────────────────────┘          └──────────────────────┘
```

---

## Services Configuration

### 1. Cloud Run (Backend Service)

**Configuration:**
```yaml
# cloud-run-prod.yaml
apiVersion: serving.knative.dev/v1
kind: Service
metadata:
  name: ezoffer-backend-prod
  labels:
    app: ezoffer
    environment: production
spec:
  template:
    metadata:
      annotations:
        # Cloud SQL connection
        run.googleapis.com/cloudsql-instances: "ezoffer-prod:us-central1:ezoffer-db-prod"
        # Auto-scaling
        autoscaling.knative.dev/minScale: "1"
        autoscaling.knative.dev/maxScale: "10"
        # Secrets
        run.googleapis.com/secrets: |
          POSTGRES_PASSWORD=postgres-password-prod:latest
          GOOGLE_CLIENT_SECRET=google-client-secret-prod:latest
          SESSION_SECRET=session-secret-prod:latest
    spec:
      serviceAccountName: ezoffer-backend-sa@ezoffer-prod.iam.gserviceaccount.com
      containers:
      - name: backend
        image: gcr.io/ezoffer-prod/ezoffer-backend:latest
        ports:
        - name: http1
          containerPort: 8080
        env:
        - name: APP_ENV
          value: "production"
        - name: POSTGRES_HOST
          value: "/cloudsql/ezoffer-prod:us-central1:ezoffer-db-prod"
        - name: POSTGRES_DB
          value: "ezoffer"
        - name: POSTGRES_USER
          value: "ezoffer_user"
        - name: POSTGRES_SSL_MODE
          value: "disable"
        - name: LOG_LEVEL
          value: "info"
        - name: LOG_FORMAT
          value: "json"
        resources:
          limits:
            cpu: "1000m"
            memory: "512Mi"
          requests:
            cpu: "200m"
            memory: "256Mi"
        livenessProbe:
          httpGet:
            path: /health
            port: 8080
          initialDelaySeconds: 10
          periodSeconds: 10
        readinessProbe:
          httpGet:
            path: /ready
            port: 8080
          initialDelaySeconds: 5
          periodSeconds: 5
```

**Deployment Commands:**
```bash
# Build and push image
gcloud builds submit --tag gcr.io/ezoffer-prod/ezoffer-backend:latest

# Deploy to Cloud Run
gcloud run services replace cloud-run-prod.yaml --region=us-central1

# Or use gcloud command directly
gcloud run deploy ezoffer-backend-prod \
  --image gcr.io/ezoffer-prod/ezoffer-backend:latest \
  --platform managed \
  --region us-central1 \
  --allow-unauthenticated \
  --service-account ezoffer-backend-sa@ezoffer-prod.iam.gserviceaccount.com \
  --add-cloudsql-instances ezoffer-prod:us-central1:ezoffer-db-prod \
  --set-env-vars APP_ENV=production,LOG_LEVEL=info \
  --set-secrets POSTGRES_PASSWORD=postgres-password-prod:latest \
  --min-instances 1 \
  --max-instances 10 \
  --memory 512Mi \
  --cpu 1
```

### 2. Cloud SQL (PostgreSQL)

**Instance Configuration:**
```bash
# Create Cloud SQL instance
gcloud sql instances create ezoffer-db-prod \
  --database-version=POSTGRES_15 \
  --tier=db-f1-micro \
  --region=us-central1 \
  --root-password="$(gcloud secrets versions access latest --secret=postgres-root-password-prod)" \
  --backup-start-time=02:00 \
  --enable-bin-log \
  --retained-backups-count=7 \
  --retained-transaction-log-days=7 \
  --availability-type=regional \
  --network=default
```

**Database & User Setup:**
```bash
# Create database
gcloud sql databases create ezoffer --instance=ezoffer-db-prod

# Create application user
gcloud sql users create ezoffer_user \
  --instance=ezoffer-db-prod \
  --password="$(gcloud secrets versions access latest --secret=postgres-password-prod)"
```

**Connection:**
- **From Cloud Run:** Unix socket via `/cloudsql/PROJECT:REGION:INSTANCE`
- **From local (for migrations):** Cloud SQL Proxy

```bash
# Download Cloud SQL Proxy
curl -o cloud-sql-proxy https://dl.google.com/cloudsql/cloud_sql_proxy.darwin.amd64
chmod +x cloud-sql-proxy

# Run proxy
./cloud-sql-proxy ezoffer-prod:us-central1:ezoffer-db-prod
```

**Backup Strategy:**
- Automatic daily backups at 2:00 AM UTC
- 7-day retention for automated backups
- On-demand backups before major migrations
- Point-in-time recovery enabled (7 days)

### 3. Cloud Storage (Resumes & Backups)

**Buckets:**
```bash
# Create bucket for resumes
gsutil mb -p ezoffer-prod -c STANDARD -l us-central1 gs://ezoffer-resumes-prod

# Set lifecycle policy (delete after 1 year if user inactive)
gsutil lifecycle set storage-lifecycle.json gs://ezoffer-resumes-prod

# Create bucket for DB backups
gsutil mb -p ezoffer-prod -c NEARLINE -l us-central1 gs://ezoffer-db-backups-prod
```

**storage-lifecycle.json:**
```json
{
  "lifecycle": {
    "rule": [
      {
        "action": {"type": "SetStorageClass", "storageClass": "NEARLINE"},
        "condition": {"age": 90}
      },
      {
        "action": {"type": "SetStorageClass", "storageClass": "COLDLINE"},
        "condition": {"age": 365}
      }
    ]
  }
}
```

**IAM Permissions:**
```bash
# Backend service account can read/write resumes
gsutil iam ch serviceAccount:ezoffer-backend-sa@ezoffer-prod.iam.gserviceaccount.com:objectAdmin \
  gs://ezoffer-resumes-prod
```

### 4. Secret Manager

**Secrets to Store:**
- `postgres-password-prod` - PostgreSQL user password
- `postgres-root-password-prod` - PostgreSQL root password
- `google-client-secret-prod` - Google OAuth client secret
- `session-secret-prod` - Session signing secret
- `jwt-secret-prod` - JWT signing key (future)

**Create Secrets:**
```bash
# PostgreSQL password
echo -n "$(openssl rand -base64 32)" | gcloud secrets create postgres-password-prod \
  --project=ezoffer-prod \
  --replication-policy="automatic" \
  --data-file=-

# Google OAuth client secret
echo -n "YOUR_GOOGLE_CLIENT_SECRET" | gcloud secrets create google-client-secret-prod \
  --project=ezoffer-prod \
  --replication-policy="automatic" \
  --data-file=-

# Session secret
echo -n "$(openssl rand -base64 64)" | gcloud secrets create session-secret-prod \
  --project=ezoffer-prod \
  --replication-policy="automatic" \
  --data-file=-
```

**Grant Access:**
```bash
# Backend service account can access secrets
gcloud secrets add-iam-policy-binding postgres-password-prod \
  --member="serviceAccount:ezoffer-backend-sa@ezoffer-prod.iam.gserviceaccount.com" \
  --role="roles/secretmanager.secretAccessor"

gcloud secrets add-iam-policy-binding google-client-secret-prod \
  --member="serviceAccount:ezoffer-backend-sa@ezoffer-prod.iam.gserviceaccount.com" \
  --role="roles/secretmanager.secretAccessor"

gcloud secrets add-iam-policy-binding session-secret-prod \
  --member="serviceAccount:ezoffer-backend-sa@ezoffer-prod.iam.gserviceaccount.com" \
  --role="roles/secretmanager.secretAccessor"
```

### 5. Cloud Load Balancer + HTTPS

**Setup:**
```bash
# Reserve static IP
gcloud compute addresses create ezoffer-api-prod-ip \
  --global \
  --ip-version IPV4

# Get IP address
gcloud compute addresses describe ezoffer-api-prod-ip --global

# Create NEG (Network Endpoint Group) for Cloud Run
gcloud compute network-endpoint-groups create ezoffer-backend-neg \
  --region=us-central1 \
  --network-endpoint-type=serverless \
  --cloud-run-service=ezoffer-backend-prod

# Create backend service
gcloud compute backend-services create ezoffer-backend-bs \
  --global \
  --load-balancing-scheme=EXTERNAL_MANAGED

# Add backend
gcloud compute backend-services add-backend ezoffer-backend-bs \
  --global \
  --network-endpoint-group=ezoffer-backend-neg \
  --network-endpoint-group-region=us-central1

# Create URL map
gcloud compute url-maps create ezoffer-api-lb \
  --default-service=ezoffer-backend-bs

# Create managed SSL certificate
gcloud compute ssl-certificates create ezoffer-api-cert \
  --domains=api.example.com \
  --global

# Create HTTPS proxy
gcloud compute target-https-proxies create ezoffer-https-proxy \
  --ssl-certificates=ezoffer-api-cert \
  --url-map=ezoffer-api-lb

# Create forwarding rule
gcloud compute forwarding-rules create ezoffer-https-rule \
  --address=ezoffer-api-prod-ip \
  --global \
  --target-https-proxy=ezoffer-https-proxy \
  --ports=443
```

**DNS Configuration:**
```
# Add A record to your DNS
api.example.com.  300  IN  A  <STATIC_IP_ADDRESS>
```

### 6. Cloud Armor (DDoS Protection)

**Create Security Policy:**
```bash
# Create policy
gcloud compute security-policies create ezoffer-security-policy \
  --description "DDoS and rate limiting for ezoffer API"

# Add rate limiting rule
gcloud compute security-policies rules create 1000 \
  --security-policy ezoffer-security-policy \
  --expression "true" \
  --action "rate-based-ban" \
  --rate-limit-threshold-count 100 \
  --rate-limit-threshold-interval-sec 60 \
  --ban-duration-sec 600 \
  --conform-action allow \
  --exceed-action deny-429 \
  --enforce-on-key IP

# Apply to backend service
gcloud compute backend-services update ezoffer-backend-bs \
  --security-policy ezoffer-security-policy \
  --global
```

---

## IAM & Service Accounts

### Service Accounts

**Backend Service Account:**
```bash
gcloud iam service-accounts create ezoffer-backend-sa \
  --display-name "EZOffer Backend Service Account" \
  --project ezoffer-prod
```

**Roles:**
- `roles/cloudsql.client` - Connect to Cloud SQL
- `roles/secretmanager.secretAccessor` - Read secrets
- `roles/storage.objectAdmin` - Read/write Cloud Storage (resumes bucket)
- `roles/logging.logWriter` - Write logs
- `roles/cloudtrace.agent` - Send traces
- `roles/monitoring.metricWriter` - Write metrics

```bash
gcloud projects add-iam-policy-binding ezoffer-prod \
  --member="serviceAccount:ezoffer-backend-sa@ezoffer-prod.iam.gserviceaccount.com" \
  --role="roles/cloudsql.client"

gcloud projects add-iam-policy-binding ezoffer-prod \
  --member="serviceAccount:ezoffer-backend-sa@ezoffer-prod.iam.gserviceaccount.com" \
  --role="roles/logging.logWriter"
```

---

## Monitoring & Logging

### Cloud Logging

**Log Query Examples:**
```
# All backend errors
resource.type="cloud_run_revision"
resource.labels.service_name="ezoffer-backend-prod"
severity>=ERROR

# API latency > 1s
resource.type="cloud_run_revision"
resource.labels.service_name="ezoffer-backend-prod"
httpRequest.latency>"1s"

# Autofill requests
resource.type="cloud_run_revision"
jsonPayload.endpoint="/api/v1/autofill"
```

### Cloud Monitoring

**Uptime Checks:**
```bash
gcloud monitoring uptime create https-uptime-check \
  --display-name="EZOffer API Health Check" \
  --resource-type=url \
  --http-check-path=/health \
  --port=443 \
  --check-interval=60s \
  --timeout=10s
```

**Alerting Policies:**
- API error rate > 5%
- API latency p95 > 2s
- Cloud Run instance count > 8
- Cloud SQL connections > 80% of max
- Cloud SQL CPU > 80%

### Error Reporting

Automatically enabled for Cloud Run. Backend should log errors in structured JSON:

```json
{
  "severity": "ERROR",
  "message": "Failed to fetch user data",
  "error": "sql: no rows in result set",
  "user_id": "usr_12345",
  "endpoint": "/api/v1/home",
  "trace": "projects/ezoffer-prod/traces/abc123"
}
```

---

## CI/CD Pipeline

### GitHub Actions Workflow

**.github/workflows/deploy-backend.yml:**
```yaml
name: Deploy Backend

on:
  push:
    branches:
      - main
    paths:
      - 'backend/**'

env:
  PROJECT_ID: ezoffer-prod
  SERVICE_NAME: ezoffer-backend-prod
  REGION: us-central1

jobs:
  deploy:
    runs-on: ubuntu-latest
    
    steps:
    - uses: actions/checkout@v3
    
    - name: Authenticate to Google Cloud
      uses: google-github-actions/auth@v1
      with:
        credentials_json: ${{ secrets.GCP_SA_KEY }}
    
    - name: Set up Cloud SDK
      uses: google-github-actions/setup-gcloud@v1
    
    - name: Build and push image
      run: |
        cd backend
        gcloud builds submit --tag gcr.io/$PROJECT_ID/$SERVICE_NAME:$GITHUB_SHA
        gcloud builds submit --tag gcr.io/$PROJECT_ID/$SERVICE_NAME:latest
    
    - name: Deploy to Cloud Run
      run: |
        gcloud run deploy $SERVICE_NAME \
          --image gcr.io/$PROJECT_ID/$SERVICE_NAME:$GITHUB_SHA \
          --region $REGION \
          --platform managed
```

---

## Cost Estimation

### Monthly Costs (Production - Moderate Usage)

| Service | Spec | Est. Cost |
|---------|------|-----------|
| Cloud Run | 1-10 instances, 512MB, 1 vCPU | $20-50 |
| Cloud SQL | db-f1-micro (0.6GB RAM) | $7-15 |
| Cloud Storage | 10GB resumes + backups | $1-3 |
| Load Balancer | HTTPS forwarding rules | $18 |
| Secret Manager | 5 secrets, 1000 accesses/mo | $0.30 |
| Cloud Logging | 10GB/month | $5 |
| Cloud Monitoring | Basic metrics | Free |
| **Total** | | **~$50-90/month** |

### Cost Optimization

- Use Cloud Run min instances = 0 for staging
- Use Cloud SQL automated backups (free for first 7 days retention)
- Enable Cloud CDN for static assets (future)
- Use committed use discounts for predictable load

---

## Security Best Practices

1. **Network Security**
   - Cloud Run: `--no-allow-unauthenticated` + IAM invoker role
   - Cloud SQL: Private IP only, no public IP
   - VPC Service Controls for sensitive data

2. **Secrets Management**
   - Never commit secrets to git
   - Use Secret Manager for all credentials
   - Rotate secrets quarterly
   - Use least-privilege service accounts

3. **Data Protection**
   - Enable Cloud SQL encryption at rest (default)
   - Enable Cloud Storage encryption (default)
   - Use HTTPS only (no HTTP)
   - Implement proper CORS headers

4. **Audit Logging**
   - Enable Admin Activity logs (free)
   - Enable Data Access logs for Cloud SQL
   - Monitor IAM policy changes
   - Set up log sinks to Cloud Storage for long-term retention

---

## Disaster Recovery

### RTO/RPO Targets
- **RTO (Recovery Time Objective):** 1 hour
- **RPO (Recovery Point Objective):** 5 minutes

### Backup Strategy

**Database:**
- Automated daily backups (retained 7 days)
- Point-in-time recovery (7 days)
- Manual backup before major migrations
- Export to Cloud Storage monthly

**Application:**
- Source code in GitHub (primary backup)
- Container images in Container Registry (retained 30 days)
- Infrastructure as Code (Terraform/gcloud scripts in git)

### Recovery Procedures

**Database Failure:**
```bash
# Restore from latest backup
gcloud sql backups restore <BACKUP_ID> \
  --backup-instance=ezoffer-db-prod

# Or create new instance from backup
gcloud sql instances clone ezoffer-db-prod ezoffer-db-prod-restored \
  --backup-id=<BACKUP_ID>
```

**Application Failure:**
```bash
# Rollback to previous revision
gcloud run services update-traffic ezoffer-backend-prod \
  --to-revisions=ezoffer-backend-prod-00042-xyz=100
```

---

## Deployment Checklist

- [ ] Create GCP project
- [ ] Enable required APIs (Cloud Run, Cloud SQL, Secret Manager, etc.)
- [ ] Create service account with appropriate roles
- [ ] Create Cloud SQL instance
- [ ] Create database and user
- [ ] Create Secret Manager secrets
- [ ] Grant service account access to secrets
- [ ] Build and push Docker image
- [ ] Deploy to Cloud Run
- [ ] Set up Load Balancer + SSL certificate
- [ ] Configure DNS records
- [ ] Set up Cloud Armor security policy
- [ ] Configure monitoring and alerting
- [ ] Test all API endpoints
- [ ] Run database migrations
- [ ] Update Chrome extension with production API URL
- [ ] Configure Google OAuth redirect URIs
