# Environment Configuration Plan

## Overview

This document outlines how ezoffer handles configuration across different environments (local, staging, production).

---

## Environments

### 1. Local Development
- **Frontend:** `http://localhost:3000` (webpack dev server)
- **Backend:** `http://localhost:8080`
- **Database:** Local PostgreSQL on `localhost:5432`
- **Auth:** Google OAuth with localhost redirect URIs
- **Secrets:** Stored in gitignored `config.local.yaml`

### 2. Staging
- **Frontend:** Chrome extension loaded from `dist/` folder
- **Backend:** `https://staging-api.example.com` (GCP Cloud Run)
- **Database:** Cloud SQL PostgreSQL (staging instance)
- **Auth:** Google OAuth with staging redirect URIs
- **Secrets:** GCP Secret Manager

### 3. Production
- **Frontend:** Chrome extension from Web Store
- **Backend:** `https://api.example.com` (GCP Cloud Run)
- **Database:** Cloud SQL PostgreSQL (production instance)
- **Auth:** Google OAuth with production redirect URIs
- **Secrets:** GCP Secret Manager

---

## Configuration System

### Backend Configuration (Go)

**Files:**
- `backend/config/config.yaml` - Base configuration (committed to git)
- `backend/config/config.local.yaml` - Local overrides (gitignored)
- `backend/config/config.example.yaml` - Example for new developers

**Structure:**

```yaml
# config.yaml (base)
server:
  port: 8080
  host: "0.0.0.0"
  read_timeout: 10s
  write_timeout: 10s
  shutdown_timeout: 30s

database:
  driver: "postgres"
  host: "${POSTGRES_HOST:localhost}"
  port: ${POSTGRES_PORT:5432}
  database: "${POSTGRES_DB:ezoffer}"
  user: "${POSTGRES_USER:postgres}"
  password: "${POSTGRES_PASSWORD}"
  ssl_mode: "${POSTGRES_SSL_MODE:disable}"
  max_open_conns: 25
  max_idle_conns: 5
  conn_max_lifetime: 5m

auth:
  google_client_id: "${GOOGLE_CLIENT_ID}"
  google_client_secret: "${GOOGLE_CLIENT_SECRET}"
  session_duration: 168h  # 7 days
  session_secret: "${SESSION_SECRET}"

cors:
  allowed_origins:
    - "http://localhost:3000"
    - "chrome-extension://${CHROME_EXTENSION_ID}"
  allowed_methods:
    - GET
    - POST
    - PATCH
    - DELETE
    - OPTIONS
  allowed_headers:
    - Content-Type
    - Authorization
  max_age: 86400

logging:
  level: "${LOG_LEVEL:info}"
  format: "${LOG_FORMAT:json}"
  output: "${LOG_OUTPUT:stdout}"

rate_limiting:
  enabled: true
  default_rpm: 100
  autofill_rpm: 20
  auth_rpm: 10
```

**Environment Variable Substitution:**
- Format: `${VAR_NAME:default_value}`
- If `VAR_NAME` is set, use its value
- Otherwise, use `default_value`
- If no default and var missing, config load fails

**Local Overrides (config.local.yaml):**
```yaml
database:
  password: "my_local_password"

logging:
  level: "debug"
  format: "text"
```

### Frontend Configuration (Chrome Extension)

**Webpack Environment Variables:**

Build-time configuration injected via `webpack.DefinePlugin`:

```javascript
// webpack.config.js
const webpack = require('webpack');

module.exports = (env) => ({
  plugins: [
    new webpack.DefinePlugin({
      'process.env.API_URL': JSON.stringify(
        env.production ? 'https://api.example.com' :
        env.staging ? 'https://staging-api.example.com' :
        'http://localhost:8080'
      ),
      'process.env.ENVIRONMENT': JSON.stringify(
        env.production ? 'production' :
        env.staging ? 'staging' :
        'development'
      ),
      'process.env.GOOGLE_CLIENT_ID': JSON.stringify(
        process.env.GOOGLE_CLIENT_ID || ''
      )
    })
  ]
});
```

**Build Commands:**
```bash
# Local development
npm run build:dev

# Staging
npm run build:staging

# Production
npm run build:prod
```

**Runtime Configuration:**

Store non-sensitive config in `manifest.json`:

```json
{
  "name": "EZOffer",
  "version": "1.0.0",
  "permissions": [
    "identity",
    "storage",
    "activeTab"
  ],
  "oauth2": {
    "client_id": "YOUR_GOOGLE_CLIENT_ID.apps.googleusercontent.com",
    "scopes": ["email", "profile"]
  }
}
```

---

## Secrets Management

### Local Development

**Backend:**
- Create `backend/config/config.local.yaml`
- Set environment variables in `.env` file (gitignored)
- Use `direnv` or `dotenv` to load `.env`

**Frontend:**
- Create `.env` file in `frontend/` (gitignored)
- Load with `dotenv-webpack` plugin

### Staging & Production (GCP)

**GCP Secret Manager:**

