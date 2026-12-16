package api

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type guardSessionRequest struct {
	CommunityID int64 `json:"comunidad_id"`
	DeviceID    int64 `json:"dispositivo_acceso_id"`
}

type guardSessionRef struct {
	ID          int64 `json:"sesion_dispositivo_id"`
	CommunityID int64 `json:"comunidad_id"`
	DeviceID    int64 `json:"dispositivo_acceso_id"`
	PointID     int64 `json:"punto_acceso_id"`
}

type guardScanRequest struct {
	SessionID int64  `json:"sesion_dispositivo_id"`
	Token     string `json:"token"`
}

type guardEntryRequest struct {
	SessionID       int64 `json:"sesion_dispositivo_id"`
	CredentialID    int64 `json:"credencial_qr_id"`
	IdentityChecked bool  `json:"identidad_verificada"`
}

type guardExitRequest struct {
	SessionID    int64 `json:"sesion_dispositivo_id"`
	EntryEventID int64 `json:"evento_entrada_id"`
}

type guardDevice struct {
	ID          int64  `json:"dispositivo_acceso_id"`
	Code        string `json:"codigo"`
	Name        string `json:"nombre"`
	CommunityID int64  `json:"comunidad_id"`
	PointID     int64  `json:"punto_acceso_id"`
	PointName   string `json:"punto_acceso"`
}

type guardInsideVisitor struct {
	EntryEventID int64     `json:"evento_entrada_id"`
	InvitationID int64     `json:"invitacion_id"`
	UnitID       int64     `json:"unidad_id"`
	VisitorName  string    `json:"visitante"`
	UnitName     string    `json:"unidad"`
	EnteredAt    time.Time `json:"fecha_ingreso"`
}

type guardQRResult struct {
	Valid           bool      `json:"valid"`
	Status          string    `json:"estado"`
	Reason          string    `json:"motivo,omitempty"`
	CredentialID    int64     `json:"credencial_qr_id,omitempty"`
	InvitationID    int64     `json:"invitacion_id,omitempty"`
	CommunityID     int64     `json:"-"`
	VisitorName     string    `json:"visitante"`
	UnitID          *int64    `json:"unidad_id,omitempty"`
	UnitName        string    `json:"unidad"`
	InvitationType  string    `json:"tipo_invitacion"`
	InvitationNote  string    `json:"motivo_invitacion,omitempty"`
	ValidFrom       time.Time `json:"validez_inicio"`
	ValidUntil      time.Time `json:"validez_final"`
	UsesConsumed    int64     `json:"usos_consumidos"`
	UsesLimit       int64     `json:"limite_usos"`
	ValidationEvent int64     `json:"evento_validacion"`
}

