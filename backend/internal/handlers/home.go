package handlers

import (
	"encoding/json"
	"net/http"

	"ezoffer/internal/database"
)

// HomeHandler handles GET /api/v1/home
type HomeHandler struct {
	DB database.Database
}

// HomeResponse represents the response for /api/v1/home
type HomeResponse struct {
	Success    bool               `json:"success"`
	User       *UserInfo          `json:"user"`
	Stats      *database.Stats    `json:"stats"`
	Resumes    []*database.Resume `json:"resumes"`
	RecentJobs []*database.Job    `json:"recent_jobs"`
}

// UserInfo represents user information in the response
type UserInfo struct {
	Name    string `json:"name"`
	Email   string `json:"email"`
	Picture string `json:"picture"`
}

// ServeHTTP implements http.Handler
func (h *HomeHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// TODO: Get user ID from session/auth
	// For now, use Wallace as default user
	userID := "usr_wallace"

	// Get user data
	user, err := h.DB.GetUser(ctx, userID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "internal_error", "Failed to retrieve user data")
		return
	}

	// Get resumes
	resumes, err := h.DB.ListResumes(ctx, userID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "internal_error", "Failed to retrieve resumes")
		return
	}

	// Get jobs
	jobs, err := h.DB.ListJobs(ctx, userID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "internal_error", "Failed to retrieve jobs")
		return
	}

	// Calculate stats
	stats := calculateStats(jobs, resumes)

	// Get recent jobs (last 5)
	recentJobs := getRecentJobs(jobs, 5)

	// Build response
	response := HomeResponse{
		Success: true,
		User: &UserInfo{
			Name:    user.Name,
			Email:   user.Email,
			Picture: user.Picture,
		},
		Stats:      stats,
		Resumes:    resumes,
		RecentJobs: recentJobs,
	}

	respondJSON(w, http.StatusOK, response)
}

// calculateStats computes user statistics from jobs and resumes
func calculateStats(jobs []*database.Job, resumes []*database.Resume) *database.Stats {
	stats := &database.Stats{
		ResumesCount: len(resumes),
	}

	for _, job := range jobs {
		if job.Status == "applied" {
			stats.JobsApplied++
		} else if job.Status == "saved" {
			stats.JobsSaved++
		}
	}

	return stats
}

// getRecentJobs returns the N most recent jobs
func getRecentJobs(jobs []*database.Job, limit int) []*database.Job {
	if len(jobs) == 0 {
		return []*database.Job{}
	}

	// Sort by created_at descending
	// For simplicity, just return first N jobs
	// In production, would sort properly
	count := limit
	if len(jobs) < limit {
		count = len(jobs)
	}

	recent := make([]*database.Job, 0, count)
	added := 0
	for _, job := range jobs {
		if added >= count {
			break
		}
		recent = append(recent, job)
		added++
	}

	return recent
}

// respondJSON sends a JSON response
func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

// respondError sends an error response
func respondError(w http.ResponseWriter, status int, errorCode, message string) {
	response := map[string]interface{}{
		"success": false,
		"error":   errorCode,
		"message": message,
	}
	respondJSON(w, status, response)
}
