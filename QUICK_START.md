# Quick Start Guide

Get EZOffer running locally in 5 minutes!

## Prerequisites

- Go 1.21+ installed
- Node.js 16+ installed
- Chrome browser

## Step 1: Start the Backend (2 min)

```bash
# Navigate to backend
cd backend

# Install Go dependencies
go mod download

# Create local configuration
cd config
cp config.example.yaml config.local.yaml

# Edit config.local.yaml and set at minimum:
# database:
#   password: "any_password_for_mock_db"

# Return to backend directory
cd ..

# Start the server
go run cmd/server/main.go
```

You should see:
```
Starting ezoffer backend server...
Database connection established
Server listening on 0.0.0.0:8080
```

**Test it:** Open http://localhost:8080/health in your browser. You should see `{"status":"healthy","service":"ezoffer-backend"}`.

---

## Step 2: Build the Extension (2 min)

Open a **new terminal** (keep backend running):

```bash
# Navigate to frontend
cd frontend

# Install dependencies
npm install

# Build extension for development
npm run build:dev
```

You should see a `dist/` folder created with the built extension.

---

## Step 3: Load Extension in Chrome (1 min)

1. Open Chrome and go to `chrome://extensions/`
2. Enable **"Developer mode"** (toggle in top-right corner)
3. Click **"Load unpacked"**
4. Navigate to and select the `frontend/dist/` folder
5. You should see the EZOffer extension loaded with a purple icon

---

## Step 4: Test It! (1 min)

1. **Open the sidebar:**
   - Click the EZOffer icon in Chrome toolbar, OR
   - Press `Ctrl+Shift+J` (Windows/Linux) or `Cmd+Shift+J` (Mac)

2. **View Dashboard:**
   - The sidebar should slide in from the right
   - You should see Wallace's dashboard with:
     - 12 jobs applied
     - 5 jobs saved
     - 3 resumes
   - Click the refresh button (↻) to reload data

3. **Test Autofill:**
   - Navigate to the "Autofill" page in the sidebar
   - Select a resume from the dropdown
   - Open any webpage with a form (e.g., [https://www.google.com/](https://www.google.com/) has a search box)
   - Click "Detect & Autofill Fields"
   - The extension will detect form fields and show suggestions

4. **Close the sidebar:**
   - Click the × button in the top-right

---

## Troubleshooting

### Backend won't start

**Error: "Failed to load configuration"**
```bash
# Make sure config.local.yaml exists
cd backend/config
cp config.example.yaml config.local.yaml
```

**Error: "Failed to create data directory"**
```bash
# Create it manually
cd backend
mkdir -p data
```

**Error: "Port 8080 already in use"**
```bash
# On Windows PowerShell:
Get-Process -Id (Get-NetTCPConnection -LocalPort 8080).OwningProcess | Stop-Process

# Or change the port in config.local.yaml:
server:
  port: 8081
```

---

### Extension won't load

**Error: "Manifest file is missing or unreadable"**
- Make sure you selected the `dist/` folder, not the `frontend/` folder
- Try rebuilding: `npm run build:dev`

**Extension loads but sidebar doesn't appear**
- Check the extension is enabled in `chrome://extensions/`
- Try clicking the icon or using the keyboard shortcut
- Check browser console (F12) for errors

---

### API calls fail

**Error in sidebar: "Failed to load data"**
- Make sure backend is running: `http://localhost:8080/health` should respond
- Check CORS in backend console - you should see log messages for requests
- Check sidebar console (right-click sidebar → Inspect) for detailed errors

**Backend shows CORS errors**
- The extension ID in CORS config might not match
- Check your extension ID at `chrome://extensions/`
- Update `config.local.yaml`:
  ```yaml
  cors:
    allowed_origins:
      - "http://localhost:3000"
      - "chrome-extension://YOUR_ACTUAL_EXTENSION_ID"
  ```

---

## What's Next?

### Development Workflow

**Backend changes:**
```bash
# In backend terminal:
# Stop server: Ctrl+C
# Make your changes
# Restart: go run cmd/server/main.go
```

**Frontend changes:**
```bash
# Option 1: Watch mode (auto-rebuild)
npm run watch

# Option 2: Manual rebuild
npm run build:dev
```

After frontend changes, reload the extension:
1. Go to `chrome://extensions/`
2. Click the refresh icon on the EZOffer card
3. Or use an extension like "Extension Reloader"

---

### Next Features to Implement

1. **Google OAuth Login**
   - See `IMPLEMENTATION_SUMMARY.md` → Priority 2
   - Estimated: 4-6 hours

2. **PostgreSQL Integration**
   - Replace mock database with real PostgreSQL
   - Estimated: 3-4 hours

3. **Enhanced Autofill**
   - Better field detection
   - LLM integration
   - Estimated: 6-8 hours

4. **Jobs & Resumes Management**
   - Full CRUD operations
   - File uploads
   - Estimated: 8-10 hours

---

## Useful Commands

### Backend

```bash
# Run server
go run cmd/server/main.go

# Run tests
go test ./...

# Build binary
go build -o server cmd/server/main.go

# Format code
go fmt ./...
```

### Frontend

```bash
# Development build
npm run build:dev

# Staging build
npm run build:staging

# Production build
npm run build:prod

# Watch mode
npm run watch
```

### Database

```bash
# Create PostgreSQL database
createdb ezoffer

# Run migrations
psql -d ezoffer -f backend/database/schema.sql

# Connect to database
psql -d ezoffer
```

---

## Test Data

The mock database is pre-populated with:

**User:**
- Name: Wallace
- Email: wallace@example.com
- ID: usr_wallace

**Jobs:**
- 12 applied jobs (Google, Meta, Amazon, etc.)
- 5 saved jobs

**Resumes:**
- Software Engineer Resume (res_001)
- Data Scientist Resume (res_002)
- Product Manager Resume (res_003)

You can modify the test data in `backend/internal/database/mock.go` → `seedData()` function.

---

## Documentation

- **Main README**: `/README.md`
- **API Spec**: `/docs/http_api_design.md`
- **Backend Guide**: `/backend/README.md`
- **Frontend Guide**: `/frontend/README.md`
- **Implementation Summary**: `/IMPLEMENTATION_SUMMARY.md`
- **Config Docs**: `/backend/config/README.md`
- **GCP Deployment**: `/docs/gcp_config_design.md`

---

## Need Help?

1. Check `IMPLEMENTATION_SUMMARY.md` for detailed implementation notes
2. Check browser console (F12) for errors
3. Check backend console for server logs
4. Review API documentation in `/docs/http_api_design.md`

---

**You're all set! Happy hacking! 🎉**
