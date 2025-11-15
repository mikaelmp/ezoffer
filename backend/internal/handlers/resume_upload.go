package handlers

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"ezoffer/internal/database"
)

// ResumeUploadHandler handles POST /api/v1/resumes
type ResumeUploadHandler struct {
	DB database.Database
}

// UploadRequest represents the resume upload request
type UploadRequest struct {
	Name       string               `json:"name"`
	ParsedData *database.ParsedData `json:"parsed_data"`
}

// UploadResponse represents the resume upload response
type UploadResponse struct {
	Success bool             `json:"success"`
	Resume  *database.Resume `json:"resume"`
}

// ServeHTTP implements http.Handler
func (h *ResumeUploadHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	log.Println("Resume upload request received")

	// Parse request
	var req UploadRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("Failed to parse request: %v", err)
		respondError(w, http.StatusBadRequest, "invalid_request", "Invalid request body")
		return
	}

	log.Printf("Parsed request: name=%s, has_parsed_data=%v", req.Name, req.ParsedData != nil)

	// Validate request
	if req.Name == "" {
		respondError(w, http.StatusBadRequest, "invalid_request", "Missing required field: name")
		return
	}

	if req.ParsedData == nil || req.ParsedData.RawText == "" {
		respondError(w, http.StatusBadRequest, "invalid_request", "Missing resume content")
		return
	}

	// TODO: Get user ID from session/auth
	userID := "usr_wallace"

	// Generate resume ID
	resumeID := fmt.Sprintf("res_%d", time.Now().Unix())

	// Create resume
	resume := &database.Resume{
		ID:           resumeID,
		UserID:       userID,
		Name:         req.Name,
		ParsedData:   req.ParsedData,
		CreatedAt:    time.Now(),
		LastModified: time.Now(),
	}

	// Save to database
	log.Printf("Saving resume to database: %s", resumeID)
	if err := h.DB.CreateResume(ctx, resume); err != nil {
		log.Printf("Failed to save resume: %v", err)
		respondError(w, http.StatusInternalServerError, "internal_error", "Failed to save resume")
		return
	}
	log.Printf("Resume saved successfully: %s", resumeID)

	// Build response
	response := UploadResponse{
		Success: true,
		Resume:  resume,
	}

	log.Printf("Sending response for resume: %s", resumeID)
	respondJSON(w, http.StatusOK, response)
	log.Printf("Response sent successfully")
}

// parseResume extracts structured data from resume text
// This is a basic implementation using regex patterns
// In production, use LLM for better extraction
func parseResume(rawText string) *database.ParsedData {
	parsed := &database.ParsedData{
		RawText: rawText,
	}

	// TODO: Implement more sophisticated parsing
	// For now, basic regex extraction

	return parsed
}
