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
	"/api/v1/personas/buscar-identificacion",
	"/api/v1/pagos/:id/estado",
	"/api/v1/invitaciones/:id/revocar",
	"/api/v1/:entity/:id/qr",
	"/api/v1/importaciones/:id/procesar",
	"/api/v1/integraciones/canales/:canal",
	"/api/v1/integraciones/canales/:canal/prueba",
	"/api/v1/integraciones/google/autorizar",
	"/api/v1/integraciones/google/callback",
	"/qr/validate",
	"/api/v1/guardia/context",
	"/api/v1/guardia/sesiones",
	"/api/v1/guardia/sesiones/:id/cerrar",
	"/api/v1/guardia/escanear",
	"/api/v1/guardia/entradas",
	"/api/v1/guardia/ingresados",
	"/api/v1/guardia/salidas",
}

// NewRouter builds the Gin engine with all routes and middleware.
func NewRouter(logger *slog.Logger, db *sql.DB) *gin.Engine {
	h := newHandlers(logger, db)

	r := gin.New()
	// CORS va primero para cubrir también las respuestas 404 y 405.
	r.Use(withCORS())
	r.Use(withRecovery(logger))
	r.Use(withRequestLogger(logger))

	// Públicas: salud, raíz y versión sin token, para sondas y healthchecks.
	r.GET("/", h.root)
	r.GET("/healthz", h.health)
	r.GET("/api/v1/version", h.version)
	r.GET("/api/v1/integraciones/google/callback", h.googleOAuthCallback)

	// Validación del pase QR sin sesión: la abre el invitado desde el enlace
	// compartido por WhatsApp (v2.0 secciones 08 y 12). Solo consulta el
	// pase presentado; nunca consume usos ni expone otras credenciales.
	r.GET("/qr/validate", h.validateQR)

	// Datos: exige el access token JWT de Supabase Auth (withAuth).
	// El preflight OPTIONS no pasa por aquí porque está registrado en r.
	data := r.Group("/api/v1", withAuth())
	{
		data.GET("/personas/buscar-identificacion", h.lookupPersonByIdentification)
		data.GET("/:entity", h.list)
		data.POST("/:entity", h.create)
		data.GET("/:entity/:id", h.get)
		data.PUT("/:entity/:id", h.update)
		data.DELETE("/:entity/:id", h.delete)
		data.POST("/pagos/:id/estado", h.transitionPayment)
		data.POST("/invitaciones/:id/revocar", h.revokeInvitation)
		data.POST("/importaciones/:id/procesar", h.processImport)
		data.GET("/integraciones/canales/:canal", h.getChannelConfig)
		data.PUT("/integraciones/canales/:canal", h.saveChannelConfig)
		data.POST("/integraciones/canales/:canal/prueba", h.testChannelConfig)
		data.POST("/integraciones/google/autorizar", h.startGoogleOAuth)
		// Emision de QR para compartir (v2.0 seccion 12): solo invitaciones.
		data.POST("/:entity/:id/qr", h.shareQR)
		data.GET("/guardia/context", h.guardContext)
		data.POST("/guardia/sesiones", h.startGuardSession)
		data.POST("/guardia/sesiones/:id/cerrar", h.closeGuardSession)
		data.POST("/guardia/escanear", h.scanGuardQR)
		data.POST("/guardia/entradas", h.confirmGuardEntry)
		data.GET("/guardia/ingresados", h.listGuardInside)
		data.POST("/guardia/salidas", h.recordGuardExit)
	}

	for _, p := range preflightPaths {
		r.OPTIONS(p, preflight)
	}

	r.NoRoute(func(c *gin.Context) {
		writeError(c, http.StatusNotFound, "not_found", "route not found")
	})

	return r
}