1. Create secrets:
```bash
# Database password
echo -n "super_secret_password" | gcloud secrets create postgres-password \
  --data-file=- \
  --replication-policy="automatic"

# Google OAuth credentials
echo -n "your_client_secret" | gcloud secrets create google-client-secret \
  --data-file=- \
  --replication-policy="automatic"

# Session secret
echo -n "$(openssl rand -base64 32)" | gcloud secrets create session-secret \
  --data-file=- \
  --replication-policy="automatic"
```

2. Grant access to Cloud Run service account:
```bash
gcloud secrets add-iam-policy-binding postgres-password \
  --member="serviceAccount:ezoffer-backend@PROJECT_ID.iam.gserviceaccount.com" \
  --role="roles/secretmanager.secretAccessor"
```

3. Reference in Cloud Run:
```yaml
# cloud-run-staging.yaml
apiVersion: serving.knative.dev/v1
kind: Service
metadata:
  name: ezoffer-backend-staging
spec:
  template:
    metadata:
      annotations:
        run.googleapis.com/secrets: |
          POSTGRES_PASSWORD=postgres-password:latest
          GOOGLE_CLIENT_SECRET=google-client-secret:latest
          SESSION_SECRET=session-secret:latest
    spec:
      containers:
      - image: gcr.io/PROJECT_ID/ezoffer-backend:staging
        env:
        - name: POSTGRES_HOST
          value: "/cloudsql/PROJECT_ID:REGION:ezoffer-staging"
        - name: POSTGRES_DB
          value: "ezoffer_staging"
        - name: LOG_LEVEL
          value: "debug"
```

---

## Database Connection

### Local Development

**Connection String:**
```
postgres://postgres:password@localhost:5432/ezoffer?sslmode=disable
```

**Environment Variables:**
```bash
POSTGRES_HOST=localhost
POSTGRES_PORT=5432
POSTGRES_DB=ezoffer
POSTGRES_USER=postgres
POSTGRES_PASSWORD=your_password
POSTGRES_SSL_MODE=disable
```

### Staging & Production (Cloud SQL)

**Connection via Unix Socket:**
```
postgres://ezoffer_user:password@/ezoffer?host=/cloudsql/PROJECT_ID:REGION:INSTANCE
```

**Environment Variables:**
```bash
POSTGRES_HOST=/cloudsql/project-id:us-central1:ezoffer-prod
POSTGRES_DB=ezoffer
POSTGRES_USER=ezoffer_user
POSTGRES_PASSWORD=<from-secret-manager>
POSTGRES_SSL_MODE=disable  # Not needed with Unix socket
```

**Cloud Run Configuration:**
```yaml
spec:
  template:
    metadata:
      annotations:
        run.googleapis.com/cloudsql-instances: "PROJECT_ID:REGION:INSTANCE"
```

---

## Configuration Loading Order

### Backend (Go)

1. Load base `config.yaml`
2. Load environment-specific overlay (if exists):
   - `config.local.yaml` (local)
   - `config.staging.yaml` (staging)
   - `config.production.yaml` (production)
3. Substitute environment variables
4. Validate required fields
5. Return merged config

**Example Code:**
```go
// internal/config/config.go
func Load() (*Config, error) {
    cfg := &Config{}
    
    // Load base config
    if err := loadYAML("config/config.yaml", cfg); err != nil {
        return nil, err
    }
    
    // Load environment-specific overlay
    env := os.Getenv("APP_ENV")
    if env == "" {
        env = "local"
    }
    overlayPath := fmt.Sprintf("config/config.%s.yaml", env)
    if fileExists(overlayPath) {
        if err := loadYAML(overlayPath, cfg); err != nil {
            return nil, err
        }
    }
    
    // Substitute environment variables
    if err := substituteEnvVars(cfg); err != nil {
        return nil, err
    }
    
    // Validate
    if err := cfg.Validate(); err != nil {
        return nil, err
    }
    
    return cfg, nil
}
```

---

## Best Practices

1. **Never commit secrets to git**
   - Use `.gitignore` for `*.local.yaml`, `.env`
   - Provide `.example` files for developers

2. **Use environment variables for deployment-specific values**
   - Database connection strings
   - API endpoints
   - Feature flags

3. **Use config files for application defaults**
   - Timeouts
   - Rate limits
   - Non-sensitive defaults

4. **Validate configuration on startup**
   - Fail fast if required config missing
   - Log configuration (redact secrets)

5. **Use GCP Secret Manager in cloud**
   - Automatic rotation support
   - Audit logging
   - IAM-based access control

6. **Version control config structure, not values**
   - Commit `config.yaml` (structure + defaults)
   - Commit `config.example.yaml` (example values)
   - Don't commit `config.local.yaml` (actual values)

---

## Migration Checklist

When moving from local → staging → production:

- [ ] Create GCP Secret Manager secrets
- [ ] Grant service account access to secrets
- [ ] Update Cloud SQL connection string
- [ ] Update CORS allowed origins (extension ID)
- [ ] Update Google OAuth redirect URIs
- [ ] Set appropriate log level (info/warn for prod)
- [ ] Enable rate limiting
- [ ] Configure Cloud SQL backups
- [ ] Set up monitoring/alerting
- [ ] Update DNS records for API domain
- [ ] Configure SSL/TLS certificates
- [ ] Test all API endpoints in new environment
