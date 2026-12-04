package api_test

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/acarrion97/aliquo-api/internal/api"
	"github.com/gin-gonic/gin"
)

func TestHealthEndpoint(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler := api.NewRouter(slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("expected %d, got %d", http.StatusOK, recorder.Code)
	}
}

func TestUnknownEntityReturnsNotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler := api.NewRouter(slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/v1/not-a-resource", nil))
	if recorder.Code != http.StatusNotFound {
		t.Fatalf("expected %d, got %d", http.StatusNotFound, recorder.Code)
	}
}

func TestCreateRejectsUnknownFields(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler := api.NewRouter(slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/empresas", strings.NewReader(`{"nombre_comercial":"Aliquo","extra":true}`))
	req.Header.Set("Content-Type", "application/json")
	handler.ServeHTTP(recorder, req)
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("expected %d, got %d: %s", http.StatusBadRequest, recorder.Code, recorder.Body.String())
	}
}

func TestCreateValidatesRequiredFieldsBeforeDatabaseAccess(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler := api.NewRouter(slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/empresas", strings.NewReader(`{"nombre_comercial":"Aliquo"}`))
	req.Header.Set("Content-Type", "application/json")
	handler.ServeHTTP(recorder, req)
	if recorder.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected %d, got %d: %s", http.StatusUnprocessableEntity, recorder.Code, recorder.Body.String())
	}
}

// --- Suscripciones SaaS (Documento Maestro v2.3, seccion 10.2) ---

func TestSuscripcionesEntitiesAreRegistered(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler := api.NewRouter(slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	entities := []string{
		"planes-suscripcion",
		"caracteristicas",
		"caracteristicas-planes",
		"suscripciones",
		"suscripciones-complementos",
		"facturas-suscripcion",
		"pagos-suscripcion",
	}
	for _, entity := range entities {
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/v1/"+entity, nil))
		// Con db=nil el listado falla al tocar la base: se acepta cualquier
		// respuesta que NO sea 404 (la entidad esta registrada).
		if recorder.Code == http.StatusNotFound {
			t.Errorf("entity %q is not registered: %d", entity, recorder.Code)
		}
	}
}

func TestSuscripcionesCreateRejectsUnknownFields(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler := api.NewRouter(slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	cases := map[string]string{
		"planes-suscripcion":         `{"nombre":"Premium","precio":249.0,"periodo_pago":"mensual","limite_unidad":350,"limite_garitas":1,"limite_mensual_de_qr":500,"limite_notification":1000,"estado":"activo","codigo_plan":"PREM","hack":1}`,
		"suscripciones":              `{"fecha_inicio":"2026-12-01","empresa_id":1,"comunidad_id":1,"estado_de_facturacion":"pendiente","estado":"activo","plan_suscripcion_id":1,"precio_contratado":39.0,"hack":1}`,
		"facturas-suscripcion":       `{"suscripcion_id":1,"periodo":"2026-12-01","monto":39.0,"fecha_vencimiento":"2026-12-10","estado":"pendiente","hack":1}`,
		"pagos-suscripcion":          `{"factura_suscripcion_id":1,"monto":39.0,"estado":"confirmado","hack":1}`,
		"suscripciones-complementos": `{"suscripcion_id":1,"comunidad_id":1,"codigo_modulo":"access","limite_garitas":1,"fecha_inicio":"2026-12-01","estado":"activo","hack":1}`,
	}
	for entity, body := range cases {
		recorder := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/v1/"+entity, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		handler.ServeHTTP(recorder, req)
		if recorder.Code != http.StatusBadRequest {
			t.Errorf("entity %q: expected %d, got %d: %s", entity, http.StatusBadRequest, recorder.Code, recorder.Body.String())
		}
	}
}

func TestSuscripcionesCreateValidatesRequiredFieldsBeforeDatabaseAccess(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler := api.NewRouter(slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	cases := map[string]string{
		// Faltan campos requeridos: valida antes de tocar la base.
		"planes-suscripcion":         `{"nombre":"Premium","estado":"activo"}`,
		"caracteristicas":            `{"nombre":"Garitas"}`,
		"caracteristicas-planes":     `{"habilitado":true}`,
		"suscripciones":              `{"fecha_inicio":"2026-12-01"}`,
		"suscripciones-complementos": `{"codigo_modulo":"access"}`,
		"facturas-suscripcion":       `{"monto":39.0}`,
		"pagos-suscripcion":          `{"monto":39.0}`,
	}
	for entity, body := range cases {
		recorder := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/v1/"+entity, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		handler.ServeHTTP(recorder, req)
		if recorder.Code != http.StatusUnprocessableEntity {
			t.Errorf("entity %q: expected %d, got %d: %s", entity, http.StatusUnprocessableEntity, recorder.Code, recorder.Body.String())
		}
	}
}
