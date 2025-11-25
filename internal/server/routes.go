package server

import (
	"net/http"

	"github.com/julienschmidt/httprouter"
	httpSwagger "github.com/swaggo/http-swagger"

	_ "go-starter/docs"
)

func (s *Server) registerRoutes() {
	// Swagger UI - serves at /swagger/index.html
	s.router.GET("/swagger/*filepath", s.wrapHandler(httpSwagger.WrapHandler))

	// Health endpoints
	s.router.GET("/health", s.handleHealth)
	s.router.GET("/health/db", s.handleHealthDB)
	s.router.GET("/health/ready", s.handleHealthReady)

	// API v1 routes
	// Add your API routes here, for example:
	// s.router.GET("/api/v1/items", s.handleListItems)
	// s.router.POST("/api/v1/items", s.handleCreateItem)
	// s.router.GET("/api/v1/items/:id", s.handleGetItem)
	// s.router.PUT("/api/v1/items/:id", s.handleUpdateItem)
	// s.router.DELETE("/api/v1/items/:id", s.handleDeleteItem)
}

// wrapHandler converts http.Handler to httprouter.Handle.
func (s *Server) wrapHandler(h http.Handler) httprouter.Handle {
	return func(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
		h.ServeHTTP(w, r)
	}
}
