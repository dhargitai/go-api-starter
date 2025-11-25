package server

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/julienschmidt/httprouter"
)

// handleHealth godoc
// @Summary      Health check
// @Description  Returns the health status of the API
// @Tags         health
// @Produce      json
// @Success      200  {object}  map[string]string
// @Router       /health [get]
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	s.respondJSON(w, http.StatusOK, map[string]string{
		"status": "healthy",
	})
}

// handleHealthDB godoc
// @Summary      Database health check
// @Description  Returns the health status of the database connection
// @Tags         health
// @Produce      json
// @Success      200  {object}  map[string]string
// @Failure      503  {object}  shared.ErrorResponse
// @Router       /health/db [get]
func (s *Server) handleHealthDB(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	if err := s.db.Health(ctx); err != nil {
		s.respondError(w, http.StatusServiceUnavailable, "database_unhealthy", err.Error())
		return
	}

	s.respondJSON(w, http.StatusOK, map[string]string{
		"status":   "healthy",
		"database": "connected",
	})
}

// handleHealthReady godoc
// @Summary      Readiness check
// @Description  Returns the readiness status of the API and all dependencies
// @Tags         health
// @Produce      json
// @Success      200  {object}  map[string]string
// @Failure      503  {object}  map[string]string
// @Router       /health/ready [get]
func (s *Server) handleHealthReady(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	checks := map[string]string{
		"status": "ready",
	}

	if err := s.db.Health(ctx); err != nil {
		checks["status"] = "not_ready"
		checks["database"] = "unhealthy"
		s.respondJSON(w, http.StatusServiceUnavailable, checks)
		return
	}
	checks["database"] = "healthy"

	s.respondJSON(w, http.StatusOK, checks)
}

// respondJSON writes a JSON response.
func (s *Server) respondJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		http.Error(w, "failed to encode response", http.StatusInternalServerError)
	}
}

// respondError writes a JSON error response.
func (s *Server) respondError(w http.ResponseWriter, status int, errType, detail string) {
	s.respondJSON(w, status, map[string]string{
		"error":  errType,
		"detail": detail,
	})
}
