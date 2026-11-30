package api

import (
	"database/sql"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
)

// NewRouter builds the Gin engine with all routes and middleware.
func NewRouter(logger *slog.Logger, db *sql.DB) *gin.Engine {
	h := newHandlers(logger, db)

	r := gin.New()
	r.Use(withRecovery(logger))
	r.Use(withRequestLogger(logger))

	r.GET("/", h.root)
	r.GET("/healthz", h.health)
	r.GET("/api/v1/version", h.version)
	r.GET("/api/v1/albums", h.listAlbums)
	r.POST("/api/v1/albums", h.createAlbum)
	r.GET("/api/v1/albums/:id", h.getAlbum)
	r.PUT("/api/v1/albums/:id", h.updateAlbum)
	r.DELETE("/api/v1/albums/:id", h.deleteAlbum)
	r.NoRoute(func(c *gin.Context) {
		writeError(c, http.StatusNotFound, "not_found", "route not found")
	})

	return r
}
