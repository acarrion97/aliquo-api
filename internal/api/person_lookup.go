package api

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

// lookupPersonByIdentification finds a person in the company that owns the
// selected community. Access is limited to a community where the caller can
// create the parent resource, so the endpoint does not expose the directory.
func (h *handlers) lookupPersonByIdentification(c *gin.Context) {
	identifier := strings.TrimSpace(c.Query("numero_identificacion"))
	if identifier == "" {
		writeError(c, http.StatusBadRequest, "invalid_request", "numero_identificacion is required")
		return
	}

	communityID, err := strconv.ParseInt(strings.TrimSpace(c.Query("comunidad_id")), 10, 64)
	if err != nil || communityID <= 0 {
		writeError(c, http.StatusBadRequest, "invalid_request", "invalid community id")
		return
	}

	context := strings.TrimSpace(c.Query("contexto"))
	if _, ok := entities[context]; !ok || context == "personas" {
		writeError(c, http.StatusBadRequest, "invalid_request", "invalid person lookup context")
		return
	}

	access, ok := h.accessFor(c)
	if !ok {
		return
	}
	if access != nil && !access.canIn(communityID, context, "create") {
		writeError(c, http.StatusForbidden, "forbidden", "not allowed to add a person in this community")
		return
	}

	rows, err := h.db.QueryContext(c.Request.Context(), `
		SELECT p.*
		FROM personas p
		JOIN comunidades c ON c.empresa_id = p.empresa_id
		WHERE c.comunidad_id = $1 AND p.numero_identificacion = $2
		ORDER BY p.persona_id
		LIMIT 1`, communityID, identifier)
	if err != nil {
		h.fail(c, "lookup person by identification", err)
		return
	}
	defer rows.Close()

	var person map[string]any
	if rows.Next() {
		columns, err := rows.Columns()
		if err != nil {
			h.fail(c, "read person lookup columns", err)
			return
		}
		person, err = scanRow(rows, columns)
		if err != nil {
			h.fail(c, "read person lookup result", err)
			return
		}
	}
	if err := rows.Err(); err != nil {
		h.fail(c, "read person lookup result", err)
		return
	}
	writeJSON(c, http.StatusOK, map[string]any{"data": person})
}
