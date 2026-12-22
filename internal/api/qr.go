package api

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// qrTokenBytes define la longitud del secreto opaco del QR: 32 bytes aleatorios
// (256 bits de entropia) en base64url sin relleno -> 43 caracteres.
const qrTokenBytes = 32

// qrDefaultTTL se usa como ultima instancia cuando la invitacion no trae
// fecha de validez final (no deberia ocurrir: el campo es obligatorio).
const qrDefaultTTL = 15 * time.Minute

// shareQR emite la credencial QR de una invitacion y devuelve el token en
// claro junto con la URL compartible.
//
// Documento Maestro v2.0, seccion 08.A ("Se genera QR con URL/token opaco de
// alta entropia") y seccion 12 ("Generacion de QR: el residente ve invitacion
// y puede compartirla por el menu de compartir/WhatsApp sin integracion
// pagada"). Se guarda SOLO el hash SHA-256 del token (seccion 08.C): el token
// en claro se entrega una unica vez, en esta respuesta, para que el front lo
// renderice y lo comparta.
//
// POST /api/v1/invitaciones/:id/qr
//   - la peticion la autoriza el servidor: emisor de la invitacion,
//     administrador de la comunidad o residente relacionado con la unidad
//     y con permiso de invitar (P0);
//   - la invitacion debe existir y estar vigente (y no haber expirado);
//   - se revocan las credenciales activas anteriores: queda un solo QR
//     vigente por invitacion (evita acumular pases de un solo uso);
//   - la emision queda registrada en auditorias_eventos.
func (h *handlers) shareQR(c *gin.Context) {
	if c.Param("entity") != "invitaciones" {
		writeError(c, http.StatusNotFound, "not_found", "route not found")
		return
	}

	rawID := strings.TrimSpace(c.Param("id"))
	invitacionID, err := strconv.ParseInt(rawID, 10, 64)
	if err != nil || invitacionID <= 0 {
		writeError(c, http.StatusBadRequest, "invalid_request", "invalid invitation id")
		return
	}

	if h.db == nil {
		writeError(c, http.StatusInternalServerError, "database_unavailable", "database is not available")
		return
	}

	ac, ok := h.accessFor(c)
	if !ok {
		return
	}

	var comunidadID, emisorID, unidadID int64
	var estado string
	var validezFinal sql.NullTime
	err = h.db.QueryRowContext(
		c.Request.Context(),
		"SELECT comunidad_id, usuario_id, unidad_id, estado, validez_final FROM invitaciones WHERE invitacion_id = $1",
		invitacionID,
	).Scan(&comunidadID, &emisorID, &unidadID, &estado, &validezFinal)
	if err == sql.ErrNoRows {
		writeError(c, http.StatusNotFound, "not_found", "invitation not found")
		return
	}
	if err != nil {
		h.fail(c, "share qr: load invitation", err)
		return
	}
	// Se autoriza antes de revelar el estado de la invitacion.
	if !h.authorizeQRShare(c, ac, comunidadID, emisorID, unidadID) {
		return
	}
	if estado != "vigente" {
		writeError(c, http.StatusConflict, "conflict", "the invitation is not active")
		return
	}

	now := time.Now().UTC()
	expira := now.Add(qrDefaultTTL)
	if validezFinal.Valid {
		if !validezFinal.Time.After(now) {
			writeError(c, http.StatusConflict, "conflict", "the invitation has expired")
			return
		}
		expira = validezFinal.Time.UTC()
	}

	// Un solo QR vigente por invitacion: las emisiones anteriores quedan
	// revocadas (el residente puede volver a compartir cuando quiera).
	if _, err := h.db.ExecContext(
		c.Request.Context(),
		"UPDATE credenciales_qr SET estado = 'revocado', revocado_en = $1 "+
			"WHERE invitacion_id = $2 AND estado = 'activa' AND revocado_en IS NULL",
		now, invitacionID,
	); err != nil {
		h.fail(c, "share qr: revoke previous credentials", err)
		return
	}

	token, err := newQRToken()
	if err != nil {
		h.fail(c, "share qr: generate token", err)
		return
	}
	hash := sha256.Sum256([]byte(token))
	tokenHash := hex.EncodeToString(hash[:])

	var credencialID int64
	err = h.db.QueryRowContext(
		c.Request.Context(),
		"INSERT INTO credenciales_qr "+
			"(token_hash, fecha_expiracion, usos_consumidos, limite_usos, invitacion_id, comunidad_id, estado) "+
			"VALUES ($1, $2, 0, 1, $3, $4, 'activa') RETURNING credencial_qr_id",
		tokenHash, expira, invitacionID, comunidadID,
	).Scan(&credencialID)
	if err != nil {
		h.writeEntityError(c, "share qr: create credential", err)
		return
	}

	// Bitacora de la emision (sin el token: sanitizeAuditValues lo omite).
	if e, ok := entities["credenciales-qr"]; ok {
		h.recordAudit(c, e, "emitir_qr", credencialID, map[string]any{
			"credencial_qr_id": credencialID,
			"invitacion_id":    invitacionID,
			"comunidad_id":     comunidadID,
			"fecha_expiracion": expira.Format(time.RFC3339),
		})
	}

	writeJSON(c, http.StatusCreated, map[string]any{"data": map[string]any{
		"credencial_qr_id": credencialID,
		"invitacion_id":    invitacionID,
		"comunidad_id":     comunidadID,
		"token":            token,
		"url":              qrShareURL(token),
		"fecha_expiracion": expira.Format(time.RFC3339),
		"limite_usos":      1,
		"usos_consumidos":  0,
		"estado":           "activa",
	}})
}

