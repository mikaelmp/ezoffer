package handlers

import (
	"net/http"
)

// HealthHandler handles GET /health
type HealthHandler struct{}

func (h *HealthHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	respondJSON(w, http.StatusOK, map[string]interface{}{
		"status":  "healthy",
		"service": "ezoffer-backend",
	})
}

// ReadyHandler handles GET /ready
type ReadyHandler struct{}

func (h *ReadyHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// TODO: Check database connection, etc.
	respondJSON(w, http.StatusOK, map[string]interface{}{
		"status": "ready",
	})
}
