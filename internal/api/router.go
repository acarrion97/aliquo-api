package api

import (
	"database/sql"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
)

// preflightPaths son las rutas públicas que deben responder al preflight
// CORS. Se listan una a una porque Gin no enruta OPTIONS hacia los handlers
// CRUD registrados con GET/POST/PUT/DELETE.
var preflightPaths = []string{
	"/",
	"/healthz",
	"/api/v1/version",
	"/api/v1/:entity",
	"/api/v1/:entity/:id",
}

// NewRouter builds the Gin engine with all routes and middleware.
func NewRouter(logger *slog.Logger, db *sql.DB) *gin.Engine {
	h := newHandlers(logger, db)

	r := gin.New()
	// CORS va primero para cubrir también las respuestas 404 y 405.
	r.Use(withCORS())
	r.Use(withRecovery(logger))
	r.Use(withRequestLogger(logger))

	r.GET("/", h.root)
	r.GET("/healthz", h.health)
	r.GET("/api/v1/version", h.version)
	r.GET("/api/v1/:entity", h.list)
	r.POST("/api/v1/:entity", h.create)
	r.GET("/api/v1/:entity/:id", h.get)
	r.PUT("/api/v1/:entity/:id", h.update)
	r.DELETE("/api/v1/:entity/:id", h.delete)

	for _, p := range preflightPaths {
		r.OPTIONS(p, preflight)
	}

	r.NoRoute(func(c *gin.Context) {
		writeError(c, http.StatusNotFound, "not_found", "route not found")
	})

	return r
}
