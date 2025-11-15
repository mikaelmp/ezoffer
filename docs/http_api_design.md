# EZOffer HTTP API Design

## Overview

This document defines the HTTP API contract between the ezoffer Chrome extension (frontend) and the Go backend service.

**Base URLs:**
- Local: `http://localhost:8080`
- Staging: `https://staging-api.example.com`
- Production: `https://api.example.com`

All API endpoints are prefixed with `/api/v1`.

---

## Authentication

### POST /api/v1/auth/google

**Description:** Initiate or complete Google OAuth login flow.

**Request:**
```json
{
  "id_token": "eyJhbGciOiJSUzI1NiIsImtpZCI6IjFkYzBmM..."
}
```

**Response (200 OK):**
```json
{
  "success": true,
  "user": {
    "id": "usr_12345",
    "email": "wallace@example.com",
    "name": "Wallace",
    "picture": "https://lh3.googleusercontent.com/...",
    "created_at": "2025-01-15T10:00:00Z"
  },
  "session": {
    "token": "sess_abcdef123456",
    "expires_at": "2025-01-16T10:00:00Z"
  }
}
```

**Response (401 Unauthorized):**
```json
{
  "success": false,
  "error": "invalid_token",
  "message": "Google ID token is invalid or expired"
}
```

---

### GET /api/v1/auth/me

**Description:** Get current authenticated user information.

**Headers:**
- `Authorization: Bearer <session_token>`

**Response (200 OK):**
```json
{
  "success": true,
  "user": {
    "id": "usr_12345",
    "email": "wallace@example.com",
    "name": "Wallace",
    "picture": "https://lh3.googleusercontent.com/...",
    "organization_id": null,
    "created_at": "2025-01-15T10:00:00Z"
  }
}
```

**Response (401 Unauthorized):**
```json
{
  "success": false,
  "error": "unauthorized",
  "message": "Invalid or expired session token"
}
```

---

### POST /api/v1/auth/logout

**Description:** Invalidate current session.

**Headers:**
- `Authorization: Bearer <session_token>`

**Request:** (empty body)

**Response (200 OK):**
```json
{
  "success": true,
  "message": "Logged out successfully"
}
```

---

## Home Dashboard

### GET /api/v1/home

**Description:** Fetch user dashboard data (jobs, resumes, profile summary).

**Headers:**
- `Authorization: Bearer <session_token>`

**Query Parameters:**
- None

**Response (200 OK):**
```json
{
  "success": true,
  "user": {
    "name": "Wallace",
    "email": "wallace@example.com",
    "picture": "https://lh3.googleusercontent.com/..."
  },
  "stats": {
    "jobs_applied": 12,
    "jobs_saved": 5,
    "resumes_count": 3
  },
  "resumes": [
    {
      "id": "res_001",
      "name": "Software Engineer Resume",
      "created_at": "2025-01-10T08:30:00Z",
      "last_modified": "2025-01-14T15:45:00Z"
    },
    {
      "id": "res_002",
      "name": "Data Scientist Resume",
      "created_at": "2025-01-05T12:00:00Z",
      "last_modified": "2025-01-05T12:00:00Z"
    }
  ],
  "recent_jobs": [
    {
      "id": "job_101",
      "company": "Google",
      "position": "Software Engineer",
      "status": "applied",
      "applied_at": "2025-01-14T10:00:00Z"
    },
    {
      "id": "job_102",
      "company": "Meta",
      "position": "Backend Engineer",
      "status": "saved",
      "saved_at": "2025-01-13T16:30:00Z"
    }
  ]
}
```

**Response (401 Unauthorized):**
```json
{
  "success": false,
  "error": "unauthorized",
  "message": "Please log in to access this resource"
}
```

**Response (500 Internal Server Error):**
```json
{
  "success": false,
  "error": "internal_error",
  "message": "Failed to retrieve user data"
}
```

---

## Autofill

### POST /api/v1/autofill

**Description:** Accept form field metadata from the extension and return suggested values to autofill.

**Headers:**
- `Authorization: Bearer <session_token>`

**Request:**
```json
{
  "page_url": "https://jobs.company.com/apply/12345",
  "fields": [
    {
      "field_id": "input_name",
      "field_name": "full_name",
      "field_type": "text",
      "field_label": "Full Name",
      "current_value": "",
      "xpath": "//*[@id='input_name']"
    },
    {
      "field_id": "input_email",
      "field_name": "email",
      "field_type": "email",
      "field_label": "Email Address",
      "current_value": "",
      "xpath": "//*[@id='input_email']"
    },
    {
      "field_id": "input_phone",
      "field_name": "phone",
      "field_type": "tel",
      "field_label": "Phone Number",
      "current_value": "",
      "xpath": "//*[@id='input_phone']"
    },
    {
      "field_id": "select_experience",
      "field_name": "years_experience",
      "field_type": "select",
      "field_label": "Years of Experience",
      "current_value": "",
      "options": ["0-1", "1-3", "3-5", "5-10", "10+"],
      "xpath": "//*[@id='select_experience']"
    },
    {
      "field_id": "textarea_cover",
      "field_name": "cover_letter",
      "field_type": "textarea",
      "field_label": "Cover Letter",
      "current_value": "",
      "xpath": "//*[@id='textarea_cover']"
    },
    {
      "field_id": "file_resume",
      "field_name": "resume",
      "field_type": "file",
      "field_label": "Upload Resume",
      "accepted_types": [".pdf", ".doc", ".docx"],
      "xpath": "//*[@id='file_resume']"
    }
  ],
  "resume_id": "res_001",
  "job_id": "job_101"
}
```

