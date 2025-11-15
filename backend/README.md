# EZOffer Backend

Go backend service for the EZOffer Chrome extension.

## Features

- RESTful API for job application management
- User authentication (Google OAuth)
- Resume management
- Autofill suggestions for job applications
- PostgreSQL database with mock JSON fallback

## Prerequisites

- Go 1.21 or higher
- PostgreSQL 15+ (for production)
- Google OAuth credentials (for authentication)

## Quick Start

### 1. Install Dependencies

```bash
go mod download
```

### 2. Configure

Copy the example config and fill in your values:

```bash
cd config
cp config.example.yaml config.local.yaml
```

Edit `config/config.local.yaml`:

```yaml
database:
  password: "your_postgres_password"

auth:
  google_client_id: "your_client_id.apps.googleusercontent.com"
  google_client_secret: "your_client_secret"
  session_secret: "your_random_secret"

logging:
  level: "debug"
  format: "text"
```

### 3. Run Server

```bash
go run cmd/server/main.go
```

Server will start on `http://localhost:8080`.

## API Endpoints

### Health Checks

- `GET /health` - Health check
- `GET /ready` - Readiness check

### Main API

- `GET /api/v1/home` - Get user dashboard data
- `POST /api/v1/autofill` - Get autofill suggestions

### Authentication (TODO)

- `POST /api/v1/auth/google` - Google OAuth login
- `GET /api/v1/auth/me` - Get current user
- `POST /api/v1/auth/logout` - Logout

See [API Documentation](../docs/http_api_design.md) for details.

## Database

### Mock Database (Development)

By default, uses JSON file storage in `data/users.json`.

### PostgreSQL (Production)

1. Create database:
```bash
createdb ezoffer
```

2. Run migrations:
```bash
psql -d ezoffer -f database/schema.sql
```

3. Update config to use PostgreSQL (already configured in `config.yaml`)

## Project Structure

```
backend/
├── cmd/
│   └── server/
│       └── main.go              # Server entry point
├── internal/
│   ├── config/
│   │   └── config.go            # Configuration loading
│   ├── database/
│   │   ├── database.go          # Database interface
│   │   └── mock.go              # Mock JSON implementation
│   └── handlers/
│       ├── home.go              # Home endpoint handler
│       ├── autofill.go          # Autofill endpoint handler
│       └── health.go            # Health check handlers
├── config/
│   ├── config.yaml              # Base configuration
│   ├── config.example.yaml      # Example configuration
│   └── README.md                # Configuration documentation
├── database/
│   └── schema.sql               # PostgreSQL schema
├── data/
│   └── users.json               # Mock database file (gitignored)
├── go.mod                       # Go module definition
└── README.md                    # This file
```

## Configuration

See [Configuration Documentation](config/README.md) for detailed information.

## Development

### Build

```bash
go build -o server cmd/server/main.go
```

### Run

```bash
./server
```

### Test

```bash
go test ./...
```

### Format Code

```bash
go fmt ./...
```

## Deployment

See [GCP Deployment Guide](../docs/gcp_config_design.md) for production deployment instructions.

## Environment Variables

- `APP_ENV` - Environment (local, staging, production)
- `CONFIG_DIR` - Configuration directory (default: `config`)
- `DATA_PATH` - Mock database file path (default: `data/users.json`)
- `POSTGRES_HOST` - PostgreSQL host
- `POSTGRES_PORT` - PostgreSQL port
- `POSTGRES_DB` - PostgreSQL database name
- `POSTGRES_USER` - PostgreSQL user
- `POSTGRES_PASSWORD` - PostgreSQL password
- `POSTGRES_SSL_MODE` - PostgreSQL SSL mode
- `GOOGLE_CLIENT_ID` - Google OAuth client ID
- `GOOGLE_CLIENT_SECRET` - Google OAuth client secret
- `SESSION_SECRET` - Session signing secret
- `LOG_LEVEL` - Logging level (debug, info, warn, error)

## License

MIT
