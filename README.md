# EZOffer

A Chrome extension and backend service that helps users manage and autofill job applications efficiently.

## Overview

**EZOffer** consists of:
- **Chrome Extension** (frontend): A right-side sidebar for managing job applications
- **Go Backend** (API): RESTful API for data management and autofill suggestions
- **PostgreSQL Database**: User data, jobs, resumes, and sessions

## Features

✅ **Implemented:**
- Right-side sidebar Chrome extension with smooth animations
- User dashboard showing stats, jobs, and resumes
- Mock database with JSON storage (development)
- PostgreSQL schema and migrations (production-ready)
- RESTful API endpoints for home and autofill
- Form field detection and autofill suggestions
- Multi-environment configuration (local, staging, production)
- CORS support for Chrome extension
- Health check endpoints

🔜 **Coming Soon:**
- Google OAuth authentication
- Jobs management (CRUD operations)
- Resumes upload and management
- LLM-powered autofill suggestions
- Organization/team accounts
- Cloud deployment (GCP)

## Quick Start

### Prerequisites

- **Backend**: Go 1.21+, PostgreSQL 15+ (optional)
- **Frontend**: Node.js 16+, Chrome browser
- **Optional**: Docker, GCP CLI

### 1. Clone Repository

```bash
git clone <repository-url>
cd ezoffer
```

### 2. Backend Setup

```bash
cd backend

# Install dependencies
go mod download

# Configure
cd config
cp config.example.yaml config.local.yaml
# Edit config.local.yaml with your values

# Run server
cd ..
go run cmd/server/main.go
```

Backend will start on `http://localhost:8080`.

See [Backend README](backend/README.md) for details.

### 3. Frontend Setup

```bash
cd frontend

# Install dependencies
npm install

# Build extension
npm run build:dev

# Load in Chrome:
# 1. Open chrome://extensions/
# 2. Enable "Developer mode"
# 3. Click "Load unpacked"
# 4. Select the dist/ folder
```

See [Frontend README](frontend/README.md) for details.

### 4. Use the Extension

- Click the EZOffer toolbar icon or press `Ctrl+Shift+J`
- The sidebar will slide in from the right
- Navigate between Home, Autofill, Jobs, and Resumes pages

## Project Structure

```
ezoffer/
├── backend/                 # Go backend service
│   ├── cmd/
│   │   └── server/         # Server entry point
│   ├── internal/
│   │   ├── config/         # Configuration system
│   │   ├── database/       # Database layer
│   │   └── handlers/       # HTTP handlers
│   ├── config/             # YAML configuration files
│   ├── database/           # SQL schemas and migrations
│   └── data/               # Mock JSON database (dev)
│
├── frontend/               # Chrome extension
│   ├── src/
│   │   ├── background.js   # Background service worker
│   │   ├── content.js      # Content script
│   │   ├── sidebar.html    # Sidebar UI
│   │   ├── sidebar.css     # Styles
│   │   └── sidebar.js      # Sidebar logic
│   ├── manifest.json       # Extension manifest
│   └── webpack.config.js   # Build configuration
│
├── docs/                   # Documentation
│   ├── http_api_design.md  # API specification
│   ├── environment-config-plan.md
│   └── gcp_config_design.md
│
└── README.md               # This file
```

## API Documentation

See [HTTP API Design](docs/http_api_design.md) for complete API documentation.

### Key Endpoints

| Endpoint | Method | Description |
|----------|--------|-------------|
| `/health` | GET | Health check |
| `/api/v1/home` | GET | Get user dashboard data |
| `/api/v1/autofill` | POST | Get autofill suggestions |
| `/api/v1/auth/google` | POST | Google OAuth login (TODO) |
| `/api/v1/auth/me` | GET | Get current user (TODO) |
| `/api/v1/auth/logout` | POST | Logout (TODO) |

## Configuration

### Backend Configuration

Uses YAML-based configuration with environment variable substitution:

```yaml
# config/config.yaml
database:
  host: "${POSTGRES_HOST:localhost}"
  password: "${POSTGRES_PASSWORD}"

auth:
  google_client_id: "${GOOGLE_CLIENT_ID}"
```

See [Configuration README](backend/config/README.md) for details.

### Frontend Configuration

Uses webpack environment variables:

```javascript
// Injected at build time
const API_URL = process.env.API_URL; // http://localhost:8080 (dev)
```

