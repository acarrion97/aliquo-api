package api

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/acarrion97/aliquo-api/internal/version"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgconn"
)

type handlers struct {
	logger *slog.Logger
	db     *sql.DB
}

func newHandlers(logger *slog.Logger, db *sql.DB) *handlers { return &handlers{logger: logger, db: db} }

func (h *handlers) root(c *gin.Context) {
	writeJSON(c, http.StatusOK, map[string]string{"name": "aliquo-api", "version": version.Version, "docs": "/api/v1"})
}
func (h *handlers) health(c *gin.Context) {
	writeJSON(c, http.StatusOK, map[string]string{"status": "ok"})
}
func (h *handlers) version(c *gin.Context) {
	writeJSON(c, http.StatusOK, map[string]string{"version": version.Version, "commit": version.Commit, "built_at": version.BuiltAt})
}

// Entity definitions keep SQL identifiers server controlled. Request fields are
// allowlisted here so callers cannot write audit columns or inject identifiers.
type entity struct {
	table, id string
	fields    []string
}

var entities = map[string]entity{
	"empresas":            {"empresas", "empresa_id", []string{"nombre_comercial", "razon_social", "ruc", "estado"}},
	"comunidades":         {"comunidades", "comunidad_id", []string{"nombre", "ruc", "razon_social", "dia_vencimiento_defecto", "zona_horaria", "mora_habilitada", "empresa_id", "estado"}},
	"usuarios":            {"usuarios", "usuario_id", []string{"nombre_usuario", "email", "password_temporal_hasta", "empresa_id", "persona_id", "estado"}},
	"personas":            {"personas", "persona_id", []string{"nombres", "apellidos", "genero", "tipo_identificacion", "numero_identificacion", "email", "empresa_id", "telefono", "estado"}},
	"unidades":            {"unidades", "unidad_id", []string{"nombre", "codigo", "tipo", "monto_base", "comunidad_id", "dia_vencimiento", "torre_bloque", "estado"}},
	"roles":               {"roles", "rol_id", []string{"nombre", "estado"}},
	"permisos":            {"permisos", "permiso_id", []string{"nombre", "estado"}},
	"roles-permisos":      {"roles_permisos", "rol_permiso_id", []string{"rol_id", "permiso_id", "estado"}},
	"membresias":          {"membresias", "membresia_id", []string{"usuario_id", "comunidad_id", "rol_id", "estado", "vigente_desde", "vigente_hasta"}},
	"relaciones-unidad":   {"relaciones_unidad", "relacion_unidad_id", []string{"persona_id", "unidad_id", "tipo", "fecha_inicio", "fecha_fin", "es_responsable_pago", "comunidad_id", "puede_invitar", "estado"}},
	"importaciones":       {"importaciones", "importacion_id", []string{"tipo", "adjunto_id", "filas_total", "filas_ok", "filas_error", "comunidad_id", "creado_por", "estado"}},
	"errores-importacion": {"importacion_errores", "importacion_error_id", []string{"fila", "campo", "codigo", "mensaje", "importacion_id"}},
	// Suscripciones SaaS (Documento Maestro v2.3, seccion 10.2).
	"planes-suscripcion":         {"planes_suscripcion", "plan_suscripcion_id", []string{"nombre", "precio", "periodo_pago", "limite_unidad", "limite_garitas", "limite_mensual_de_qr", "limite_notification", "estado", "version", "codigo_plan"}},
	"caracteristicas":            {"caracteristicas", "caracteristica_id", []string{"codigo", "nombre", "unidad_medida", "estado"}},
	"caracteristicas-planes":     {"caracteristicas_planes", "caracteristica_plan_id", []string{"habilitado", "plan_suscripcion_id", "estado", "caracteristica_id"}},
	"suscripciones":              {"suscripciones", "suscripcion_id", []string{"fecha_inicio", "fecha_fin", "empresa_id", "comunidad_id", "estado_de_facturacion", "estado", "plan_suscripcion_id", "precio_contratado"}},
	"suscripciones-complementos": {"suscripciones_complementos", "suscripcion_complemento_id", []string{"suscripcion_id", "comunidad_id", "codigo_modulo", "limite_garitas", "limite_qr_mensual", "precio_mensual", "fecha_inicio", "fecha_fin", "estado"}},
	"facturas-suscripcion":       {"facturas_suscripcion", "factura_suscripcion_id", []string{"suscripcion_id", "periodo", "monto", "fecha_vencimiento", "estado", "clave_idempotencia"}},
	"pagos-suscripcion":          {"pagos_suscripcion", "pago_suscripcion_id", []string{"factura_suscripcion_id", "monto", "referencia", "estado", "clave_idempotencia", "fecha_pago", "confirmado_por", "fecha_confirmacion"}},
	// Cobranzas (Documento Maestro v2.3, seccion 10.3).
	"conceptos-cobro":    {"conceptos_cobro", "concepto_id", []string{"comunidad_id", "codigo", "nombre", "tipo", "estado"}},
	"tarifas":            {"tarifas", "tarifa_id", []string{"nombre", "monto", "frecuencia", "dia_vencimiento", "comunidad_id", "vigencia_desde", "vigencia_hasta", "estado", "concepto_id", "unidad_id"}},
	"cuentas-receptoras": {"cuentas_receptoras", "cuenta_receptora_id", []string{"banco", "tipo_cuenta", "numero_cuenta", "titular", "identificacion_titular", "comunidad_id", "estado"}},
	"emisiones-periodos": {"emisiones_periodos", "emision_periodo_id", []string{"comunidad_id", "periodo", "cargos_generados", "ejecutada_por", "fecha_ejecucion", "estado"}},
	"cargos":             {"cargos", "cargo_id", []string{"periodo", "monto", "fecha_vencimiento", "tarifa_id", "unidad_id", "tipo", "fecha_emision", "comunidad_id", "emision_periodo_id", "estado", "clave_idempotencia", "responsable_persona_id", "concepto_id"}},
	"ajustes-de-cargos":  {"ajustes_de_cargos", "ajuste_cargo_id", []string{"tipo_ajuste", "monto", "razon", "cargo_id", "creado_por", "comunidad_id", "estado"}},
	"pagos":              {"pagos", "pago_id", []string{"monto", "metodo_pago", "referencia", "fecha_confirmacion", "comunidad_id", "unidad_id", "reportado_por", "revisado_por", "fecha_reporte", "fecha_revision", "cuenta_receptora_id", "clave_idempotencia", "estado", "motivo_rechazo", "fecha_pago", "reversa_de_id"}},
	"creditos-unidades":  {"creditos_unidades", "credito_unidad_id", []string{"unidad_id", "monto_original", "saldo", "comunidad_id", "pago_id", "estado", "clave_idempotencia"}},
	"asignaciones-pagos": {"asignaciones_pagos", "asignacion_pago_id", []string{"monto", "pago_id", "cargo_id", "credito_unidad_id", "comunidad_id", "estado", "reversa_de_id", "clave_idempotencia"}},
	"pagos-eventos":      {"pagos_eventos", "pago_evento_id", []string{"pago_id", "estado_anterior", "estado_nuevo", "actor_id", "motivo", "comunidad_id"}},
	// ALIQUO Access (Documento Maestro v2.3, seccion 10.4).
	"visitantes":             {"visitantes", "visitante_id", []string{"nombres", "apellidos", "tipo_visitante", "telefono_contacto", "numero_identificacion", "tipo_identificacion", "comunidad_id", "estado"}},
	"invitaciones":           {"invitaciones", "invitacion_id", []string{"validez_inicio", "validez_final", "usuario_id", "unidad_id", "comunidad_id", "visitante_id", "tipo_invitacion", "motivo", "relacion_unidad_id", "clave_idempotencia", "estado"}},
	"credenciales-qr":        {"credenciales_qr", "credencial_qr_id", []string{"token_hash", "fecha_expiracion", "usos_consumidos", "limite_usos", "invitacion_id", "revocado_en", "comunidad_id", "estado"}},
	"eventos-de-acceso":      {"eventos_de_acceso", "evento_acceso_id", []string{"tipo_evento", "resultado", "razon", "fecha_ocurrencia", "invitacion_id", "punto_acceso_id", "guardia_usuario_id", "dispositivo_acceso_id", "comunidad_id", "credencial_qr_id", "evento_origen_id", "sesion_dispositivo_id", "unidad_id", "clave_idempotencia", "identidad_verificada"}},
	"movimientos-cupos":      {"movimientos_cupos", "movimiento_cupo_id", []string{"comunidad_id", "persona_id", "invitacion_id", "periodo", "delta", "motivo", "creado_por", "cupo_invitacion_id", "clave_idempotencia"}},
	"puntos-acceso":          {"puntos_acceso", "punto_acceso_id", []string{"nombre", "tipo", "direccion", "comunidad_id", "estado"}},
	"dispositivos-acceso":    {"dispositivos_acceso", "dispositivo_acceso_id", []string{"codigo", "nombre", "punto_acceso_id", "comunidad_id", "revocado_en", "ultima_conexion", "estado"}},
	"guardias-puntos-acceso": {"guardias_puntos_acceso", "guardia_punto_acceso_id", []string{"comunidad_id", "usuario_id", "punto_acceso_id", "vigente_desde", "vigente_hasta", "estado"}},
	"sesiones-dispositivos":  {"sesiones_dispositivos", "sesion_dispositivo_id", []string{"dispositivo_acceso_id", "comunidad_id", "usuario_id", "inicio", "fin", "ip", "user_agent", "motivo_cierre", "estado"}},
	"media-acceso":           {"media_acceso", "media_acceso_id", []string{"tipo_archivo", "conservar_hasta", "evento_acceso_id", "adjunto_id", "comunidad_id", "estado"}},
	"cupos-invitaciones":     {"cupos_invitaciones", "cupo_invitacion_id", []string{"comunidad_id", "persona_id", "tipo_invitacion", "limite_mensual", "permite_excepcion", "vigente_desde", "vigente_hasta", "estado"}},
	// Documentos y soporte (Documento Maestro v2.3, seccion 10.5).
	"documentos":          {"documentos", "documento_id", []string{"titulo", "tipo", "visibilidad", "comunidad_id", "unidad_id", "persona_id", "vigente_desde", "vigente_hasta", "estado"}},
	"adjuntos":            {"adjuntos", "adjunto_id", []string{"storage_path", "mime_type", "tamanio", "documento_id", "comunidad_id", "checksum", "estado_escaneo", "subido_por", "pago_id", "conservar_hasta", "estado"}},
	"permisos-documentos": {"permisos_documentos", "permiso_documento_id", []string{"comunidad_id", "documento_id", "persona_id", "otorgado_por", "vigente_desde", "vigente_hasta"}},
	"tickets":             {"tickets", "ticket_id", []string{"comunidad_id", "solicitante_id", "responsable_id", "prioridad", "unidad_id", "categoria", "titulo", "descripcion", "estado"}},
	"tickets-eventos":     {"tickets_eventos", "ticket_evento_id", []string{"fecha_incidencia", "descripcion", "usuario_id", "ticket_id", "comunidad_id"}},
	"adjuntos-tickets":    {"adjuntos_tickets", "adjunto_ticket_id", []string{"comunidad_id", "ticket_id", "adjunto_id"}},
	// Comunicaciones y auditoria (Documento Maestro v2.3, seccion 10.6).
	"auditorias-eventos":             {"auditorias_eventos", "auditoria_evento_id", []string{"comunidad_id", "actor_id", "entidad_id", "accion", "metadata", "entidad_tipo", "ip", "fecha_auditoria"}},
	"plantillas-notificacion":        {"plantillas_notificacion", "plantilla_notificacion_id", []string{"codigo", "canal", "asunto", "cuerpo", "comunidad_id", "estado"}},
	"notificaciones":                 {"notificaciones", "notificacion_id", []string{"titulo", "tipo", "cuerpo", "comunidad_id", "plantilla_notificacion_id", "programada_para", "estado", "clave_idempotencia"}},
	"deliveries-notificaciones":      {"deliveries_notificaciones", "delivery_notificacion_id", []string{"canal", "error", "notificacion_id", "persona_id", "enviado_en", "destinatario", "provider_message_id", "comunidad_id", "estado"}},
	"consentimientos-notificaciones": {"consentimientos_notificaciones", "consentimiento_notificacion_id", []string{"comunidad_id", "persona_id", "canal", "otorgado", "fuente", "fecha_registro"}},
}