func (h *handlers) guardContext(c *gin.Context) {
	communityID, err := strconv.ParseInt(strings.TrimSpace(c.Query("comunidad_id")), 10, 64)
	if err != nil || communityID <= 0 {
		writeError(c, http.StatusBadRequest, "invalid_request", "invalid community id")
		return
	}
	if h.db == nil {
		writeError(c, http.StatusInternalServerError, "database_unavailable", "database is not available")
		return
	}
	tx, err := h.db.BeginTx(c.Request.Context(), nil)
	if err != nil {
		h.fail(c, "begin guard context", err)
		return
	}
	defer func() { _ = tx.Rollback() }()
	actorID, ok := resolveGuardActor(c, tx)
	if !ok {
		return
	}
	authorized, err := hasCommunityRole(c.Request.Context(), tx, actorID, communityID, "guardia")
	if err != nil {
		h.fail(c, "authorize guard context", err)
		return
	}
	if !authorized {
		writeError(c, http.StatusForbidden, "forbidden", "an active guard membership is required")
		return
	}

	rows, err := tx.QueryContext(c.Request.Context(), `
		SELECT d.dispositivo_acceso_id, d.codigo, d.nombre, d.comunidad_id,
		       d.punto_acceso_id, p.nombre
		FROM guardias_puntos_acceso g
		JOIN puntos_acceso p ON p.punto_acceso_id = g.punto_acceso_id
		JOIN dispositivos_acceso d ON d.punto_acceso_id = p.punto_acceso_id
		                           AND d.comunidad_id = g.comunidad_id
		WHERE g.usuario_id = $1 AND g.comunidad_id = $2
		  AND lower(g.estado) = 'activo' AND g.vigente_desde <= now()
		  AND (g.vigente_hasta IS NULL OR g.vigente_hasta >= now())
		  AND lower(p.estado) = 'activo'
		  AND lower(d.estado) = 'activo' AND d.revocado_en IS NULL
		ORDER BY p.nombre, d.nombre, d.dispositivo_acceso_id`,
		actorID, communityID,
	)
	if err != nil {
		h.fail(c, "list guard devices", err)
		return
	}
	devices := make([]guardDevice, 0)
	for rows.Next() {
		var device guardDevice
		if err := rows.Scan(
			&device.ID, &device.Code, &device.Name, &device.CommunityID,
			&device.PointID, &device.PointName,
		); err != nil {
			_ = rows.Close()
			h.fail(c, "scan guard device", err)
			return
		}
		devices = append(devices, device)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		h.fail(c, "read guard devices", err)
		return
	}
	if err := rows.Close(); err != nil {
		h.fail(c, "close guard devices", err)
		return
	}

	var activeSession *guardSessionRef
	var current guardSessionRef
	err = tx.QueryRowContext(c.Request.Context(), `
		SELECT s.sesion_dispositivo_id, s.comunidad_id, s.dispositivo_acceso_id,
		       d.punto_acceso_id
		FROM sesiones_dispositivos s
		JOIN dispositivos_acceso d ON d.dispositivo_acceso_id = s.dispositivo_acceso_id
		WHERE s.usuario_id = $1 AND s.comunidad_id = $2
		  AND lower(s.estado) = 'activa' AND s.fin IS NULL
		  AND lower(d.estado) = 'activo' AND d.revocado_en IS NULL
		  AND EXISTS (
		    SELECT 1 FROM guardias_puntos_acceso g
		    WHERE g.usuario_id = s.usuario_id AND g.comunidad_id = s.comunidad_id
		      AND g.punto_acceso_id = d.punto_acceso_id
		      AND lower(g.estado) = 'activo' AND g.vigente_desde <= now()
		      AND (g.vigente_hasta IS NULL OR g.vigente_hasta >= now())
		  )
		ORDER BY s.inicio DESC LIMIT 1`,
		actorID, communityID,
	).Scan(&current.ID, &current.CommunityID, &current.DeviceID, &current.PointID)
	if err == nil {
		activeSession = &current
	} else if !errors.Is(err, sql.ErrNoRows) {
		h.fail(c, "load active guard session", err)
		return
	}

	inside := make([]guardInsideVisitor, 0)
	if activeSession != nil {
		inside, err = listInsideVisitors(c.Request.Context(), tx, communityID)
		if err != nil {
			h.fail(c, "list visitors inside", err)
			return
		}
	}
	if err := tx.Commit(); err != nil {
		h.fail(c, "commit guard context", err)
		return
	}
	writeJSON(c, http.StatusOK, map[string]any{"data": map[string]any{
		"dispositivos": devices, "sesion_activa": activeSession, "ingresados": inside,
	}})
}

