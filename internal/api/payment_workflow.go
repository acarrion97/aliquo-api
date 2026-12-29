package api

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type paymentTransitionRequest struct {
	Estado string `json:"estado"`
	Motivo string `json:"motivo"`
}

func (h *handlers) transitionPayment(c *gin.Context) {
	rawID := strings.TrimSpace(c.Param("id"))
	paymentID, err := strconv.ParseInt(rawID, 10, 64)
	if err != nil || paymentID <= 0 {
		writeError(c, http.StatusBadRequest, "invalid_request", "invalid payment id")
		return
	}

	var input paymentTransitionRequest
	if err := decodeJSON(c, &input); err != nil {
		writeError(c, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	input.Estado = strings.TrimSpace(input.Estado)
	input.Motivo = strings.TrimSpace(input.Motivo)
	if input.Estado != "en_revision" && input.Estado != "confirmado" && input.Estado != "rechazado" {
		writeError(c, http.StatusUnprocessableEntity, "validation_error", "unsupported payment status")
		return
	}
	if input.Estado == "rechazado" && input.Motivo == "" {
		writeError(c, http.StatusUnprocessableEntity, "validation_error", "motivo is required when rejecting a payment")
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
		h.fail(c, "begin payment transition", err)
		return
	}
	defer func() { _ = tx.Rollback() }()

	var previousStatus string
	var communityID int64
	err = tx.QueryRowContext(
		c.Request.Context(),
		"SELECT estado, comunidad_id FROM pagos WHERE pago_id = $1 FOR UPDATE",
		paymentID,
	).Scan(&previousStatus, &communityID)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(c, http.StatusNotFound, "not_found", "payment not found")
		return
	}
	if err != nil {
		h.fail(c, "load payment for transition", err)
		return
	}
	if !canTransitionPayment(previousStatus, input.Estado) {
		writeError(c, http.StatusConflict, "invalid_transition", "payment status cannot transition from "+previousStatus+" to "+input.Estado)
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
		h.fail(c, "resolve payment transition actor", err)
		return
	}
	authorized, err := hasCommunityRole(c.Request.Context(), tx, actorID, communityID, "administrador", "admin", "administracion", "gestor", "tesoreria", "tesorero", "treasury")
	if err != nil {
		h.fail(c, "authorize payment transition", err)
		return
	}
	if !authorized {
		writeError(c, http.StatusForbidden, "forbidden", "only community administrators and treasury operators can review payments")
		return
	}

	now := time.Now().UTC()
	_, err = tx.ExecContext(
		c.Request.Context(),
		`UPDATE pagos
		SET estado = $1::text, revisado_por = $2, fecha_revision = $3,
		    fecha_confirmacion = CASE WHEN $1::text = 'confirmado' THEN $3 ELSE fecha_confirmacion END,
		    motivo_rechazo = CASE WHEN $1::text = 'rechazado' THEN $4 ELSE NULL END,
		    fecha_modificacion = $3
		WHERE pago_id = $5`,
		input.Estado, actorID, now, nullableReason(input.Motivo), paymentID,
	)
	if err != nil {
		h.writeEntityError(c, "update payment status", err)
		return
	}

	_, err = tx.ExecContext(
		c.Request.Context(),
		`INSERT INTO pagos_eventos (pago_id, estado_anterior, estado_nuevo, actor_id, motivo, comunidad_id)
		VALUES ($1, $2, $3, $4, $5, $6)`,
		paymentID, previousStatus, input.Estado, actorID, nullableReason(input.Motivo), communityID,
	)
	if err != nil {
		h.writeEntityError(c, "record payment status event", err)
		return
	}
	if err := tx.Commit(); err != nil {
		h.fail(c, "commit payment transition", err)
		return
	}

	h.recordAudit(c, entities["pagos"], "cambiar_estado_pago", paymentID, map[string]any{
		"pago_id":         paymentID,
		"comunidad_id":    communityID,
		"estado_anterior": previousStatus,
		"estado_nuevo":    input.Estado,
		"motivo":          input.Motivo,
	})
	writeJSON(c, http.StatusOK, map[string]any{
		"pago_id":         paymentID,
		"estado_anterior": previousStatus,
		"estado":          input.Estado,
	})
}

func hasCommunityRole(ctx context.Context, tx *sql.Tx, actorID, communityID int64, roles ...string) (bool, error) {
	if len(roles) == 0 {
		return false, nil
	}
	marks := make([]string, len(roles))
	args := make([]any, 0, len(roles)+2)
	args = append(args, actorID, communityID)
	for i, role := range roles {
		marks[i] = "$" + strconv.Itoa(i+3)
		args = append(args, role)
	}
	query := `SELECT EXISTS (
		SELECT 1
		FROM membresias m
		JOIN roles r ON r.rol_id = m.rol_id
		WHERE m.usuario_id = $1 AND m.comunidad_id = $2
		  AND lower(m.estado) = 'activo' AND lower(r.estado) = 'activo'
		  AND m.vigente_desde <= now()
		  AND (m.vigente_hasta IS NULL OR m.vigente_hasta >= now())
		  AND lower(translate(r.nombre, 'áéíóú', 'aeiou')) IN (` + strings.Join(marks, ",") + `)
	)`
	var allowed bool
	err := tx.QueryRowContext(ctx, query, args...).Scan(&allowed)
	return allowed, err
}

func canTransitionPayment(previous, next string) bool {
	switch previous {
	case "reportado":
		return next == "en_revision" || next == "confirmado" || next == "rechazado"
	case "en_revision":
		return next == "confirmado" || next == "rechazado"
	default:
		return false
	}
}

func nullableReason(reason string) any {
	if reason == "" {
		return nil
	}
	return reason
}