func (h *handlers) list(c *gin.Context) {
	e, ok := routeEntity(c)
	if !ok {
		return
	}
	slug := c.Param("entity")
	ac, ok := h.accessFor(c)
	if !ok {
		return
	}
	// Autorizacion y aislamiento por comunidad en servidor: el filtro no
	// depende de lo que la interfaz muestre (P0).
	scope := readScope(e, slug, "read", ac)
	if scope.deny {
		writeJSON(c, http.StatusOK, map[string]any{"data": []map[string]any{}})
		return
	}
	orderBy := e.id
	if e.table == "auditorias_eventos" {
		orderBy = "fecha_auditoria DESC, auditoria_evento_id DESC"
	}
	query := "SELECT * FROM " + e.table
	where, args := scope.fragment(1)
	if where != "" {
		query += " WHERE " + where
	}
	query += " ORDER BY " + orderBy
	rows, err := h.db.QueryContext(c.Request.Context(), query, args...)
	if err != nil {
		h.fail(c, "list "+e.table, err)
		return
	}
	defer rows.Close()
	cols, err := rows.Columns()
	if err != nil {
		h.fail(c, "list "+e.table, err)
		return
	}
	data := make([]map[string]any, 0)
	for rows.Next() {
		row, err := scanRow(rows, cols)
		if err != nil {
			h.fail(c, "list "+e.table, err)
			return
		}
		data = append(data, row)
	}
	if err := rows.Err(); err != nil {
		h.fail(c, "list "+e.table, err)
		return
	}
	writeJSON(c, http.StatusOK, map[string]any{"data": data})
}
func (h *handlers) get(c *gin.Context) {
	e, ok := routeEntity(c)
	if !ok {
		return
	}
	slug := c.Param("entity")
	ac, ok := h.accessFor(c)
	if !ok {
		return
	}
	scope := readScope(e, slug, "read", ac)
	if scope.deny {
		writeError(c, http.StatusNotFound, "not_found", "resource not found")
		return
	}
	query := "SELECT * FROM " + e.table + " WHERE " + e.id + " = $1"
	where, scopeArgs := scope.fragment(2)
	if where != "" {
		query += " AND " + where
	}
	rows, err := h.db.QueryContext(c.Request.Context(), query, append([]any{c.Param("id")}, scopeArgs...)...)
	if err != nil {
		h.fail(c, "get "+e.table, err)
		return
	}
	defer rows.Close()
	cols, err := rows.Columns()
	if err != nil {
		h.fail(c, "get "+e.table, err)
		return
	}
	if !rows.Next() {
		if err = rows.Err(); err != nil {
			h.fail(c, "get "+e.table, err)
		} else {
			writeError(c, http.StatusNotFound, "not_found", "resource not found")
		}
		return
	}
	row, err := scanRow(rows, cols)
	if err != nil {
		h.fail(c, "get "+e.table, err)
		return
	}
	writeJSON(c, http.StatusOK, row)
}
func (h *handlers) create(c *gin.Context) {
	e, ok := routeEntity(c)
	if !ok {
		return
	}
	if isAppendOnly(e.table) {
		writeError(c, http.StatusMethodNotAllowed, "method_not_allowed", "event records are generated by the server")
		return
	}
	values, err := decodeFields(c, e)
	if err != nil {
		writeError(c, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	if len(values) == 0 {
		writeError(c, http.StatusUnprocessableEntity, "validation_error", "at least one field is required")
		return
	}
	if err := requireFields(e, values); err != nil {
		writeError(c, http.StatusUnprocessableEntity, "validation_error", err.Error())
		return
	}
	if e.table == "invitaciones" && values["estado"] != "vigente" {
		writeError(c, http.StatusUnprocessableEntity, "validation_error", "new invitations must start as vigente")
		return
	}
	if e.table == "pagos" && values["estado"] != "reportado" {
		writeError(c, http.StatusUnprocessableEntity, "validation_error", "new payments must start as reportado")
		return
	}
	// Autorizacion antes de escribir: rol con permiso de alta y ambito de
	// comunidad/empresa del registro que se va a crear (P0).
	slug := c.Param("entity")
	ac, ok := h.accessFor(c)
	if !ok {
		return
	}
	if ac != nil && !ac.isSuperadmin() {
		for _, field := range []string{
			"creado_por", "reportado_por", "revisado_por",
			"confirmado_por", "ejecutada_por", "actor_id",
		} {
			if entityHasField(e, field) {
				values[field] = ac.actorID
			}
		}
	}
	if e.table == "invitaciones" && ac != nil {
		// La identidad emisora y la comunidad activa son datos del contexto
		// autenticado, no campos que el cliente pueda alterar.
		values["usuario_id"] = ac.actorID
	}

	if err := checkCreateScope(e, slug, values, ac); err != nil {
		if errors.Is(err, errForbiddenCommunity) {
			writeError(c, http.StatusForbidden, "forbidden",
				"the record does not belong to one of your communities")
		} else {
			writeError(c, http.StatusForbidden, "forbidden",
				"the role is not allowed to create this resource")
		}
		return
	}
	if e.table == "invitaciones" && !h.authorizeInvitationCreate(c, values, ac) {
		return
	}
	if e.table == "pagos" {
		allowed := map[string]bool{
			"monto": true, "metodo_pago": true, "referencia": true, "fecha_pago": true,
			"comunidad_id": true, "unidad_id": true, "reportado_por": true,
			"fecha_reporte": true, "cuenta_receptora_id": true, "clave_idempotencia": true,
			"estado": true,
		}
		for field := range values {
			if field != e.id && !allowed[field] {
				writeError(c, http.StatusUnprocessableEntity, "validation_error", "payment lifecycle fields are managed by the server")
				return
			}
		}
		h.createPayment(c, e, values)
		return
	}
	id := values[e.id]
	delete(values, e.id)
	if queryID := strings.TrimSpace(c.Query("id")); queryID != "" {
		id = queryID
	}
	cols, args, err := orderedFields(values)
	if err != nil {
		writeError(c, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	placeholders := make([]string, len(args))
	for i := range args {
		placeholders[i] = fmt.Sprintf("$%d", i+1)
	}
	statement := "INSERT INTO " + e.table + " (" + strings.Join(cols, ", ") + ") VALUES (" + strings.Join(placeholders, ", ") + ") RETURNING " + e.id
	if len(cols) == 0 {
		statement = "INSERT INTO " + e.table + " DEFAULT VALUES RETURNING " + e.id
	}
	if id != nil {
		cols = append(cols, e.id)
		args = append(args, id)
		placeholders = append(placeholders, fmt.Sprintf("$%d", len(args)))
		statement = "INSERT INTO " + e.table + " (" + strings.Join(cols, ", ") + ") VALUES (" + strings.Join(placeholders, ", ") + ") RETURNING " + e.id
	}
	var createdID any
	err = h.db.QueryRowContext(c.Request.Context(), statement, args...).Scan(&createdID)
	if err != nil {
		h.writeEntityError(c, "create "+e.table, err)
		return
	}
	c.Header("Location", c.Request.URL.Path+"/"+fmt.Sprint(createdID))
	values[e.id] = createdID
	h.recordAudit(c, e, "crear_"+e.table, createdID, values)
	writeJSON(c, http.StatusCreated, map[string]any{"data": values})
}

func entityHasField(e entity, field string) bool {
	for _, allowed := range e.fields {
		if allowed == field {
			return true
		}
	}
	return false
}

func (h *handlers) createPayment(c *gin.Context, e entity, values map[string]any) {
	email := strings.TrimSpace(c.GetString("auth.email"))
	if email == "" {
		writeError(c, http.StatusForbidden, "actor_not_found", "authenticated user is not linked to an ALIQUO account")
		return
	}
	if h.db == nil {
		writeError(c, http.StatusInternalServerError, "database_unavailable", "database is not available")
		return
	}

	tx, err := h.db.BeginTx(c.Request.Context(), nil)
	if err != nil {
		h.fail(c, "begin payment report", err)
		return
	}
	defer func() { _ = tx.Rollback() }()

	var actorID int64
	if err := tx.QueryRowContext(
		c.Request.Context(),
		"SELECT usuario_id FROM usuarios WHERE lower(email) = lower($1) LIMIT 1",
		email,
	).Scan(&actorID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(c, http.StatusForbidden, "actor_not_found", "authenticated user is not linked to an ALIQUO account")
			return
		}
		h.fail(c, "resolve payment reporter", err)
		return
	}
	reportedBy, err := strconv.ParseInt(fmt.Sprint(values["reportado_por"]), 10, 64)
	if err != nil || reportedBy != actorID {
		writeError(c, http.StatusForbidden, "actor_mismatch", "reportado_por must match the authenticated user")
		return
	}

	id := values[e.id]
	delete(values, e.id)
	if queryID := strings.TrimSpace(c.Query("id")); queryID != "" {
		id = queryID
	}
	cols, args, err := orderedFields(values)
	if err != nil {
		writeError(c, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	placeholders := make([]string, len(args))
	for i := range args {
		placeholders[i] = fmt.Sprintf("$%d", i+1)
	}
	statement := "INSERT INTO pagos (" + strings.Join(cols, ", ") + ") VALUES (" + strings.Join(placeholders, ", ") + ") RETURNING pago_id"
	if id != nil {
		cols = append(cols, e.id)
		args = append(args, id)
		placeholders = append(placeholders, fmt.Sprintf("$%d", len(args)))
		statement = "INSERT INTO pagos (" + strings.Join(cols, ", ") + ") VALUES (" + strings.Join(placeholders, ", ") + ") RETURNING pago_id"
	}
	var createdID any
	if err := tx.QueryRowContext(c.Request.Context(), statement, args...).Scan(&createdID); err != nil {
		h.writeEntityError(c, "create pagos", err)
		return
	}
	if _, err := tx.ExecContext(
		c.Request.Context(),
		"INSERT INTO pagos_eventos (pago_id, estado_anterior, estado_nuevo, actor_id, motivo, comunidad_id) VALUES ($1, NULL, 'reportado', $2, NULL, $3)",
		createdID, actorID, values["comunidad_id"],
	); err != nil {
		h.writeEntityError(c, "record initial payment status", err)
		return
	}
	if err := tx.Commit(); err != nil {
		h.fail(c, "commit payment report", err)
		return
	}

	c.Header("Location", c.Request.URL.Path+"/"+fmt.Sprint(createdID))
	values[e.id] = createdID
	h.recordAudit(c, e, "crear_pagos", createdID, values)
	writeJSON(c, http.StatusCreated, map[string]any{"data": values})
}

func (h *handlers) update(c *gin.Context) {
	e, ok := routeEntity(c)
	if !ok {
		return
	}
	if isAppendOnly(e.table) || isLedgerImmutable(e.table) {
		writeError(c, http.StatusMethodNotAllowed, "method_not_allowed", "event records are immutable")
		return
	}
	if e.table == "invitaciones" {
		writeError(c, http.StatusMethodNotAllowed, "method_not_allowed", "use the invitation revocation workflow")
		return
	}
	values, err := decodeFields(c, e)
	if err != nil {
		writeError(c, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	if len(values) == 0 {
		writeError(c, http.StatusUnprocessableEntity, "validation_error", "at least one field is required")
		return
	}
	if e.table == "pagos" {
		for field := range values {
			if field != "metodo_pago" && field != "referencia" && field != "fecha_pago" {
				writeError(c, http.StatusMethodNotAllowed, "method_not_allowed", "payment records can only be corrected through the supported metadata fields or status transition endpoint")
				return
			}
		}
	}
	slug := c.Param("entity")
	ac, ok := h.accessFor(c)
	if !ok {
		return
	}
	if !ac.can(slug, "update") {
		writeError(c, http.StatusForbidden, "forbidden",
			"the role is not allowed to update this resource")
		return
	}
	scope := readScope(e, slug, "update", ac)
	if scope.deny {
		writeError(c, http.StatusNotFound, "not_found", "resource not found")
		return
	}
	cols, args, err := orderedFields(values)
	if err != nil {
		writeError(c, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	sets := make([]string, len(cols))
	for i, col := range cols {
		sets[i] = fmt.Sprintf("%s = $%d", col, i+1)
	}
	args = append(args, c.Param("id"))
	idIndex := len(args)
	where, scopeArgs := scope.fragment(idIndex + 1)
	args = append(args, scopeArgs...)
	statement := "UPDATE " + e.table + " SET " + strings.Join(sets, ", ") +
		fmt.Sprintf(" WHERE %s = $%d", e.id, idIndex)
	if where != "" {
		statement += " AND " + where
	}
	res, err := h.db.ExecContext(c.Request.Context(), statement, args...)
	if err != nil {
		h.writeEntityError(c, "update "+e.table, err)
		return
	}
	n, err := res.RowsAffected()
	if err != nil {
		h.fail(c, "update "+e.table, err)
		return
	}
	if n == 0 {
		writeError(c, http.StatusNotFound, "not_found", "resource not found")
		return
	}
	h.recordAudit(c, e, "actualizar_"+e.table, c.Param("id"), values)
	writeJSON(c, http.StatusOK, map[string]any{"id": c.Param("id"), "data": values})
}
func (h *handlers) delete(c *gin.Context) {
	e, ok := routeEntity(c)
	if !ok {
		return
	}
	if isAppendOnly(e.table) || isLedgerImmutable(e.table) || e.table == "pagos" || e.table == "invitaciones" {
		writeError(c, http.StatusMethodNotAllowed, "method_not_allowed", "financial and event history cannot be deleted")
		return
	}
	slug := c.Param("entity")
	ac, ok := h.accessFor(c)
	if !ok {
		return
	}
	if !ac.can(slug, "delete") {
		writeError(c, http.StatusForbidden, "forbidden",
			"the role is not allowed to delete this resource")
		return
	}
	scope := readScope(e, slug, "delete", ac)
	if scope.deny {
		writeError(c, http.StatusNotFound, "not_found", "resource not found")
		return
	}
	var deletedValues map[string]any
	if hasField(e, "comunidad_id") {
		var cid sql.NullInt64
		if err := h.db.QueryRowContext(c.Request.Context(), "SELECT comunidad_id FROM "+e.table+" WHERE "+e.id+" = $1", c.Param("id")).Scan(&cid); err == nil && cid.Valid {
			deletedValues = map[string]any{"comunidad_id": cid.Int64}
		}
	}
	where, scopeArgs := scope.fragment(2)
	statement := "DELETE FROM " + e.table + " WHERE " + e.id + " = $1"
	if where != "" {
		statement += " AND " + where
	}
	res, err := h.db.ExecContext(c.Request.Context(), statement, append([]any{c.Param("id")}, scopeArgs...)...)
	if err != nil {
		h.writeEntityError(c, "delete "+e.table, err)
		return
	}
	n, err := res.RowsAffected()
	if err != nil {
		h.fail(c, "delete "+e.table, err)
		return
	}
	if n == 0 {
		writeError(c, http.StatusNotFound, "not_found", "resource not found")
		return
	}
	h.recordAudit(c, e, "eliminar_"+e.table, c.Param("id"), deletedValues)
	c.Status(http.StatusNoContent)
}
func isAppendOnly(table string) bool {
	return table == "auditorias_eventos" ||
		table == "pagos_eventos" ||
		table == "eventos_de_acceso" ||
		table == "sesiones_dispositivos" ||
		table == "credenciales_qr"
}

func isLedgerImmutable(table string) bool {
	return table == "cargos" || table == "asignaciones_pagos" || table == "creditos_unidades"
}

func routeEntity(c *gin.Context) (entity, bool) {
	e, ok := entities[c.Param("entity")]
	if !ok {
		writeError(c, http.StatusNotFound, "not_found", "resource not found")
		return entity{}, false
	}
	return e, true
}
func decodeFields(c *gin.Context, e entity) (map[string]any, error) {
	var input map[string]any
	if err := decodeJSON(c, &input); err != nil {
		return nil, err
	}
	allowed := map[string]bool{}
	for _, f := range e.fields {
		allowed[f] = true
	}
	allowed[e.id] = true
	for k := range input {
		if !allowed[k] {
			return nil, fmt.Errorf("unknown field %q", k)
		}
	}
	return input, nil
}
func requireFields(e entity, values map[string]any) error {
	required := map[string][]string{
		"empresas":            {"nombre_comercial", "razon_social", "ruc", "estado"},
		"comunidades":         {"nombre", "empresa_id", "razon_social", "dia_vencimiento_defecto", "estado", "zona_horaria", "mora_habilitada"},
		"usuarios":            {"nombre_usuario", "email", "empresa_id", "password_temporal_hasta", "persona_id"},
		"personas":            {"nombres", "email", "empresa_id", "tipo_identificacion", "telefono"},
		"unidades":            {"nombre", "codigo", "tipo", "monto_base", "comunidad_id", "torre_bloque", "estado"},
		"roles":               {"nombre", "estado"},
		"permisos":            {"nombre", "estado"},
		"roles_permisos":      {"rol_id", "permiso_id", "estado"},
		"membresias":          {"usuario_id", "comunidad_id", "rol_id", "estado", "vigente_desde"},
		"relaciones_unidad":   {"persona_id", "unidad_id", "tipo", "fecha_fin", "es_responsable_pago", "comunidad_id", "puede_invitar", "estado"},
		"importaciones":       {"comunidad_id", "tipo", "adjunto_id", "filas_total", "filas_ok", "filas_error", "creado_por", "estado"},
		"importacion_errores": {"importacion_id", "fila", "campo", "codigo", "mensaje"},
		// Suscripciones SaaS: requeridos segun el diccionario de datos v2.3.
		"planes_suscripcion":         {"nombre", "precio", "periodo_pago", "limite_unidad", "limite_garitas", "limite_mensual_de_qr", "limite_notification", "estado", "codigo_plan"},
		"caracteristicas":            {"codigo", "nombre", "estado"},
		"caracteristicas_planes":     {"habilitado", "plan_suscripcion_id", "estado", "caracteristica_id"},
		"suscripciones":              {"fecha_inicio", "empresa_id", "comunidad_id", "estado_de_facturacion", "estado", "plan_suscripcion_id", "precio_contratado"},
		"suscripciones_complementos": {"suscripcion_id", "comunidad_id", "codigo_modulo", "limite_garitas", "fecha_inicio", "estado"},
		"facturas_suscripcion":       {"suscripcion_id", "periodo", "monto", "fecha_vencimiento", "estado"},
		"pagos_suscripcion":          {"factura_suscripcion_id", "monto", "estado"},
		// Cobranzas: requeridos segun el diccionario de datos v2.3 (10.3).
		"conceptos_cobro":    {"comunidad_id", "codigo", "nombre", "tipo", "estado"},
		"tarifas":            {"nombre", "monto", "frecuencia", "dia_vencimiento", "comunidad_id", "vigencia_desde", "estado", "concepto_id"},
		"cuentas_receptoras": {"banco", "tipo_cuenta", "numero_cuenta", "titular", "identificacion_titular", "comunidad_id", "estado"},
		"emisiones_periodos": {"comunidad_id", "periodo", "cargos_generados", "ejecutada_por", "estado"},
		"cargos":             {"periodo", "monto", "fecha_vencimiento", "unidad_id", "tipo", "fecha_emision", "comunidad_id", "estado", "concepto_id"},
		"ajustes_de_cargos":  {"tipo_ajuste", "monto", "razon", "cargo_id", "creado_por", "comunidad_id", "estado"},
		"pagos":              {"monto", "metodo_pago", "comunidad_id", "unidad_id", "reportado_por", "fecha_reporte", "cuenta_receptora_id", "estado"},
		"creditos_unidades":  {"unidad_id", "monto_original", "saldo", "comunidad_id", "pago_id", "estado"},
		"asignaciones_pagos": {"monto", "pago_id", "cargo_id", "comunidad_id", "estado"},
		"pagos_eventos":      {"pago_id", "estado_nuevo", "actor_id", "comunidad_id"},
		// ALIQUO Access: requeridos segun el diccionario de datos v2.3 (10.4).
		"visitantes":             {"nombres", "apellidos", "tipo_visitante", "comunidad_id", "estado"},
		"invitaciones":           {"validez_inicio", "validez_final", "usuario_id", "unidad_id", "comunidad_id", "tipo_invitacion", "estado"},
		"credenciales_qr":        {"token_hash", "fecha_expiracion", "usos_consumidos", "limite_usos", "invitacion_id", "comunidad_id", "estado"},
		"eventos_de_acceso":      {"tipo_evento", "resultado", "fecha_ocurrencia", "punto_acceso_id", "guardia_usuario_id", "dispositivo_acceso_id", "comunidad_id", "sesion_dispositivo_id"},
		"movimientos_cupos":      {"comunidad_id", "persona_id", "invitacion_id", "periodo", "delta", "motivo", "creado_por", "cupo_invitacion_id"},
		"puntos_acceso":          {"nombre", "tipo", "direccion", "comunidad_id", "estado"},
		"dispositivos_acceso":    {"codigo", "nombre", "punto_acceso_id", "comunidad_id", "estado"},
		"guardias_puntos_acceso": {"comunidad_id", "usuario_id", "punto_acceso_id", "vigente_desde", "estado"},
		"sesiones_dispositivos":  {"dispositivo_acceso_id", "comunidad_id", "usuario_id", "inicio", "ip", "user_agent", "estado"},
		"media_acceso":           {"tipo_archivo", "conservar_hasta", "evento_acceso_id", "adjunto_id", "comunidad_id", "estado"},
		"cupos_invitaciones":     {"comunidad_id", "limite_mensual", "permite_excepcion", "vigente_desde", "estado"},
		// Documentos y soporte: requeridos segun el diccionario de datos v2.3 (10.5).
		"documentos":          {"titulo", "tipo", "visibilidad", "comunidad_id", "estado"},
		"adjuntos":            {"storage_path", "mime_type", "tamanio", "comunidad_id", "checksum", "estado_escaneo", "subido_por", "estado"},
		"permisos_documentos": {"comunidad_id", "documento_id", "persona_id", "otorgado_por", "vigente_desde"},
		"tickets":             {"comunidad_id", "solicitante_id", "prioridad", "unidad_id", "categoria", "titulo", "descripcion", "estado"},
		"tickets_eventos":     {"fecha_incidencia", "descripcion", "usuario_id", "ticket_id", "comunidad_id"},
		"adjuntos_tickets":    {"comunidad_id", "ticket_id", "adjunto_id"},
		// Comunicaciones y auditoria: requeridos segun el diccionario de datos
		// v2.3 (10.6). comunidad_id, actor_id, entidad_id e ip admiten nulos.
		"auditorias_eventos":             {"accion", "metadata", "entidad_tipo", "fecha_auditoria"},
		"plantillas_notificacion":        {"codigo", "canal", "asunto", "cuerpo", "comunidad_id", "estado"},
		"notificaciones":                 {"titulo", "tipo", "cuerpo", "comunidad_id", "estado"},
		"deliveries_notificaciones":      {"canal", "notificacion_id", "persona_id", "destinatario", "comunidad_id", "estado"},
		"consentimientos_notificaciones": {"comunidad_id", "persona_id", "canal", "otorgado", "fuente", "fecha_registro"},
	}
	for _, f := range required[e.table] {
		if _, ok := values[f]; !ok {
			return fmt.Errorf("%s is required", f)
		}
	}
	return nil
}
func orderedFields(values map[string]any) ([]string, []any, error) {
	keys := make([]string, 0, len(values))
	for k := range values {
		keys = append(keys, k)
	} // stable field order is supplied by the map-independent sort.
	for i := 0; i < len(keys); i++ {
		for j := i + 1; j < len(keys); j++ {
			if keys[j] < keys[i] {
				keys[i], keys[j] = keys[j], keys[i]
			}
		}
	}
	args := make([]any, len(keys))
	for i, k := range keys {
		args[i] = values[k]
	}
	return keys, args, nil
}
func scanRow(rows *sql.Rows, cols []string) (map[string]any, error) {
	vals := make([]any, len(cols))
	ptrs := make([]any, len(cols))
	for i := range vals {
		ptrs[i] = &vals[i]
	}
	if err := rows.Scan(ptrs...); err != nil {
		return nil, err
	}
	out := make(map[string]any, len(cols))
	for i, k := range cols {
		if b, ok := vals[i].([]byte); ok {
			out[k] = string(b)
		} else {
			out[k] = vals[i]
		}
	}
	return out, nil
}
func (h *handlers) fail(c *gin.Context, op string, err error) {
	h.logger.Error(op, "err", err)
	writeError(c, http.StatusInternalServerError, "internal_error", "failed to "+op)
}
func (h *handlers) writeEntityError(c *gin.Context, op string, err error) {
	var pe *pgconn.PgError
	if errors.As(err, &pe) {
		switch pe.Code {
		case "23505":
			writeError(c, http.StatusConflict, "conflict", "resource already exists")
			return
		case "23503":
			writeError(c, http.StatusBadRequest, "validation_error", "referenced resource does not exist")
			return
		case "23502", "22P02":
			writeError(c, http.StatusUnprocessableEntity, "validation_error", "invalid resource field")
			return
		}
	}
	h.fail(c, op, err)
}

// recordAudit registra de forma automatica e inmutable cada mutacion (crear,
// actualizar, eliminar) en auditorias_eventos (Documento Maestro v2.0, §10/§11).
// Es best-effort para no abortar la operacion principal si falla la bitacora,
// y omite campos sensibles (tokens, contrasenas) segun §15 (Observabilidad).
func (h *handlers) recordAudit(c *gin.Context, e entity, action string, entityID any, values map[string]any) {
	if h.db == nil || e.table == "auditorias_eventos" {
		return
	}

	var comunidadID any
	if values != nil {
		if cid, ok := values["comunidad_id"]; ok && cid != nil {
			comunidadID = cid
		}
	}

	var actorID any
	if email := strings.TrimSpace(c.GetString("auth.email")); email != "" {
		var uid int64
		if err := h.db.QueryRowContext(c.Request.Context(), "SELECT usuario_id FROM usuarios WHERE lower(email) = lower($1) LIMIT 1", email).Scan(&uid); err == nil {
			actorID = uid
		}
	}

	var parsedEntityID any
	switch v := entityID.(type) {
	case int:
		parsedEntityID = int64(v)
	case int64:
		parsedEntityID = v
	case float64:
		parsedEntityID = int64(v)
	case string:
		if idNum, err := strconv.ParseInt(strings.TrimSpace(v), 10, 64); err == nil {
			parsedEntityID = idNum
		}
	}

	if comunidadID == nil && parsedEntityID != nil && hasField(e, "comunidad_id") {
		var cid sql.NullInt64
		if err := h.db.QueryRowContext(c.Request.Context(), "SELECT comunidad_id FROM "+e.table+" WHERE "+e.id+" = $1", parsedEntityID).Scan(&cid); err == nil && cid.Valid {
			comunidadID = cid.Int64
		}
	}

	var clientIP any
	if ip := strings.TrimSpace(c.ClientIP()); ip != "" {
		clientIP = ip
	}

	metaMap := sanitizeAuditValues(values)
	metaBytes, err := json.Marshal(metaMap)
	if err != nil {
		metaBytes = []byte("{}")
	}

	const stmt = `INSERT INTO auditorias_eventos (comunidad_id, actor_id, entidad_id, accion, metadata, entidad_tipo, ip, fecha_auditoria)
		VALUES ($1, $2, $3, $4, $5::jsonb, $6, $7, $8)`
	if _, err := h.db.ExecContext(
		c.Request.Context(),
		stmt,
		comunidadID,
		actorID,
		parsedEntityID,
		action,
		string(metaBytes),
		e.table,
		clientIP,
		time.Now().UTC(),
	); err != nil {
		h.logger.Warn("record audit", "err", err, "accion", action, "entidad_tipo", e.table)
	}
}

func hasField(e entity, field string) bool {
	for _, f := range e.fields {
		if f == field {
			return true
		}
	}
	return false
}

func sanitizeAuditValues(values map[string]any) map[string]any {
	out := make(map[string]any, len(values))
	for k, v := range values {
		lower := strings.ToLower(k)
		if strings.Contains(lower, "token") || strings.Contains(lower, "password") {
			out[k] = "[REDACTED]"
			continue
		}
		out[k] = v
	}
	return out
}

// legacy method names kept for router compatibility.
func (h *handlers) listAlbums(c *gin.Context)  { h.list(c) }
func (h *handlers) getAlbum(c *gin.Context)    { h.get(c) }
func (h *handlers) createAlbum(c *gin.Context) { h.create(c) }
func (h *handlers) updateAlbum(c *gin.Context) { h.update(c) }
func (h *handlers) deleteAlbum(c *gin.Context) { h.delete(c) }