// newQRToken devuelve un secreto opaco de alta entropia en base64url.
func newQRToken() (string, error) {
	buf := make([]byte, qrTokenBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("secure random source failed: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

// qrShareURL arma la URL que codifica el QR. QR_BASE_URL apunta a la pagina
// publica que recibe el pase (por defecto la ruta /qr del frontend).
func qrShareURL(token string) string {
	base := strings.TrimRight(strings.TrimSpace(os.Getenv("QR_BASE_URL")), "/")
	if base == "" {
		base = "http://localhost:3000/qr"
	}
	return base + "?token=" + token
}

// validateQR consulta el pase presentado por el invitado.
//
// Documento Maestro v2.0, seccion 08.C/D: valida el token hasheado contra la
// credencial vigente y devuelve el resultado junto con los datos minimos de
// la invitacion (unidad autorizante y ventana de validez). Es de lectura: el
// consumo de usos ocurre al confirmar la entrada en garita, no al escanear.
//
// GET /qr/validate?token=...
func (h *handlers) validateQR(c *gin.Context) {
	token := strings.TrimSpace(c.Query("token"))
	if token == "" {
		writeError(c, http.StatusBadRequest, "invalid_request", "missing qr token")
		return
	}
	if h.db == nil {
		writeError(c, http.StatusInternalServerError, "database_unavailable", "database is not available")
		return
	}

	hash := sha256.Sum256([]byte(token))
	tokenHash := hex.EncodeToString(hash[:])

	var (
		credencialID   int64
		estadoQR       string
		fechaExp       sql.NullTime
		usosConsumidos int
		limiteUsos     int
		invitacionID   sql.NullInt64
		comunidadID    sql.NullInt64
		tipoInvitacion sql.NullString
		motivo         sql.NullString
		validezInicio  sql.NullTime
		validezFinal   sql.NullTime
		estadoInv      sql.NullString
		unidadID       sql.NullInt64
		visitanteID    sql.NullInt64
	)

	err := h.db.QueryRowContext(
		c.Request.Context(),
		`SELECT c.credencial_qr_id, c.estado, c.fecha_expiracion, c.usos_consumidos,
		        c.limite_usos, c.invitacion_id, c.comunidad_id,
		        i.tipo_invitacion, i.motivo, i.validez_inicio, i.validez_final,
		        i.estado, i.unidad_id, i.visitante_id
		 FROM credenciales_qr c
		 LEFT JOIN invitaciones i ON i.invitacion_id = c.invitacion_id
		 WHERE c.token_hash = $1`,
		tokenHash,
	).Scan(
		&credencialID, &estadoQR, &fechaExp, &usosConsumidos,
		&limiteUsos, &invitacionID, &comunidadID,
		&tipoInvitacion, &motivo, &validezInicio, &validezFinal,
		&estadoInv, &unidadID, &visitanteID,
	)
	if err == sql.ErrNoRows {
		writeJSON(c, http.StatusOK, map[string]any{"data": map[string]any{
			"valid":  false,
			"estado": "desconocido",
			"motivo": "the presented pass does not exist",
		}})
		return
	}
	if err != nil {
		h.fail(c, "validate qr", err)
		return
	}

	now := time.Now().UTC()
	estado, motivoEstado := estadoQR, ""
	switch {
	case estadoQR != "activa":
		estado, motivoEstado = estadoQR, "the pass is not active"
	case usosConsumidos >= limiteUsos:
		estado, motivoEstado = "consumido", "the pass has already been used"
	case fechaExp.Valid && !fechaExp.Time.After(now):
		estado, motivoEstado = "expirado", "the pass has expired"
	case validezInicio.Valid && now.Before(validezInicio.Time):
		estado, motivoEstado = "aun_no_vigente", "the invitation is not valid yet"
	case validezFinal.Valid && !validezFinal.Time.After(now):
		estado, motivoEstado = "expirado", "the invitation has expired"
	case estadoInv.Valid && estadoInv.String != "vigente":
		estado, motivoEstado = "revocado", "the invitation is no longer active"
	default:
		estado = "activa"
	}

	payload := map[string]any{
		"valid":            estado == "activa",
		"estado":           estado,
		"motivo":           motivoEstado,
		"credencial_qr_id": credencialID,
		"fecha_expiracion": nil,
		"usos_consumidos":  usosConsumidos,
		"limite_usos":      limiteUsos,
		"invitacion": map[string]any{
			"invitacion_id":   nilIfNull(invitacionID),
			"comunidad_id":    nilIfNull(comunidadID),
			"unidad_id":       nilIfNull(unidadID),
			"visitante_id":    nilIfNull(visitanteID),
			"tipo_invitacion": nilIfNullStr(tipoInvitacion),
			"motivo":          nilIfNullStr(motivo),
			"validez_inicio":  nilIfNullTime(validezInicio),
			"validez_final":   nilIfNullTime(validezFinal),
			"estado":          nilIfNullStr(estadoInv),
		},
	}
	if fechaExp.Valid {
		payload["fecha_expiracion"] = fechaExp.Time.UTC().Format(time.RFC3339)
	}
	writeJSON(c, http.StatusOK, map[string]any{"data": payload})
}

func nilIfNull(v sql.NullInt64) any {
	if !v.Valid {
		return nil
	}
	return v.Int64
}

func nilIfNullStr(v sql.NullString) any {
	if !v.Valid {
		return nil
	}
	return v.String
}

func nilIfNullTime(v sql.NullTime) any {
	if !v.Valid {
		return nil
	}
	return v.Time.UTC().Format(time.RFC3339)
}
