package server

import (
	"net/http"
	"time"

	"github.com/julienschmidt/httprouter"

	"go-starter/internal/config"
	"go-starter/internal/database"
)

// Server holds the HTTP server dependencies.
type Server struct {
	cfg    *config.Config
	db     *database.DB
	router *httprouter.Router
}

// New creates a new Server instance.
func New(cfg *config.Config, db *database.DB) *Server {
	s := &Server{
		cfg:    cfg,
		db:     db,
		router: httprouter.New(),
	}
	s.registerRoutes()
	return s
}

// Handler returns the HTTP handler with middleware applied.
func (s *Server) Handler() http.Handler {
	var handler http.Handler = s.router
	handler = s.requestLoggingMiddleware(handler)
	handler = s.corsMiddleware(handler)
	return handler
}

// HTTPServer returns a configured http.Server.
func (s *Server) HTTPServer() *http.Server {
	return &http.Server{
		Addr:         ":" + s.cfg.Port,
		Handler:      s.Handler(),
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}
}