func (h *handlers) startGuardSession(c *gin.Context) {
	var input guardSessionRequest
	if err := decodeJSON(c, &input); err != nil {
		writeError(c, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	if input.CommunityID <= 0 || input.DeviceID <= 0 {
		writeError(c, http.StatusUnprocessableEntity, "validation_error", "community and access device are required")
		return
	}
	if h.db == nil {
		writeError(c, http.StatusInternalServerError, "database_unavailable", "database is not available")
		return
	}
	tx, err := h.db.BeginTx(c.Request.Context(), nil)
	if err != nil {
		h.fail(c, "begin guard session", err)
		return
	}
	defer func() { _ = tx.Rollback() }()
	actorID, ok := resolveGuardActor(c, tx)
	if !ok {
		return
	}
	authorized, err := hasCommunityRole(c.Request.Context(), tx, actorID, input.CommunityID, "guardia")
	if err != nil {
		h.fail(c, "authorize guard session", err)
		return
	}
	if !authorized {
		writeError(c, http.StatusForbidden, "forbidden", "an active guard membership is required")
		return
	}

	var session guardSessionRef
	err = tx.QueryRowContext(c.Request.Context(), `
		SELECT d.comunidad_id, d.dispositivo_acceso_id, d.punto_acceso_id
		FROM dispositivos_acceso d
		JOIN puntos_acceso p ON p.punto_acceso_id = d.punto_acceso_id
		WHERE d.dispositivo_acceso_id = $1 AND d.comunidad_id = $2
		  AND lower(d.estado) = 'activo' AND d.revocado_en IS NULL
		  AND lower(p.estado) = 'activo'
		  AND EXISTS (
		    SELECT 1 FROM guardias_puntos_acceso g
		    WHERE g.usuario_id = $3 AND g.comunidad_id = d.comunidad_id
		      AND g.punto_acceso_id = d.punto_acceso_id
		      AND lower(g.estado) = 'activo' AND g.vigente_desde <= now()
		      AND (g.vigente_hasta IS NULL OR g.vigente_hasta >= now())
		  )
		FOR UPDATE OF d`,
		input.DeviceID, input.CommunityID, actorID,
	).Scan(&session.CommunityID, &session.DeviceID, &session.PointID)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(c, http.StatusForbidden, "device_not_assigned", "the access device is not active or assigned to this guard")
		return
	}
	if err != nil {
		h.fail(c, "authorize guard access device", err)
		return
	}

	ip, err := remoteIP(c.Request.RemoteAddr)
	if err != nil {
		writeError(c, http.StatusBadRequest, "invalid_request", "the client IP address is invalid")
		return
	}
	now := time.Now().UTC()
	if _, err := tx.ExecContext(c.Request.Context(), `
		UPDATE sesiones_dispositivos
		SET fin = $1, motivo_cierre = 'relevo', estado = 'cerrada', fecha_modificacion = $1
		WHERE dispositivo_acceso_id = $2 AND fin IS NULL AND lower(estado) = 'activa'`,
		now, session.DeviceID,
	); err != nil {
		h.writeEntityError(c, "close previous access device sessions", err)
		return
	}
	err = tx.QueryRowContext(c.Request.Context(), `
		INSERT INTO sesiones_dispositivos
		  (dispositivo_acceso_id, comunidad_id, usuario_id, inicio, ip, user_agent, estado)
		VALUES ($1, $2, $3, $4, $5, $6, 'activa')
		RETURNING sesion_dispositivo_id`,
		session.DeviceID, session.CommunityID, actorID, now, ip, truncateRunes(c.Request.UserAgent(), 255),
	).Scan(&session.ID)
	if err != nil {
		h.writeEntityError(c, "create guard device session", err)
		return
	}
	if _, err := tx.ExecContext(c.Request.Context(),
		"UPDATE dispositivos_acceso SET ultima_conexion = $1, fecha_modificacion = $1 WHERE dispositivo_acceso_id = $2",
		now, session.DeviceID,
	); err != nil {
		h.writeEntityError(c, "update access device connection", err)
		return
	}
	if err := tx.Commit(); err != nil {
		h.fail(c, "commit guard session", err)
		return
	}
	writeJSON(c, http.StatusCreated, map[string]any{"data": session})
}

func (h *handlers) closeGuardSession(c *gin.Context) {
	sessionID, err := strconv.ParseInt(strings.TrimSpace(c.Param("id")), 10, 64)
	if err != nil || sessionID <= 0 {
		writeError(c, http.StatusBadRequest, "invalid_request", "invalid guard session id")
		return
	}
	if h.db == nil {
		writeError(c, http.StatusInternalServerError, "database_unavailable", "database is not available")
		return
	}
	tx, err := h.db.BeginTx(c.Request.Context(), nil)
	if err != nil {
		h.fail(c, "begin guard session close", err)
		return
	}
	defer func() { _ = tx.Rollback() }()
	actorID, ok := resolveGuardActor(c, tx)
	if !ok {
		return
	}
	now := time.Now().UTC()
	result, err := tx.ExecContext(c.Request.Context(), `
		UPDATE sesiones_dispositivos
		SET fin = $1, motivo_cierre = 'cierre_guardia', estado = 'cerrada', fecha_modificacion = $1
		WHERE sesion_dispositivo_id = $2 AND usuario_id = $3
		  AND fin IS NULL AND lower(estado) = 'activa'`,
		now, sessionID, actorID,
	)
	if err != nil {
		h.writeEntityError(c, "close guard device session", err)
		return
	}
	affected, err := result.RowsAffected()
	if err != nil {
		h.fail(c, "confirm guard session close", err)
		return
	}
	if affected == 0 {
		writeError(c, http.StatusConflict, "session_not_active", "the guard session is not active or does not belong to this user")
		return
	}
	if err := tx.Commit(); err != nil {
		h.fail(c, "commit guard session close", err)
		return
	}
	writeJSON(c, http.StatusOK, map[string]any{"sesion_dispositivo_id": sessionID, "estado": "cerrada"})
}

func (h *handlers) scanGuardQR(c *gin.Context) {
	var input guardScanRequest
	if err := decodeJSON(c, &input); err != nil {
		writeError(c, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	input.Token = strings.TrimSpace(input.Token)
	if input.SessionID <= 0 || input.Token == "" {
		writeError(c, http.StatusUnprocessableEntity, "validation_error", "active guard session and QR token are required")
		return
	}
	if h.db == nil {
		writeError(c, http.StatusInternalServerError, "database_unavailable", "database is not available")
		return
	}
	tx, err := h.db.BeginTx(c.Request.Context(), nil)
	if err != nil {
		h.fail(c, "begin guard QR scan", err)
		return
	}
	defer func() { _ = tx.Rollback() }()
	actorID, ok := resolveGuardActor(c, tx)
	if !ok {
		return
	}
	session, ok := loadGuardSession(c, tx, actorID, input.SessionID)
	if !ok {
		return
	}
	authorized, err := hasCommunityRole(c.Request.Context(), tx, actorID, session.CommunityID, "guardia")
	if err != nil {
		h.fail(c, "authorize guard QR scan", err)
		return
	}
	if !authorized {
		writeError(c, http.StatusForbidden, "forbidden", "an active guard membership is required")
		return
	}
	result, err := lookupGuardQR(c.Request.Context(), tx, input.Token)
	if err != nil {
		h.fail(c, "look up scanned QR", err)
		return
	}
	result = guardResultForCommunity(result, session.CommunityID)
	eventResult := "invalida"
	if result.Valid {
		eventResult = "valida"
	}
	eventID, err := insertGuardEvent(c.Request.Context(), tx, session, actorID, "validacion", eventResult,
		nullableReason(result.Reason), intPtr(result.InvitationID), intPtr(result.CredentialID),
		result.UnitID, nil, nil)
	if err != nil {
		h.writeEntityError(c, "record QR validation event", err)
		return
	}
	result.ValidationEvent = eventID
	if err := tx.Commit(); err != nil {
		h.fail(c, "commit guard QR scan", err)
		return
	}
	writeJSON(c, http.StatusOK, map[string]any{"data": result})
}

func (h *handlers) confirmGuardEntry(c *gin.Context) {
	var input guardEntryRequest
	if err := decodeJSON(c, &input); err != nil {
		writeError(c, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	if input.SessionID <= 0 || input.CredentialID <= 0 || !input.IdentityChecked {
		writeError(c, http.StatusUnprocessableEntity, "identity_check_required", "verify the visitor's identity before confirming entry")
		return
	}
	if h.db == nil {
		writeError(c, http.StatusInternalServerError, "database_unavailable", "database is not available")
		return
	}
	tx, err := h.db.BeginTx(c.Request.Context(), nil)
	if err != nil {
		h.fail(c, "begin guard entry", err)
		return
	}
	defer func() { _ = tx.Rollback() }()
	actorID, ok := resolveGuardActor(c, tx)
	if !ok {
		return
	}
	session, ok := loadGuardSession(c, tx, actorID, input.SessionID)
	if !ok {
		return
	}
	authorized, err := hasCommunityRole(c.Request.Context(), tx, actorID, session.CommunityID, "guardia")
	if err != nil {
		h.fail(c, "authorize guard entry", err)
		return
	}
	if !authorized {
		writeError(c, http.StatusForbidden, "forbidden", "an active guard membership is required")
		return
	}
	credential, err := loadGuardCredentialByID(c.Request.Context(), tx, input.CredentialID)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(c, http.StatusConflict, "pass_not_valid", "the QR pass is no longer valid")
		return
	}
	if err != nil {
		h.fail(c, "reload QR before entry", err)
		return
	}
	result := credential.result(time.Now().UTC())
	result = guardResultForCommunity(result, session.CommunityID)
	if !result.Valid {
		writeJSON(c, http.StatusConflict, map[string]any{"data": result})
		return
	}
	now := time.Now().UTC()
	if _, err := tx.ExecContext(c.Request.Context(), `
		UPDATE credenciales_qr
		SET usos_consumidos = usos_consumidos + 1, fecha_modificacion = $1
		WHERE credencial_qr_id = $2`,
		now, credential.ID,
	); err != nil {
		h.writeEntityError(c, "consume QR for guard entry", err)
		return
	}
	eventID, err := insertGuardEvent(c.Request.Context(), tx, session, actorID, "entrada", "permitida", nil,
		intPtr(credential.InvitationID), intPtr(credential.ID), intPtr(credential.UnitID), nil, boolPtr(true))
	if err != nil {
		h.writeEntityError(c, "record guard entry", err)
		return
	}
	if err := tx.Commit(); err != nil {
		h.fail(c, "commit guard entry", err)
		return
	}
	writeJSON(c, http.StatusCreated, map[string]any{
		"data": map[string]any{"evento_acceso_id": eventID, "resultado": "permitida", "fecha_ocurrencia": now},
	})
}

func (h *handlers) listGuardInside(c *gin.Context) {
	sessionID, err := strconv.ParseInt(strings.TrimSpace(c.Query("sesion_dispositivo_id")), 10, 64)
	if err != nil || sessionID <= 0 {
		writeError(c, http.StatusBadRequest, "invalid_request", "invalid guard session id")
		return
	}
	if h.db == nil {
		writeError(c, http.StatusInternalServerError, "database_unavailable", "database is not available")
		return
	}
	tx, err := h.db.BeginTx(c.Request.Context(), nil)
	if err != nil {
		h.fail(c, "begin inside visitor list", err)
		return
	}
	defer func() { _ = tx.Rollback() }()
	actorID, ok := resolveGuardActor(c, tx)
	if !ok {
		return
	}
	session, ok := loadGuardSession(c, tx, actorID, sessionID)
	if !ok {
		return
	}
	authorized, err := hasCommunityRole(c.Request.Context(), tx, actorID, session.CommunityID, "guardia")
	if err != nil {
		h.fail(c, "authorize inside visitor list", err)
		return
	}
	if !authorized {
		writeError(c, http.StatusForbidden, "forbidden", "an active guard membership is required")
		return
	}
	inside, err := listInsideVisitors(c.Request.Context(), tx, session.CommunityID)
	if err != nil {
		h.fail(c, "list visitors inside", err)
		return
	}
	if err := tx.Commit(); err != nil {
		h.fail(c, "commit inside visitor list", err)
		return
	}
	writeJSON(c, http.StatusOK, map[string]any{"data": inside})
}

func (h *handlers) recordGuardExit(c *gin.Context) {
	var input guardExitRequest
	if err := decodeJSON(c, &input); err != nil {
		writeError(c, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	if input.SessionID <= 0 || input.EntryEventID <= 0 {
		writeError(c, http.StatusUnprocessableEntity, "validation_error", "active guard session and entry event are required")
		return
	}
	if h.db == nil {
		writeError(c, http.StatusInternalServerError, "database_unavailable", "database is not available")
		return
	}
	tx, err := h.db.BeginTx(c.Request.Context(), nil)
	if err != nil {
		h.fail(c, "begin guard exit", err)
		return
	}
	defer func() { _ = tx.Rollback() }()
	actorID, ok := resolveGuardActor(c, tx)
	if !ok {
		return
	}
	session, ok := loadGuardSession(c, tx, actorID, input.SessionID)
	if !ok {
		return
	}
	authorized, err := hasCommunityRole(c.Request.Context(), tx, actorID, session.CommunityID, "guardia")
	if err != nil {
		h.fail(c, "authorize guard exit", err)
		return
	}
	if !authorized {
		writeError(c, http.StatusForbidden, "forbidden", "an active guard membership is required")
		return
	}
	var invitationID, credentialID, unitID int64
	err = tx.QueryRowContext(c.Request.Context(), `
		SELECT e.invitacion_id, e.credencial_qr_id, e.unidad_id
		FROM eventos_de_acceso e
		WHERE e.evento_acceso_id = $1 AND e.tipo_evento = 'entrada'
		  AND e.resultado = 'permitida' AND e.comunidad_id = $2
		  AND NOT EXISTS (
		    SELECT 1 FROM eventos_de_acceso salida
		    WHERE salida.evento_origen_id = e.evento_acceso_id
		      AND salida.tipo_evento = 'salida' AND salida.resultado = 'registrada'
		  )
		FOR UPDATE`,
		input.EntryEventID, session.CommunityID,
	).Scan(&invitationID, &credentialID, &unitID)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(c, http.StatusConflict, "entry_not_open", "the visitor has no open entry in this community")
		return
	}
	if err != nil {
		h.fail(c, "load visitor entry for exit", err)
		return
	}
	now := time.Now().UTC()
	eventID, err := insertGuardExitEvent(c.Request.Context(), tx, session, actorID,
		invitationID, credentialID, unitID, input.EntryEventID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(c, http.StatusConflict, "entry_not_open", "the visitor's exit was already recorded")
			return
		}
		h.writeEntityError(c, "record guard exit", err)
		return
	}
	if err := tx.Commit(); err != nil {
		h.fail(c, "commit guard exit", err)
		return
	}
	writeJSON(c, http.StatusCreated, map[string]any{
		"data": map[string]any{"evento_acceso_id": eventID, "evento_entrada_id": input.EntryEventID, "resultado": "registrada", "fecha_ocurrencia": now},
	})
}

func insertGuardExitEvent(
	ctx context.Context,
	tx *sql.Tx,
	session guardSessionRef,
	actorID, invitationID, credentialID, unitID, entryEventID int64,
) (int64, error) {
	var eventID int64
	err := tx.QueryRowContext(ctx, `
		INSERT INTO eventos_de_acceso
		  (tipo_evento, resultado, fecha_ocurrencia, invitacion_id,
		   punto_acceso_id, guardia_usuario_id, dispositivo_acceso_id, comunidad_id,
		   credencial_qr_id, evento_origen_id, sesion_dispositivo_id, unidad_id)
		VALUES ('salida', 'registrada', now(), $1, $2, $3, $4, $5, $6, $7, $8, $9)
		ON CONFLICT (evento_origen_id)
		  WHERE tipo_evento = 'salida' AND resultado = 'registrada'
		  DO NOTHING
		RETURNING evento_acceso_id`,
		invitationID, session.PointID, actorID, session.DeviceID, session.CommunityID,
		credentialID, entryEventID, session.ID, unitID,
	).Scan(&eventID)
	return eventID, err
}

func resolveGuardActor(c *gin.Context, queryer interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}) (int64, bool) {
	email := strings.TrimSpace(c.GetString("auth.email"))
	if email == "" {
		writeError(c, http.StatusForbidden, "actor_not_found", "authenticated user is not linked to an ALIQUO account")
		return 0, false
	}
	var actorID int64
	err := queryer.QueryRowContext(c.Request.Context(),
		"SELECT usuario_id FROM usuarios WHERE lower(email) = lower($1) AND lower(estado) = 'activo' LIMIT 1",
		email,
	).Scan(&actorID)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(c, http.StatusForbidden, "actor_not_found", "authenticated user is not linked to an active ALIQUO account")
		return 0, false
	}
	if err != nil {
		writeError(c, http.StatusInternalServerError, "database_error", "could not resolve the authenticated guard")
		return 0, false
	}
	return actorID, true
}

func loadGuardSession(c *gin.Context, tx *sql.Tx, actorID, sessionID int64) (guardSessionRef, bool) {
	var session guardSessionRef
	err := tx.QueryRowContext(c.Request.Context(), `
		SELECT s.sesion_dispositivo_id, s.comunidad_id, s.dispositivo_acceso_id,
		       d.punto_acceso_id
		FROM sesiones_dispositivos s
		JOIN dispositivos_acceso d ON d.dispositivo_acceso_id = s.dispositivo_acceso_id
		JOIN puntos_acceso p ON p.punto_acceso_id = d.punto_acceso_id
		WHERE s.sesion_dispositivo_id = $1 AND s.usuario_id = $2
		  AND s.fin IS NULL AND lower(s.estado) = 'activa'
		  AND lower(d.estado) = 'activo' AND d.revocado_en IS NULL
		  AND lower(p.estado) = 'activo'
		  AND EXISTS (
		    SELECT 1 FROM guardias_puntos_acceso g
		    WHERE g.usuario_id = s.usuario_id AND g.comunidad_id = s.comunidad_id
		      AND g.punto_acceso_id = d.punto_acceso_id
		      AND lower(g.estado) = 'activo' AND g.vigente_desde <= now()
		      AND (g.vigente_hasta IS NULL OR g.vigente_hasta >= now())
		  )
		FOR UPDATE OF s`,
		sessionID, actorID,
	).Scan(&session.ID, &session.CommunityID, &session.DeviceID, &session.PointID)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(c, http.StatusForbidden, "invalid_guard_session", "an active session on an assigned access device is required")
		return guardSessionRef{}, false
	}
	if err != nil {
		writeError(c, http.StatusInternalServerError, "database_error", "could not verify the guard device session")
		return guardSessionRef{}, false
	}
	return session, true
}

type guardCredential struct {
	ID                    int64
	Status                string
	RevokedAt             sql.NullTime
	ExpiresAt             time.Time
	UsesConsumed          int64
	UsesLimit             int64
	InvitationID          int64
	CommunityID           int64
	InvitationCommunityID int64
	InvitationType        string
	InvitationNote        string
	ValidFrom             time.Time
	ValidUntil            time.Time
	InvitationState       string
	VisitorID             sql.NullInt64
	VisitorName           string
	UnitID                int64
	UnitName              string
}

func lookupGuardQR(ctx context.Context, tx *sql.Tx, token string) (guardQRResult, error) {
	hash := sha256.Sum256([]byte(token))
	tokenHash := hex.EncodeToString(hash[:])
	credential, err := scanGuardCredential(ctx, tx, `
		SELECT c.credencial_qr_id, c.estado, c.revocado_en, c.fecha_expiracion,
		       c.usos_consumidos, c.limite_usos, i.invitacion_id, c.comunidad_id,
		       i.comunidad_id,
		       i.tipo_invitacion, COALESCE(i.motivo, ''), i.validez_inicio, i.validez_final,
		       i.estado, i.visitante_id,
		       COALESCE(NULLIF(trim(concat_ws(' ', v.nombres, v.apellidos)), ''), 'No especificado'),
		       i.unidad_id, COALESCE(NULLIF(u.nombre, ''), u.codigo, '')
		FROM credenciales_qr c
		JOIN invitaciones i ON i.invitacion_id = c.invitacion_id
		LEFT JOIN visitantes v ON v.visitante_id = i.visitante_id
		LEFT JOIN unidades u ON u.unidad_id = i.unidad_id
		WHERE c.token_hash = $1`, tokenHash)
	if errors.Is(err, sql.ErrNoRows) {
		return guardQRResult{Status: "desconocido", Reason: "the presented pass does not exist"}, nil
	}
	if err != nil {
		return guardQRResult{}, err
	}
	return credential.result(time.Now().UTC()), nil
}

func loadGuardCredentialByID(ctx context.Context, tx *sql.Tx, credentialID int64) (guardCredential, error) {
	return scanGuardCredential(ctx, tx, `
		SELECT c.credencial_qr_id, c.estado, c.revocado_en, c.fecha_expiracion,
		       c.usos_consumidos, c.limite_usos, i.invitacion_id, c.comunidad_id,
		       i.comunidad_id,
		       i.tipo_invitacion, COALESCE(i.motivo, ''), i.validez_inicio, i.validez_final,
		       i.estado, i.visitante_id,
		       COALESCE(NULLIF(trim(concat_ws(' ', v.nombres, v.apellidos)), ''), 'No especificado'),
		       i.unidad_id, COALESCE(NULLIF(u.nombre, ''), u.codigo, '')
		FROM credenciales_qr c
		JOIN invitaciones i ON i.invitacion_id = c.invitacion_id
		LEFT JOIN visitantes v ON v.visitante_id = i.visitante_id
		LEFT JOIN unidades u ON u.unidad_id = i.unidad_id
		WHERE c.credencial_qr_id = $1
		FOR UPDATE OF c, i`, credentialID)
}

func scanGuardCredential(ctx context.Context, tx *sql.Tx, query string, args ...any) (guardCredential, error) {
	var credential guardCredential
	err := tx.QueryRowContext(ctx, query, args...).Scan(
		&credential.ID, &credential.Status, &credential.RevokedAt, &credential.ExpiresAt,
		&credential.UsesConsumed, &credential.UsesLimit, &credential.InvitationID,
		&credential.CommunityID, &credential.InvitationCommunityID,
		&credential.InvitationType, &credential.InvitationNote,
		&credential.ValidFrom, &credential.ValidUntil, &credential.InvitationState,
		&credential.VisitorID, &credential.VisitorName, &credential.UnitID, &credential.UnitName,
	)
	return credential, err
}

func (credential guardCredential) result(now time.Time) guardQRResult {
	status := "activa"
	reason := ""
	switch {
	case credential.CommunityID != credential.InvitationCommunityID:
		status, reason = "comunidad_no_autorizada", "the pass belongs to another community"
	case credential.Status != "activa" || credential.RevokedAt.Valid:
		if credential.RevokedAt.Valid && credential.Status == "activa" {
			status, reason = "revocado", "the pass is not active"
		} else {
			status, reason = credential.Status, "the pass is not active"
		}
	case credential.UsesConsumed >= credential.UsesLimit:
		status, reason = "consumido", "the pass has already been used"
	case !credential.ExpiresAt.After(now) || !credential.ValidUntil.After(now):
		status, reason = "expirado", "the invitation has expired"
	case now.Before(credential.ValidFrom):
		status, reason = "aun_no_vigente", "the invitation is not valid yet"
	case credential.InvitationState != "vigente":
		status, reason = "revocado", "the invitation is no longer active"
	}
	return guardQRResult{
		Valid: status == "activa", Status: status, Reason: reason,
		CredentialID: credential.ID, InvitationID: credential.InvitationID,
		CommunityID: credential.CommunityID,
		VisitorName: credential.VisitorName,
		UnitID:      intPtr(credential.UnitID), UnitName: credential.UnitName,
		InvitationType: credential.InvitationType, InvitationNote: credential.InvitationNote,
		ValidFrom: credential.ValidFrom, ValidUntil: credential.ValidUntil,
		UsesConsumed: credential.UsesConsumed, UsesLimit: credential.UsesLimit,
	}
}

func guardResultForCommunity(result guardQRResult, communityID int64) guardQRResult {
	if result.Status == "comunidad_no_autorizada" ||
		(result.CommunityID > 0 && result.CommunityID != communityID) {
		return guardQRResult{
			Valid: false, Status: "comunidad_no_autorizada",
			Reason: "the pass belongs to another community",
		}
	}
	return result
}

func insertGuardEvent(
	ctx context.Context,
	tx *sql.Tx,
	session guardSessionRef,
	actorID int64,
	eventType string,
	result string,
	reason any,
	invitationID, credentialID, unitID, originID *int64,
	identityVerified *bool,
) (int64, error) {
	var eventID int64
	err := tx.QueryRowContext(ctx, `
		INSERT INTO eventos_de_acceso
		  (tipo_evento, resultado, razon, fecha_ocurrencia, invitacion_id,
		   punto_acceso_id, guardia_usuario_id, dispositivo_acceso_id, comunidad_id,
		   credencial_qr_id, evento_origen_id, sesion_dispositivo_id, unidad_id,
		   identidad_verificada)
		VALUES ($1, $2, $3, now(), $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
		RETURNING evento_acceso_id`,
		eventType, result, reason, invitationID, session.PointID, actorID,
		session.DeviceID, session.CommunityID, credentialID, originID,
		session.ID, unitID, identityVerified,
	).Scan(&eventID)
	return eventID, err
}

func listInsideVisitors(ctx context.Context, queryer interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}, communityID int64) ([]guardInsideVisitor, error) {
	rows, err := queryer.QueryContext(ctx, `
		SELECT e.evento_acceso_id, e.invitacion_id, e.unidad_id,
		       COALESCE(NULLIF(trim(concat_ws(' ', v.nombres, v.apellidos)), ''), 'No especificado'),
		       COALESCE(NULLIF(u.nombre, ''), u.codigo, ''), e.fecha_ocurrencia
		FROM eventos_de_acceso e
		LEFT JOIN invitaciones i ON i.invitacion_id = e.invitacion_id
		LEFT JOIN visitantes v ON v.visitante_id = i.visitante_id
		LEFT JOIN unidades u ON u.unidad_id = e.unidad_id
		WHERE e.comunidad_id = $1 AND e.tipo_evento = 'entrada' AND e.resultado = 'permitida'
		  AND NOT EXISTS (
		    SELECT 1 FROM eventos_de_acceso salida
		    WHERE salida.evento_origen_id = e.evento_acceso_id
		      AND salida.tipo_evento = 'salida' AND salida.resultado = 'registrada'
		  )
		ORDER BY e.fecha_ocurrencia DESC`,
		communityID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	inside := make([]guardInsideVisitor, 0)
	for rows.Next() {
		var visitor guardInsideVisitor
		if err := rows.Scan(
			&visitor.EntryEventID, &visitor.InvitationID, &visitor.UnitID,
			&visitor.VisitorName, &visitor.UnitName, &visitor.EnteredAt,
		); err != nil {
			return nil, err
		}
		inside = append(inside, visitor)
	}
	return inside, rows.Err()
}

func intPtr(value int64) *int64 {
	if value <= 0 {
		return nil
	}
	return &value
}

func boolPtr(value bool) *bool {
	return &value
}

func remoteIP(remoteAddr string) (string, error) {
	host, _, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		host = remoteAddr
	}
	ip := net.ParseIP(strings.TrimSpace(host))
	if ip == nil {
		return "", errors.New("invalid remote IP")
	}
	return ip.String(), nil
}

func truncateRunes(value string, max int) string {
	runes := []rune(value)
	if len(runes) > max {
		return string(runes[:max])
	}
	return value
}
