# EZOffer Backend Configuration

## Overview

This directory contains configuration files for the ezoffer backend service.

---

## Configuration Files

### `config.yaml` (Base Configuration)

The base configuration file that defines default values for all environments. This file is committed to git.

**Location:** `backend/config/config.yaml`

### `config.local.yaml` (Local Overrides)

Environment-specific overrides for local development. This file is **gitignored** and should not be committed.

**Location:** `backend/config/config.local.yaml`

Create this file by copying `config.example.yaml`:
```bash
cp config/config.example.yaml config/config.local.yaml
```

### `config.example.yaml` (Example Template)

An example configuration file for new developers. Shows what values need to be set in `config.local.yaml`.

**Location:** `backend/config/config.example.yaml`

---

## Configuration Structure

```yaml
server:
  port: 8080                    # HTTP server port
  host: "0.0.0.0"              # Bind address
  read_timeout: 10s            # Request read timeout
  write_timeout: 10s           # Response write timeout
  shutdown_timeout: 30s        # Graceful shutdown timeout

database:
  driver: "postgres"           # Database driver (postgres/mysql)
  host: "${POSTGRES_HOST:localhost}"
  port: ${POSTGRES_PORT:5432}
  database: "${POSTGRES_DB:ezoffer}"
  user: "${POSTGRES_USER:postgres}"
  password: "${POSTGRES_PASSWORD}"
  ssl_mode: "${POSTGRES_SSL_MODE:disable}"
  max_open_conns: 25          # Maximum open connections
  max_idle_conns: 5           # Maximum idle connections
  conn_max_lifetime: 5m       # Connection max lifetime

auth:
  google_client_id: "${GOOGLE_CLIENT_ID}"
  google_client_secret: "${GOOGLE_CLIENT_SECRET}"
  session_duration: 168h      # Session duration (7 days)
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
  level: "${LOG_LEVEL:info}"     # debug, info, warn, error
  format: "${LOG_FORMAT:json}"   # json, text
  output: "${LOG_OUTPUT:stdout}" # stdout, stderr, file path

rate_limiting:
  enabled: true
  default_rpm: 100              # Requests per minute (default)
  autofill_rpm: 20              # Requests per minute (autofill)
  auth_rpm: 10                  # Requests per minute (auth endpoints)
```

---

## Environment Variable Substitution

Configuration values support environment variable substitution using the format:

```yaml
field: "${ENV_VAR_NAME:default_value}"
```

**Rules:**
- If `ENV_VAR_NAME` is set, its value is used
- If `ENV_VAR_NAME` is not set, `default_value` is used
- If no default is provided and the variable is missing, config loading fails

**Examples:**
```yaml
# With default
database:
  host: "${POSTGRES_HOST:localhost}"  # Uses localhost if POSTGRES_HOST not set

# Without default (required)
auth:
  google_client_secret: "${GOOGLE_CLIENT_SECRET}"  # Must be set via env var
```

---

## Loading Order

The configuration system loads files in this order:

1. **Base config:** `config/config.yaml`
2. **Environment overlay:** `config/config.<ENV>.yaml` (if exists)
   - `config.local.yaml` if `APP_ENV=local` or not set
   - `config.staging.yaml` if `APP_ENV=staging`
   - `config.production.yaml` if `APP_ENV=production`
3. **Environment variable substitution**
4. **Validation**

Later values override earlier ones (merge strategy).

---

## Usage

### In Go Code

```go
import "ezoffer/internal/config"

func main() {
    // Load configuration
    cfg, err := config.Load()
    if err != nil {
        log.Fatalf("Failed to load config: %v", err)
    }
    
    // Access configuration values
    port := cfg.Server.Port
    dbHost := cfg.Database.Host
    logLevel := cfg.Logging.Level
    
    // Build database connection string
    connStr := cfg.Database.ConnectionString()
}
```

### Environment Variables

Set environment variables in your shell or `.env` file:

```bash
# .env (for local development)
POSTGRES_HOST=localhost
POSTGRES_PORT=5432
POSTGRES_DB=ezoffer
POSTGRES_USER=postgres
POSTGRES_PASSWORD=my_secure_password
POSTGRES_SSL_MODE=disable

GOOGLE_CLIENT_ID=your_client_id.apps.googleusercontent.com
GOOGLE_CLIENT_SECRET=your_client_secret
SESSION_SECRET=your_random_secret_key

LOG_LEVEL=debug
LOG_FORMAT=text

CHROME_EXTENSION_ID=your_extension_id_here
```

Load with `direnv` or `dotenv`:
```bash
# Using direnv
direnv allow

# Or source manually
export $(cat .env | xargs)

# Or use a Go package like godotenv
```

---

## Database Connection String

The configuration system can build PostgreSQL connection strings automatically:

```go
// Builds: postgres://user:password@host:port/database?sslmode=disable
connStr := cfg.Database.ConnectionString()
```