**Response (200 OK):**
```json
{
  "success": true,
  "filled_fields": [
    {
      "field_id": "input_name",
      "suggested_value": "Wallace Chen",
      "confidence": 1.0,
      "source": "user_profile"
    },
    {
      "field_id": "input_email",
      "suggested_value": "wallace@example.com",
      "confidence": 1.0,
      "source": "user_profile"
    },
    {
      "field_id": "input_phone",
      "suggested_value": "+1 (555) 123-4567",
      "confidence": 1.0,
      "source": "resume"
    },
    {
      "field_id": "select_experience",
      "suggested_value": "5-10",
      "confidence": 0.85,
      "source": "resume_inference"
    },
    {
      "field_id": "textarea_cover",
      "suggested_value": "Dear Hiring Manager,\n\nI am excited to apply for the Software Engineer position...",
      "confidence": 0.75,
      "source": "llm_generated"
    },
    {
      "field_id": "file_resume",
      "suggested_value": "res_001",
      "suggested_filename": "Wallace_Chen_Resume.pdf",
      "confidence": 1.0,
      "source": "user_selected"
    }
  ],
  "unfilled_fields": [],
  "warnings": [
    {
      "field_id": "textarea_cover",
      "message": "Auto-generated cover letter. Please review before submitting."
    }
  ]
}
```

**Response (400 Bad Request):**
```json
{
  "success": false,
  "error": "invalid_request",
  "message": "Missing required field: resume_id"
}
```

**Response (401 Unauthorized):**
```json
{
  "success": false,
  "error": "unauthorized",
  "message": "Please log in to use autofill"
}
```

**Response (404 Not Found):**
```json
{
  "success": false,
  "error": "resume_not_found",
  "message": "Resume with ID res_001 not found"
}
```

---

## Future Endpoints (Planned)

### Jobs Management
- `GET /api/v1/jobs` - List all saved/applied jobs
- `POST /api/v1/jobs` - Save a new job
- `PATCH /api/v1/jobs/:id` - Update job status
- `DELETE /api/v1/jobs/:id` - Remove a job

### Resumes Management
- `GET /api/v1/resumes` - List all resumes
- `POST /api/v1/resumes` - Upload a new resume
- `GET /api/v1/resumes/:id` - Get resume details
- `PATCH /api/v1/resumes/:id` - Update resume metadata
- `DELETE /api/v1/resumes/:id` - Delete a resume

### Organization (Multi-user)
- `POST /api/v1/organizations` - Create organization
- `GET /api/v1/organizations/:id` - Get organization details
- `POST /api/v1/organizations/:id/members` - Add member
- `DELETE /api/v1/organizations/:id/members/:user_id` - Remove member

---

## Error Response Format

All error responses follow this format:

```json
{
  "success": false,
  "error": "error_code",
  "message": "Human-readable error message",
  "details": {
    "field": "Additional context (optional)"
  }
}
```

**Common Error Codes:**
- `unauthorized` - Missing or invalid authentication
- `forbidden` - Authenticated but not allowed
- `invalid_request` - Malformed request body
- `not_found` - Resource doesn't exist
- `internal_error` - Server-side error
- `rate_limited` - Too many requests

---

## Authentication Flow

1. **Extension First Load:**
   - Check for stored session token in Chrome storage
   - If exists, call `GET /api/v1/auth/me` to validate
   - If valid, proceed to home page
   - If invalid/missing, show login page

2. **Google OAuth Login:**
   - User clicks "Sign in with Google"
   - Extension triggers Google OAuth flow (using Chrome Identity API)
   - Extension receives `id_token` from Google
   - Extension calls `POST /api/v1/auth/google` with `id_token`
   - Backend validates token with Google, creates/updates user
   - Backend returns session token
   - Extension stores session token in Chrome storage

3. **Authenticated Requests:**
   - All API calls include `Authorization: Bearer <session_token>` header
   - Backend validates session on each request
   - If session expired, return 401, extension redirects to login

4. **Logout:**
   - Extension calls `POST /api/v1/auth/logout`
   - Extension clears session token from Chrome storage
   - Extension redirects to login page

---

## Session Management

- **Session Duration:** 7 days from last activity
- **Token Format:** `sess_` prefix + random string (32 chars)
- **Storage:** Backend database (sessions table)
- **Renewal:** Automatic on each authenticated request (sliding window)
- **Revocation:** Explicit logout or 7 days of inactivity

---

## CORS Configuration

Backend must set appropriate CORS headers for Chrome extension:

```
Access-Control-Allow-Origin: chrome-extension://<extension-id>
Access-Control-Allow-Methods: GET, POST, PATCH, DELETE, OPTIONS
Access-Control-Allow-Headers: Content-Type, Authorization
Access-Control-Max-Age: 86400
```

For local development, also allow:
```
Access-Control-Allow-Origin: http://localhost:3000
```

---

## Rate Limiting

- **Default:** 100 requests per minute per user
- **Autofill endpoint:** 20 requests per minute per user
- **Auth endpoints:** 10 requests per minute per IP

Rate limit headers:
```
X-RateLimit-Limit: 100
X-RateLimit-Remaining: 87
X-RateLimit-Reset: 1642348800
```

---

## Versioning Strategy

- Current version: `v1`
- API versioned via URL path: `/api/v1/...`
- Breaking changes require new version: `/api/v2/...`
- Non-breaking changes can be added to existing version
- Deprecated endpoints maintained for 6 months minimum
