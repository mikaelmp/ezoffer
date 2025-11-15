# EZOffer Chrome Extension Guide

## Overview

**EZOffer** is a Chrome extension that helps automate job application form filling by parsing your resume and intelligently suggesting values for form fields. The extension provides a sidebar interface that allows you to upload resumes, manage job applications, and autofill application forms with a single click.

## How It Works

### Architecture

The extension consists of three main components:

1. **Chrome Extension (Frontend)** - Provides user interface and form interaction
2. **Go Backend (API)** - Handles resume parsing, data storage, and autofill logic
3. **Content Script** - Detects and fills form fields on job application pages

### Workflow

```
┌─────────────────┐
│  Upload PDF     │
│  Resume         │
└────────┬────────┘
         │
         ▼
┌─────────────────┐      ┌──────────────────┐
│  PDF Parser     │─────▶│  Extract Data    │
│  (pdfParser.js) │      │  (Name, Email,   │
└─────────────────┘      │  Skills, etc.)   │
                         └────────┬─────────┘
                                  │
                                  ▼
                         ┌──────────────────┐
                         │  Backend API     │
                         │  (Store Resume)  │
                         └────────┬─────────┘
                                  │
         ┌────────────────────────┘
         │
         ▼
┌─────────────────┐      ┌──────────────────┐
│  Visit Job      │─────▶│  Detect Form     │
│  Application    │      │  Fields          │
└─────────────────┘      └────────┬─────────┘
                                  │
                                  ▼
                         ┌──────────────────┐
                         │  Request         │
                         │  Autofill        │
                         └────────┬─────────┘
                                  │
                                  ▼
                         ┌──────────────────┐
                         │  Backend Matches │
                         │  Fields to Data  │
                         └────────┬─────────┘
                                  │
                                  ▼
                         ┌──────────────────┐
                         │  Fill Form       │
                         │  Automatically   │
                         └──────────────────┘
```

---

## PDF Upload & Parsing

### How PDF Parsing Works

When you upload a PDF resume, the following process occurs:

#### 1. **PDF Text Extraction** (`pdfParser.js`)
   - Uses `pdfjs-dist` library to read PDF files
   - Extracts text from all pages
   - Combines into a single text document

#### 2. **Structured Data Extraction**
   The parser intelligently extracts:

   **Contact Information:**
   - Full name (from first line)
   - Email address (regex pattern matching)
   - Phone number (various format detection)
   - LinkedIn profile URL
   - GitHub profile URL
   - Portfolio website

   **Location Details:**
   - Street address
   - City and State
   - ZIP/Postal code
   - Country

   **Work Experience:**
   - Company names
   - Job titles
   - Employment dates (start/end)
   - Responsibilities (bullet points)
   - Current/past employment status

   **Education:**
   - School/University names
   - Degree type (Bachelor's, Master's, PhD)
   - Field of study/Major
   - Graduation year

   **Skills & Technologies:**
   - Programming languages (Python, Java, JavaScript, etc.)
   - Frameworks (React, Django, Spring, etc.)
   - Databases (PostgreSQL, MongoDB, etc.)
   - Cloud platforms (AWS, GCP, Azure)
   - General skills list

   **Professional Summary:**
   - Years of experience
   - Professional profile/objective

#### 3. **Data Upload to Backend**
   - Parsed data sent to `/api/v1/resumes` endpoint
   - Stored in database with original filename
   - Associated with user account
   - Available for future autofill operations

#### Example Extraction

```
Input PDF: "John_Doe_Resume.pdf"

Extracted Data:
{
  "full_name": "John Doe",
  "email": "john.doe@email.com",
  "phone": "(555) 123-4567",
  "city": "San Francisco",
  "state": "CA",
  "linkedin": "linkedin.com/in/johndoe",
  "experience": [
    {
      "company": "Tech Corp",
      "title": "Senior Software Engineer",
      "start_date": "Jan 2020",
      "end_date": "Present",
      "current": true,
      "responsibilities": [
        "Led team of 5 engineers",
        "Architected microservices platform"
      ]
    }
  ],
  "education": [
    {
      "school": "Stanford University",
      "degree": "Bachelor of Science",
      "field": "Computer Science",
      "year": "2019"
    }
  ],
  "skills": ["Python", "React", "AWS", "PostgreSQL"],
  "programming_languages": "Python, Java, JavaScript",
  "years_experience": "3-5"
}
```

---

## Autofill Functionality

### How Autofill Works

#### 1. **Form Field Detection** (`content.js`)

When you visit a job application page and open the autofill feature:

- Content script scans the page for form elements
- Identifies inputs, textareas, and select dropdowns
- Collects metadata for each field:
  - Field ID/name
  - Field type (text, email, tel, file, etc.)
  - Field label (from `<label>` tags)
  - Placeholder text
  - Current value
  - Available options (for dropdowns)

