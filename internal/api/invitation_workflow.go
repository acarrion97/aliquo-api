package api

import (
	"database/sql"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

func (h *handlers) revokeInvitation(c *gin.Context) {
	rawID := strings.TrimSpace(c.Param("id"))
	invitationID, err := strconv.ParseInt(rawID, 10, 64)
	if err != nil || invitationID <= 0 {
		writeError(c, http.StatusBadRequest, "invalid_request", "invalid invitation id")
		return
	}
	if h.db == nil {
		writeError(c, http.StatusInternalServerError, "database_unavailable", "database is not available")
		return
	}

	email := strings.TrimSpace(c.GetString("auth.email"))
	if email == "" {
		writeError(c, http.StatusForbidden, "actor_not_found", "authenticated user is not linked to an ALIQUO account")
		return
	}

	tx, err := h.db.BeginTx(c.Request.Context(), nil)
	if err != nil {
		h.fail(c, "begin invitation revocation", err)
		return
	}
	defer func() { _ = tx.Rollback() }()

	var status string
	var communityID int64
	var inviterID int64
	err = tx.QueryRowContext(
		c.Request.Context(),
		"SELECT estado, comunidad_id, usuario_id FROM invitaciones WHERE invitacion_id = $1 FOR UPDATE",
		invitationID,
	).Scan(&status, &communityID, &inviterID)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(c, http.StatusNotFound, "not_found", "invitation not found")
		return
	}
	if err != nil {
		h.fail(c, "load invitation for revocation", err)
		return
	}
	if status != "vigente" {
		writeError(c, http.StatusConflict, "invalid_transition", "only a vigente invitation can be revoked")
		return
	}

	var actorID int64
	err = tx.QueryRowContext(
		c.Request.Context(),
		"SELECT usuario_id FROM usuarios WHERE lower(email) = lower($1) LIMIT 1",
		email,
	).Scan(&actorID)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(c, http.StatusForbidden, "actor_not_found", "authenticated user is not linked to an ALIQUO account")
		return
	}
	if err != nil {
		h.fail(c, "resolve invitation revocation actor", err)
		return
	}
	isAdministrator, err := hasCommunityRole(c.Request.Context(), tx, actorID, communityID, "administrador", "admin", "administracion", "gestor")
	if err != nil {
		h.fail(c, "authorize invitation revocation", err)
		return
	}
	if actorID != inviterID && !isAdministrator {
		writeError(c, http.StatusForbidden, "forbidden", "only the invitation issuer or a community administrator can revoke it")
		return
	}

	now := time.Now().UTC()
	if _, err := tx.ExecContext(
		c.Request.Context(),
		"UPDATE invitaciones SET estado = 'cancelada', cancelada_en = $1, cancelada_por = $2, fecha_modificacion = $1 WHERE invitacion_id = $3",
		now, actorID, invitationID,
	); err != nil {
		h.writeEntityError(c, "cancel invitation", err)
		return
	}
	if _, err := tx.ExecContext(
		c.Request.Context(),
		"UPDATE credenciales_qr SET estado = 'revocado', revocado_en = $1, fecha_modificacion = $1 WHERE invitacion_id = $2 AND estado = 'activa' AND revocado_en IS NULL",
		now, invitationID,
	); err != nil {
		h.writeEntityError(c, "revoke invitation QR credentials", err)
		return
	}
	if err := tx.Commit(); err != nil {
		h.fail(c, "commit invitation revocation", err)
		return
	}

	h.recordAudit(c, entities["invitaciones"], "revocar_invitacion", invitationID, map[string]any{
		"invitacion_id":   invitationID,
		"comunidad_id":    communityID,
		"estado_anterior": status,
		"estado_nuevo":    "cancelada",
		"cancelada_por":   actorID,
	})
	writeJSON(c, http.StatusOK, map[string]any{
		"invitacion_id":   invitationID,
		"estado_anterior": status,
		"estado":          "cancelada",
	})
}
