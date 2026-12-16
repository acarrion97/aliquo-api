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

func TestAccessSessionsCanOnlyBeManagedByGuardWorkflow(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler := api.NewRouter(slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	recorder := httptest.NewRecorder()
	body := `{"dispositivo_acceso_id":1,"comunidad_id":1,"usuario_id":1,"inicio":"2026-12-16T00:00:00Z","ip":"127.0.0.1","user_agent":"test","estado":"activa"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/sesiones-dispositivos", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	handler.ServeHTTP(recorder, req)
	if recorder.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected %d, got %d: %s", http.StatusMethodNotAllowed, recorder.Code, recorder.Body.String())
	}
}

func TestGuardEntryRequiresIdentityVerification(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler := api.NewRouter(slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/guardia/entradas",
		strings.NewReader(`{"sesion_dispositivo_id":1,"credencial_qr_id":1,"identidad_verificada":false}`),
	)
	req.Header.Set("Content-Type", "application/json")
	handler.ServeHTTP(recorder, req)
	if recorder.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected %d, got %d: %s", http.StatusUnprocessableEntity, recorder.Code, recorder.Body.String())
	}
}

func TestPaymentTransitionRequiresRejectionReason(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler := api.NewRouter(slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/pagos/1/estado", strings.NewReader(`{"estado":"rechazado"}`))
	req.Header.Set("Content-Type", "application/json")
	handler.ServeHTTP(recorder, req)
	if recorder.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected %d, got %d: %s", http.StatusUnprocessableEntity, recorder.Code, recorder.Body.String())
	}
}

func TestPaymentStatusCannotBeChangedThroughGenericUpdate(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler := api.NewRouter(slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPut, "/api/v1/pagos/1", strings.NewReader(`{"estado":"confirmado"}`))
	req.Header.Set("Content-Type", "application/json")
	handler.ServeHTTP(recorder, req)
	if recorder.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected %d, got %d: %s", http.StatusMethodNotAllowed, recorder.Code, recorder.Body.String())
	}
}

func TestFinancialPaymentCannotBeDeleted(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler := api.NewRouter(slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodDelete, "/api/v1/pagos/1", nil))
	if recorder.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected %d, got %d: %s", http.StatusMethodNotAllowed, recorder.Code, recorder.Body.String())
	}
}

func TestNewPaymentMustStartAsReported(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler := api.NewRouter(slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	recorder := httptest.NewRecorder()
	body := `{"monto":50,"metodo_pago":"transferencia","comunidad_id":1,"unidad_id":1,"reportado_por":1,"fecha_reporte":"2026-12-01T00:00:00Z","cuenta_receptora_id":1,"estado":"confirmado"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/pagos", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	handler.ServeHTTP(recorder, req)
	if recorder.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected %d, got %d: %s", http.StatusUnprocessableEntity, recorder.Code, recorder.Body.String())
	}
}

func TestNewPaymentCannotSetReviewMetadata(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler := api.NewRouter(slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	recorder := httptest.NewRecorder()
	body := `{"monto":50,"metodo_pago":"transferencia","comunidad_id":1,"unidad_id":1,"reportado_por":1,"revisado_por":2,"fecha_reporte":"2026-12-01T00:00:00Z","cuenta_receptora_id":1,"estado":"reportado"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/pagos", strings.NewReader(body))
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

// --- Cobranzas (Documento Maestro v2.3, seccion 10.3) ---

func TestCobranzasEntitiesAreRegistered(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler := api.NewRouter(slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	entities := []string{
		"conceptos-cobro",
		"tarifas",
		"cuentas-receptoras",
		"emisiones-periodos",
		"cargos",
		"ajustes-de-cargos",
		"pagos",
		"creditos-unidades",
		"asignaciones-pagos",
		"pagos-eventos",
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

func TestCobranzasCreateRejectsUnknownFields(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler := api.NewRouter(slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	cases := map[string]string{
		"conceptos-cobro":    `{"comunidad_id":1,"codigo":"ALQ","nombre":"Alicuota","tipo":"alicuota","estado":"activo","hack":1}`,
		"tarifas":            `{"nombre":"Base","monto":50.0,"frecuencia":"mensual","dia_vencimiento":10,"comunidad_id":1,"vigencia_desde":"2026-01-01","estado":"activo","concepto_id":1,"hack":1}`,
		"cuentas-receptoras": `{"banco":"Banco","tipo_cuenta":"corriente","numero_cuenta":"123","titular":"Titular","identificacion_titular":"123","comunidad_id":1,"estado":"activo","hack":1}`,
		"emisiones-periodos": `{"comunidad_id":1,"periodo":"2026-12-01","cargos_generados":5,"ejecutada_por":1,"estado":"completado","hack":1}`,
		"cargos":             `{"periodo":"2026-12-01","monto":50.0,"fecha_vencimiento":"2026-12-10","unidad_id":1,"tipo":"alicuota","fecha_emision":"2026-12-01","comunidad_id":1,"estado":"pendiente","concepto_id":1,"hack":1}`,
		"ajustes-de-cargos":  `{"tipo_ajuste":"descuento","monto":5.0,"razon":"correccion","cargo_id":1,"creado_por":1,"comunidad_id":1,"estado":"aprobado","hack":1}`,
		"pagos":              `{"monto":50.0,"metodo_pago":"transferencia","comunidad_id":1,"unidad_id":1,"reportado_por":1,"fecha_reporte":"2026-12-01","cuenta_receptora_id":1,"estado":"reportado","hack":1}`,
		"creditos-unidades":  `{"unidad_id":1,"monto_original":10.0,"saldo":10.0,"comunidad_id":1,"pago_id":1,"estado":"activo","hack":1}`,
		"asignaciones-pagos": `{"monto":10.0,"pago_id":1,"cargo_id":1,"comunidad_id":1,"estado":"aplicada","hack":1}`,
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

func TestCobranzasCreateValidatesRequiredFieldsBeforeDatabaseAccess(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler := api.NewRouter(slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	cases := map[string]string{
		// Faltan campos requeridos: valida antes de tocar la base.
		"conceptos-cobro":    `{"codigo":"ALQ"}`,
		"tarifas":            `{"nombre":"Base"}`,
		"cuentas-receptoras": `{"banco":"Banco"}`,
		"emisiones-periodos": `{"periodo":"2026-12-01"}`,
		"cargos":             `{"monto":50.0}`,
		"ajustes-de-cargos":  `{"tipo_ajuste":"descuento"}`,
		"pagos":              `{"monto":50.0}`,
		"creditos-unidades":  `{"saldo":10.0}`,
		"asignaciones-pagos": `{"monto":10.0}`,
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

func TestServerManagedWorkflowRecordsRejectDirectCreation(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler := api.NewRouter(slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	for _, entity := range []string{"pagos-eventos", "credenciales-qr", "eventos-de-acceso"} {
		recorder := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/v1/"+entity, strings.NewReader(`{}`))
		req.Header.Set("Content-Type", "application/json")
		handler.ServeHTTP(recorder, req)
		if recorder.Code != http.StatusMethodNotAllowed {
			t.Errorf("entity %q: expected %d, got %d: %s", entity, http.StatusMethodNotAllowed, recorder.Code, recorder.Body.String())
		}
	}
}

func TestNewInvitationMustStartAsVigente(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler := api.NewRouter(slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	recorder := httptest.NewRecorder()
	body := `{"validez_inicio":"2026-12-01T10:00:00Z","validez_final":"2026-12-01T12:00:00Z","usuario_id":1,"unidad_id":1,"comunidad_id":1,"tipo_invitacion":"puntual","estado":"cancelada"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/invitaciones", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	handler.ServeHTTP(recorder, req)
	if recorder.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected %d, got %d: %s", http.StatusUnprocessableEntity, recorder.Code, recorder.Body.String())
	}
}

// --- ALIQUO Access (Documento Maestro v2.3, seccion 10.4) ---

func TestAccesoEntitiesAreRegistered(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler := api.NewRouter(slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	entities := []string{
		"visitantes",
		"invitaciones",
		"credenciales-qr",
		"eventos-de-acceso",
		"movimientos-cupos",
		"puntos-acceso",
		"dispositivos-acceso",
		"guardias-puntos-acceso",
		"sesiones-dispositivos",
		"media-acceso",
		"cupos-invitaciones",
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

func TestAccesoCreateRejectsUnknownFields(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler := api.NewRouter(slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	cases := map[string]string{
		"visitantes":             `{"nombres":"Ana","apellidos":"Perez","tipo_visitante":"invitado","comunidad_id":1,"estado":"activo","hack":1}`,
		"invitaciones":           `{"validez_inicio":"2026-12-01T10:00:00Z","validez_final":"2026-12-01T12:00:00Z","usuario_id":1,"unidad_id":1,"comunidad_id":1,"tipo_invitacion":"puntual","estado":"activa","hack":1}`,
		"movimientos-cupos":      `{"comunidad_id":1,"persona_id":1,"invitacion_id":1,"periodo":"2026-12-01","delta":-1,"motivo":"emision","creado_por":1,"cupo_invitacion_id":1,"hack":1}`,
		"puntos-acceso":          `{"nombre":"Garita 1","tipo":"principal","direccion":"Av. Principal 100","comunidad_id":1,"estado":"activo","hack":1}`,
		"dispositivos-acceso":    `{"codigo":"DIS-01","nombre":"Scanner","punto_acceso_id":1,"comunidad_id":1,"estado":"activo","hack":1}`,
		"guardias-puntos-acceso": `{"comunidad_id":1,"usuario_id":1,"punto_acceso_id":1,"vigente_desde":"2026-12-01T08:00:00Z","estado":"vigente","hack":1}`,
		"media-acceso":           `{"tipo_archivo":"foto","conservar_hasta":"2027-12-01T00:00:00Z","evento_acceso_id":1,"adjunto_id":1,"comunidad_id":1,"estado":"activo","hack":1}`,
		"cupos-invitaciones":     `{"comunidad_id":1,"limite_mensual":10,"permite_excepcion":true,"vigente_desde":"2026-12-01T00:00:00Z","estado":"vigente","hack":1}`,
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

func TestAccesoCreateValidatesRequiredFieldsBeforeDatabaseAccess(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler := api.NewRouter(slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	cases := map[string]string{
		// Faltan campos requeridos: valida antes de tocar la base.
		"visitantes":             `{"nombres":"Ana"}`,
		"invitaciones":           `{"validez_inicio":"2026-12-01T10:00:00Z"}`,
		"movimientos-cupos":      `{"delta":-1}`,
		"puntos-acceso":          `{"nombre":"Garita 1"}`,
		"dispositivos-acceso":    `{"codigo":"DIS-01"}`,
		"guardias-puntos-acceso": `{"comunidad_id":1}`,
		"media-acceso":           `{"tipo_archivo":"foto"}`,
		"cupos-invitaciones":     `{"comunidad_id":1}`,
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

// --- Documentos y soporte (Documento Maestro v2.3, seccion 10.5) ---

func TestDocumentosSoporteEntitiesAreRegistered(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler := api.NewRouter(slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	entities := []string{
		"documentos",
		"adjuntos",
		"permisos-documentos",
		"tickets",
		"tickets-eventos",
		"adjuntos-tickets",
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

func TestDocumentosSoporteCreateRejectsUnknownFields(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler := api.NewRouter(slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	cases := map[string]string{
		"documentos":          `{"titulo":"Contrato de arriendo","tipo":"contrato","visibilidad":true,"comunidad_id":1,"estado":"activo","hack":1}`,
		"adjuntos":            `{"storage_path":"privada/a.pdf","mime_type":"application/pdf","tamanio":1024,"comunidad_id":1,"checksum":"abc","estado_escaneo":"pendiente","subido_por":1,"estado":"activo","hack":1}`,
		"permisos-documentos": `{"comunidad_id":1,"documento_id":1,"persona_id":1,"otorgado_por":1,"vigente_desde":"2026-12-01T00:00:00Z","hack":1}`,
		"tickets":             `{"comunidad_id":1,"solicitante_id":1,"prioridad":"media","unidad_id":1,"categoria":"mantenimiento","titulo":"Fuga","descripcion":"Fuga en el pasillo","estado":"abierto","hack":1}`,
		"tickets-eventos":     `{"fecha_incidencia":"2026-12-01T10:00:00Z","descripcion":"Visita tecnica","usuario_id":1,"ticket_id":1,"comunidad_id":1,"hack":1}`,
		"adjuntos-tickets":    `{"comunidad_id":1,"ticket_id":1,"adjunto_id":1,"hack":1}`,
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

func TestDocumentosSoporteCreateValidatesRequiredFieldsBeforeDatabaseAccess(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler := api.NewRouter(slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	cases := map[string]string{
		// Faltan campos requeridos: valida antes de tocar la base.
		"documentos":          `{"titulo":"Contrato"}`,
		"adjuntos":            `{"storage_path":"privada/a.pdf"}`,
		"permisos-documentos": `{"comunidad_id":1}`,
		"tickets":             `{"titulo":"Fuga"}`,
		"tickets-eventos":     `{"descripcion":"Visita"}`,
		"adjuntos-tickets":    `{"comunidad_id":1}`,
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

// --- Comunicaciones y auditoria (Documento Maestro v2.3, seccion 10.6) ---

func TestAuditoriaEntitiesAreRegistered(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler := api.NewRouter(slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	entities := []string{
		"auditorias-eventos",
		"plantillas-notificacion",
		"notificaciones",
		"deliveries-notificaciones",
		"consentimientos-notificaciones",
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

func TestAuditoriaCreateRejectsUnknownFields(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler := api.NewRouter(slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	cases := map[string]string{
		"plantillas-notificacion":        `{"codigo":"recordatorio-vencimiento","canal":"correo","asunto":"Su cuota vence pronto","cuerpo":"Hola","comunidad_id":1,"estado":"activa","hack":1}`,
		"notificaciones":                 `{"titulo":"Recordatorio","tipo":"cobranza","cuerpo":"Su cuota vence pronto","comunidad_id":1,"estado":"programada","hack":1}`,
		"deliveries-notificaciones":      `{"canal":"correo","notificacion_id":1,"persona_id":1,"destinatario":"residente@example.com","comunidad_id":1,"estado":"pendiente","hack":1}`,
		"consentimientos-notificaciones": `{"comunidad_id":1,"persona_id":1,"canal":"correo","otorgado":true,"fuente":"portal","fecha_registro":"2026-12-08T10:00:00Z","hack":1}`,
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

func TestAuditoriaCreateValidatesRequiredFieldsBeforeDatabaseAccess(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler := api.NewRouter(slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	cases := map[string]string{
		// Faltan codigo, canal, asunto, cuerpo, comunidad_id y estado.
		"plantillas-notificacion": `{"estado":"activa"}`,
		// Faltan titulo, tipo, cuerpo, comunidad_id y estado.
		"notificaciones": `{"clave_idempotencia":"abc"}`,
		// Faltan canal, notificacion_id, persona_id, destinatario,
		// comunidad_id y estado.
		"deliveries-notificaciones": `{"error":"fallo de red"}`,
		// Faltan comunidad_id, persona_id, canal, fuente y fecha_registro.
		"consentimientos-notificaciones": `{"otorgado":true}`,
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

func TestAuditoriaEventosAreImmutable(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler := api.NewRouter(slog.New(slog.NewTextHandler(io.Discard, nil)), nil)

	postReq := httptest.NewRequest(http.MethodPost, "/api/v1/auditorias-eventos", strings.NewReader(`{"accion":"manual"}`))
	postReq.Header.Set("Content-Type", "application/json")
	postRec := httptest.NewRecorder()
	handler.ServeHTTP(postRec, postReq)
	if postRec.Code != http.StatusMethodNotAllowed {
		t.Errorf("POST auditorias-eventos: expected %d, got %d: %s", http.StatusMethodNotAllowed, postRec.Code, postRec.Body.String())
	}

	putReq := httptest.NewRequest(http.MethodPut, "/api/v1/auditorias-eventos/1", strings.NewReader(`{"accion":"alterado"}`))
	putReq.Header.Set("Content-Type", "application/json")
	putRec := httptest.NewRecorder()
	handler.ServeHTTP(putRec, putReq)
	if putRec.Code != http.StatusMethodNotAllowed {
		t.Errorf("PUT auditorias-eventos: expected %d, got %d: %s", http.StatusMethodNotAllowed, putRec.Code, putRec.Body.String())
	}

	delReq := httptest.NewRequest(http.MethodDelete, "/api/v1/auditorias-eventos/1", nil)
	delRec := httptest.NewRecorder()
	handler.ServeHTTP(delRec, delReq)
	if delRec.Code != http.StatusMethodNotAllowed {
		t.Errorf("DELETE auditorias-eventos: expected %d, got %d: %s", http.StatusMethodNotAllowed, delRec.Code, delRec.Body.String())
	}
}

// --- Emision de QR para compartir (Documento Maestro v2.0, seccion 12) ---

func TestShareQRRouteIsRegistered(t *testing.T) {
	gin.SetMode(gin.TestMode)
	handler := api.NewRouter(slog.New(slog.NewTextHandler(io.Discard, nil)), nil)

	// La ruta solo aplica a invitaciones: cualquier otra entidad -> 404.
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/api/v1/pagos/1/qr", nil))
	if recorder.Code != http.StatusNotFound {
		t.Errorf("non-invitation entity: expected %d, got %d", http.StatusNotFound, recorder.Code)
	}

	// Id no numerico: se rechaza antes de tocar la base -> 400.
	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/api/v1/invitaciones/abc/qr", nil))
	if recorder.Code != http.StatusBadRequest {
		t.Errorf("non-numeric id: expected %d, got %d: %s", http.StatusBadRequest, recorder.Code, recorder.Body.String())
	}

	// Con la entidad correcta la ruta existe (sin base responde el error
	// controlado 500, nunca un 404 de ruta ni un panic).
	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/api/v1/invitaciones/1/qr", nil))
	if recorder.Code != http.StatusInternalServerError {
		t.Errorf("invitation id: expected %d, got %d: %s", http.StatusInternalServerError, recorder.Code, recorder.Body.String())
	}
	if !strings.Contains(recorder.Body.String(), "database_unavailable") {
		t.Errorf("expected controlled database_unavailable error, got: %s", recorder.Body.String())
	}
}