**Format:**
```
postgres://<user>:<password>@<host>:<port>/<database>?sslmode=<ssl_mode>
```

**For Cloud SQL (Unix Socket):**
```yaml
database:
  host: "/cloudsql/project-id:region:instance-name"
  port: 5432
  ssl_mode: "disable"
```

Produces:
```
postgres://user:password@/database?host=/cloudsql/project-id:region:instance-name
```

---

## Security Best Practices

1. **Never commit secrets**
   - Add `config.local.yaml` to `.gitignore`
   - Add `.env` to `.gitignore`
   - Use `config.example.yaml` to document required values

2. **Use environment variables for sensitive data**
   - Database passwords
   - API keys
   - OAuth secrets
   - Session secrets

3. **Use Secret Manager in production**
   - GCP Secret Manager for cloud deployments
   - Mount secrets as environment variables in Cloud Run

4. **Validate configuration on startup**
   - Fail fast if required fields are missing
   - Log configuration (redact secrets)

5. **Use strong random secrets**
   ```bash
   # Generate session secret
   openssl rand -base64 64
   
   # Generate JWT secret
   openssl rand -base64 32
   ```

---

## Local Development Setup

1. **Copy example config:**
   ```bash
   cd backend/config
   cp config.example.yaml config.local.yaml
   ```

2. **Edit `config.local.yaml`:**
   ```yaml
   database:
     password: "your_local_postgres_password"
   
   auth:
     google_client_id: "your_dev_client_id.apps.googleusercontent.com"
     google_client_secret: "your_dev_client_secret"
     session_secret: "your_random_secret"
   
   logging:
     level: "debug"
     format: "text"
   
   cors:
     allowed_origins:
       - "http://localhost:3000"
       - "chrome-extension://your_dev_extension_id"
   ```

3. **Run the server:**
   ```bash
   cd backend
   go run cmd/server/main.go
   ```

---

## Production Deployment

1. **Set environment variables in Cloud Run:**
   ```bash
   gcloud run deploy ezoffer-backend-prod \
     --set-env-vars APP_ENV=production,LOG_LEVEL=info,LOG_FORMAT=json \
     --set-secrets POSTGRES_PASSWORD=postgres-password-prod:latest,GOOGLE_CLIENT_SECRET=google-client-secret-prod:latest
   ```

2. **Or use YAML config:**
   ```yaml
   # cloud-run-prod.yaml
   spec:
     template:
       spec:
         containers:
         - env:
           - name: APP_ENV
             value: "production"
           - name: POSTGRES_HOST
             value: "/cloudsql/project-id:region:instance"
   ```

3. **Secrets are injected from Secret Manager:**
   ```yaml
   metadata:
     annotations:
       run.googleapis.com/secrets: |
         POSTGRES_PASSWORD=postgres-password-prod:latest
         GOOGLE_CLIENT_SECRET=google-client-secret-prod:latest
         SESSION_SECRET=session-secret-prod:latest
   ```

---

## Troubleshooting

### Config fails to load

**Error:** `missing required field: database.password`

**Solution:** Set `POSTGRES_PASSWORD` environment variable or add to `config.local.yaml`

### Environment variable not substituted

**Error:** Config shows `${POSTGRES_HOST:localhost}` instead of actual value

**Solution:** Ensure environment variable substitution is implemented in config loader

### CORS errors in browser

**Error:** `Access-Control-Allow-Origin` mismatch

**Solution:** Add your Chrome extension ID to `cors.allowed_origins` in config

### Database connection fails

**Error:** `pq: password authentication failed`

**Solution:** 
1. Check `POSTGRES_PASSWORD` is set correctly
2. Verify PostgreSQL user exists
3. Check `pg_hba.conf` allows password auth

---

## Migration from Hardcoded Config

If you're migrating from hardcoded configuration:

1. **Identify all hardcoded values**
   ```go
   // Old (hardcoded)
   db, err := sql.Open("postgres", "postgres://user:password@localhost/ezoffer")
   
   // New (config-based)
   cfg, _ := config.Load()
   db, err := sql.Open("postgres", cfg.Database.ConnectionString())
   ```

2. **Move to config.yaml**
   ```yaml
   database:
     host: "localhost"
     port: 5432
     database: "ezoffer"
     user: "postgres"
   ```

3. **Extract secrets to env vars**
   ```yaml
   database:
     password: "${POSTGRES_PASSWORD}"
   ```

4. **Update initialization code**
   ```go
   func main() {
       cfg, err := config.Load()
       if err != nil {
           log.Fatal(err)
       }
       
       db := initDB(cfg.Database)
       srv := initServer(cfg, db)
       srv.Run()
   }
   ```

---

## Related Documentation

- [HTTP API Design](/docs/http_api_design.md)
- [Environment Configuration Plan](/docs/environment-config-plan.md)
- [GCP Deployment Design](/docs/gcp_config_design.md)