#### 2. **Field Matching** (Backend - `autofill.go`)

The backend uses intelligent matching to pair form fields with resume data:

**Matching Strategy:**
- **Exact name matching** - `email` field → email address
- **Pattern matching** - `full_name`, `fullname`, `applicant_name` → name
- **Label matching** - Field labeled "Phone Number" → phone
- **Type-based matching** - `<input type="email">` → email address
- **Semantic matching** - "Current Company" → most recent employer

**Field Categories:**

| Form Field Type | Resume Data Source | Confidence |
|----------------|-------------------|------------|
| Name fields | `full_name` from resume | 100% |
| Email | `email` from resume | 100% |
| Phone | `phone` from resume | 90% |
| Address | `address`, `city`, `state`, `zip_code` | 85% |
| Current Company | Most recent `experience.company` | 100% |
| Job Title | Most recent `experience.title` | 100% |
| Education | `education.school`, `degree`, `field` | 100% |
| Skills | `skills`, `programming_languages` | 90% |
| Years Experience | Calculated from `years_experience` | 85% |
| Cover Letter | AI-generated from resume data | 75% |
| Resume Upload | Reference to uploaded PDF file | 100% |

#### 3. **Autofill Suggestions**

The backend returns:
```json
{
  "success": true,
  "filled_fields": [
    {
      "field_id": "applicant_name",
      "suggested_value": "John Doe",
      "confidence": 1.0,
      "source": "resume_parsed"
    },
    {
      "field_id": "email",
      "suggested_value": "john.doe@email.com",
      "confidence": 1.0,
      "source": "resume_parsed"
    },
    {
      "field_id": "cover_letter",
      "suggested_value": "Dear Hiring Manager...",
      "confidence": 0.75,
      "source": "llm_generated"
    }
  ],
  "unfilled_fields": ["security_clearance"],
  "warnings": [
    {
      "field_id": "cover_letter",
      "message": "Auto-generated content. Please review before submitting."
    }
  ]
}
```

#### 4. **Form Population** (`content.js`)

- Content script receives autofill data from sidebar
- Locates each form field by ID or name
- Sets the value using JavaScript
- Triggers `input` and `change` events (for validation)
- Provides visual feedback (green highlight for 2 seconds)

#### 5. **User Review**

- User reviews suggested values in sidebar
- Can edit before applying
- Clicks "Autofill Page" button
- Form is populated instantly
- User verifies and submits manually

---

## Installation Guide

### Prerequisites

**Backend Requirements:**
- Go 1.21 or higher
- PostgreSQL 15+ (optional for development)

**Frontend Requirements:**
- Node.js 16 or higher
- npm (comes with Node.js)
- Google Chrome browser

### Step 1: Clone Repository

```bash
git clone <repository-url>
cd hackathon
```

### Step 2: Backend Setup

#### Install Go Dependencies

```bash
cd backend
go mod download
```

#### Configure Backend

```bash
cd config
cp config.example.yaml config.local.yaml
```

Edit `config.local.yaml` with your settings:

```yaml
server:
  port: 8080
  host: "0.0.0.0"

database:
  mock: true  # Use JSON file storage for development
  # For PostgreSQL, set mock: false and provide connection details
  # host: "localhost"
  # port: 5432
  # name: "ezoffer"
  # user: "postgres"
  # password: "your_password"

logging:
  level: "debug"
  format: "text"
```

#### Start Backend Server

```bash
cd ..  # Return to backend directory
go run cmd/server/main.go
```

You should see:
```
INFO  Server starting on :8080
INFO  Using mock database (development mode)
```

The backend is now running at `http://localhost:8080`

### Step 3: Frontend Setup

Open a new terminal window:

#### Install Node.js Dependencies

```bash
cd frontend
npm install
```

#### Build Extension

```bash
# For development (connects to localhost:8080)
npm run build:dev
```

This creates a `dist/` folder with the built extension files.

### Step 4: Load Extension in Chrome

1. Open Google Chrome
2. Navigate to `chrome://extensions/`
3. Enable **Developer mode** (toggle in top-right corner)
4. Click **Load unpacked**
5. Select the `frontend/dist/` folder
6. The EZOffer extension should now appear in your extensions list

### Step 5: Verify Installation

1. Click the EZOffer icon in Chrome toolbar (or press `Ctrl+Shift+J`)
2. The sidebar should slide in from the right
3. You should see the Home dashboard
4. Navigate to "Resumes" to upload a PDF

---

## Using the Extension

### 1. Upload Your Resume

1. Open the extension sidebar
2. Navigate to **Resumes** page
3. Click **Browse** or drag-and-drop your PDF resume
4. Wait for parsing to complete (5-10 seconds)
5. Review extracted information
6. Resume is now ready for autofill

### 2. Autofill a Job Application