Build commands:
```bash
npm run build:dev       # Local development
npm run build:staging   # Staging environment
npm run build:prod      # Production
```

## Database

### Development (Mock Database)

Uses JSON file storage in `backend/data/users.json`:
- Automatically seeded with test data
- No PostgreSQL required
- Great for quick development

### Production (PostgreSQL)

```bash
# Create database
createdb ezoffer

# Run migrations
psql -d ezoffer -f backend/database/schema.sql
```

Schema includes:
- `users` - User accounts
- `sessions` - User sessions
- `resumes` - Resume documents
- `jobs` - Job applications
- `organizations` - Multi-user organizations

## Development Workflow

### 1. Start Backend

```bash
cd backend
go run cmd/server/main.go
```

### 2. Build Frontend (Watch Mode)

```bash
cd frontend
npm run watch
```

### 3. Reload Extension

After code changes:
1. Go to `chrome://extensions/`
2. Click refresh icon on EZOffer
3. Or use an auto-reloader extension

### 4. Test

- Open any webpage
- Click EZOffer icon or press `Ctrl+Shift+J`
- Navigate to different pages
- Try autofill on a form

## Deployment

See [GCP Deployment Guide](docs/gcp_config_design.md) for production deployment.

### Cloud Run (Backend)

```bash
# Build and deploy
gcloud builds submit --tag gcr.io/PROJECT_ID/ezoffer-backend
gcloud run deploy ezoffer-backend \
  --image gcr.io/PROJECT_ID/ezoffer-backend \
  --region us-central1
```

### Chrome Web Store (Frontend)

1. Build production version: `npm run build:prod`
2. Create ZIP of `dist/` folder
3. Upload to Chrome Web Store Developer Dashboard

## Testing

### Backend

```bash
cd backend
go test ./...
```

### Manual Testing

Use the included test data:
- **User**: Wallace (wallace@example.com)
- **Jobs**: 12 applied, 5 saved
- **Resumes**: 3 uploaded

## Roadmap

### Phase 1: Core Features (Current)
- [x] Backend API structure
- [x] Database layer (mock + PostgreSQL)
- [x] Chrome extension sidebar
- [x] Home dashboard
- [x] Autofill detection and suggestions
- [x] Configuration system
- [x] Documentation

### Phase 2: Authentication & Data Management
- [ ] Google OAuth integration
- [ ] Session management
- [ ] Jobs CRUD operations
- [ ] Resumes upload and storage
- [ ] User settings

### Phase 3: Enhanced Autofill
- [ ] LLM-powered cover letter generation
- [ ] Resume parsing and extraction
- [ ] Field mapping intelligence
- [ ] Confidence scoring improvements

### Phase 4: Team Features
- [ ] Organization accounts
- [ ] Multi-user support
- [ ] Shared resume templates
- [ ] Analytics and insights

### Phase 5: Production
- [ ] GCP deployment
- [ ] Cloud SQL setup
- [ ] CDN for static assets
- [ ] Monitoring and logging
- [ ] Chrome Web Store publish

## Contributing

1. Create a feature branch
2. Make your changes
3. Test thoroughly
4. Submit a pull request

## Environment Variables

### Backend

```bash
# Database
POSTGRES_HOST=localhost
POSTGRES_PORT=5432
POSTGRES_DB=ezoffer
POSTGRES_USER=postgres
POSTGRES_PASSWORD=your_password

# Auth
GOOGLE_CLIENT_ID=your_client_id
GOOGLE_CLIENT_SECRET=your_client_secret
SESSION_SECRET=your_session_secret

# Logging
LOG_LEVEL=debug
LOG_FORMAT=text
```

### Frontend

Set via webpack at build time:
- `API_URL` - Backend API URL
- `ENVIRONMENT` - Current environment

## Troubleshooting

### Backend won't start

- Check PostgreSQL is running (if not using mock DB)
- Verify `config.local.yaml` exists and has correct values
- Check port 8080 is not in use

### Extension doesn't load

- Check manifest.json is valid
- Verify all files are in dist/ folder
- Check Chrome console for errors

### API calls fail

- Verify backend is running on correct port
- Check CORS configuration
- Verify extension has correct permissions

### Autofill doesn't work

- Check form fields are detectable (standard HTML inputs)
- Verify backend returns suggestions
- Check content script console for errors

## License

MIT

## Support

For issues, questions, or contributions, please open an issue on GitHub.

---

**Happy job hunting! 🎯**