1. Visit any job application webpage
2. Open the extension sidebar
3. Navigate to **Autofill** page
4. Click **Select Resume** and choose your uploaded resume
5. Click **Detect Fields** to scan the current page
6. Review suggested values for each field
7. Click **Autofill Page** to populate the form
8. Review the filled form and make any manual adjustments
9. Submit the application

### 3. Keyboard Shortcut

- **Windows/Linux:** `Ctrl+Shift+J`
- **Mac:** `Cmd+Shift+J`

---

## Features & Capabilities

### ✅ Currently Available

- **PDF Resume Upload** - Drag-and-drop or browse
- **Intelligent Parsing** - Extracts 20+ data fields automatically
- **Form Detection** - Scans any webpage for fillable fields
- **Smart Matching** - Maps resume data to form fields
- **Autofill Execution** - One-click form population
- **Visual Feedback** - Highlights filled fields
- **Confidence Scoring** - Shows reliability of each suggestion
- **Multiple Resumes** - Upload and manage multiple versions
- **Dashboard Stats** - Track applications and resumes

### 🔜 Coming Soon

- Google OAuth login
- Cover letter AI generation (LLM-powered)
- Job application tracking
- Application history and analytics
- Custom field mappings
- Browser extension settings
- Dark mode

---

## Troubleshooting

### Backend Won't Start

**Problem:** Server fails to start or shows port already in use

**Solution:**
```powershell
# Windows PowerShell - Kill process on port 8080
$proc = Get-NetTCPConnection -LocalPort 8080 -ErrorAction SilentlyContinue
if ($proc) { Stop-Process -Id $proc.OwningProcess -Force }

# Then restart
cd backend
go run cmd/server/main.go
```

### Extension Not Loading

**Problem:** Extension doesn't appear or sidebar won't open

**Solutions:**
1. Verify `dist/` folder exists with built files
2. Check Chrome DevTools for errors (right-click extension → Inspect)
3. Reload extension: Go to `chrome://extensions/` and click refresh
4. Rebuild extension: `npm run build:dev` in frontend folder

### API Calls Failing

**Problem:** Extension can't connect to backend

**Solutions:**
1. Verify backend is running: Visit `http://localhost:8080/health`
2. Check browser console for CORS errors
3. Ensure `manifest.json` has correct host permissions
4. Verify API_URL in built extension matches backend URL

### PDF Parsing Fails

**Problem:** Resume upload shows error or extracts no data

**Solutions:**
1. Ensure PDF is text-based (not scanned image)
2. Try a different PDF format
3. Check backend logs for parsing errors
4. Verify file size is under 10MB

### Autofill Not Working

**Problem:** Form fields aren't filled after clicking Autofill

**Solutions:**
1. Ensure you selected a resume first
2. Click "Detect Fields" to scan the page
3. Check if field names match common patterns
4. Inspect content script console for errors (F12 → Console)
5. Try refreshing the page and reopening sidebar

---

## Technical Details

### Technologies Used

**Backend:**
- Go 1.21
- Standard library HTTP server
- JSON-based mock database
- PostgreSQL support (production)

**Frontend:**
- JavaScript (ES6+)
- Chrome Extension Manifest V3
- Webpack for bundling
- pdf.js for PDF parsing

**Extension Components:**
- **background.js** - Service worker, handles toolbar clicks
- **content.js** - Injected into pages, detects/fills forms
- **sidebar.html/css/js** - User interface
- **pdfParser.js** - PDF text extraction and parsing
- **uploadHandler.js** - Resume upload flow

### API Endpoints

| Endpoint | Method | Purpose |
|----------|--------|---------|
| `/health` | GET | Health check |
| `/api/v1/home` | GET | User dashboard data |
| `/api/v1/resumes` | POST | Upload resume |
| `/api/v1/resumes` | GET | List user's resumes |
| `/api/v1/autofill` | POST | Get autofill suggestions |

### Data Privacy

- All data stored locally (development mode)
- No external API calls for parsing
- Resume data never shared with third parties
- User controls all uploaded data
- Can delete resumes at any time

---

## Development Tips

### Watch Mode

For active development, use watch mode to auto-rebuild:

```bash
cd frontend
npm run watch
```

Changes to source files will automatically rebuild the extension. You'll still need to refresh the extension in Chrome.

### Backend Debugging

Enable detailed logs:

```yaml
# config.local.yaml
logging:
  level: "debug"
  format: "text"
```

### Extension Debugging

- **Background script logs:** Right-click extension icon → Inspect → Service Worker
- **Content script logs:** F12 on any webpage → Console tab
- **Sidebar logs:** Right-click inside sidebar → Inspect

---

## Support

For issues or questions:
1. Check the troubleshooting section above
2. Review backend logs for API errors
3. Check Chrome console for extension errors
4. Verify all prerequisites are installed
5. Ensure latest version is built and loaded

---

## License

MIT License - See LICENSE file for details

---

**Happy job hunting! 🎯**
