package request

import (
	"errors"
	"strings"
	"time"
)

type MovimientoCupoInsertRequest struct {
	ID                int       `json:"movimiento_cupo_id"`
	ComunidadId       int       `json:"comunidad_id"`
	PersonaId         int       `json:"persona_id"`
	InvitacionId      int       `json:"invitacion_id"`
	Periodo           time.Time `json:"periodo"`
	Delta             int       `json:"delta"`
	Motivo            string    `json:"motivo"`
	CreadoPor         int       `json:"creado_por"`
	CupoInvitacionId  int       `json:"cupo_invitacion_id"`
	ClaveIdempotencia string    `json:"clave_idempotencia"`
}

func (r MovimientoCupoInsertRequest) Validate() error {
	if r.ID < 0 {
		return errors.New("id must not be negative")
	}
	return validateMovimientoCupoFields(r.ComunidadId, r.PersonaId, r.InvitacionId, r.Periodo, r.Delta, r.Motivo, r.CreadoPor, r.CupoInvitacionId)
}

type MovimientoCupoUpdateRequest struct {
	ComunidadId       int       `json:"comunidad_id"`
	PersonaId         int       `json:"persona_id"`
	InvitacionId      int       `json:"invitacion_id"`
	Periodo           time.Time `json:"periodo"`
	Delta             int       `json:"delta"`
	Motivo            string    `json:"motivo"`
	CreadoPor         int       `json:"creado_por"`
	CupoInvitacionId  int       `json:"cupo_invitacion_id"`
	ClaveIdempotencia string    `json:"clave_idempotencia"`
}

func (r MovimientoCupoUpdateRequest) Validate() error {
	return validateMovimientoCupoFields(r.ComunidadId, r.PersonaId, r.InvitacionId, r.Periodo, r.Delta, r.Motivo, r.CreadoPor, r.CupoInvitacionId)
}

// validateMovimientoCupoFields: delta admite negativo (devolucion de cupo)
// salvo 0, que no registra movimiento (10.4).
func validateMovimientoCupoFields(comunidadId int, personaId int, invitacionId int, periodo time.Time, delta int, motivo string, creadoPor int, cupoInvitacionId int) error {
	if comunidadId <= 0 {
		return errors.New("comunidad_id is required")
	}
	if personaId <= 0 {
		return errors.New("persona_id is required")
	}
	if invitacionId <= 0 {
		return errors.New("invitacion_id is required")
	}
	if periodo.IsZero() {
		return errors.New("periodo is required")
	}
	if delta == 0 {
		return errors.New("delta must not be zero")
	}
	if strings.TrimSpace(motivo) == "" {
		return errors.New("motivo is required")
	}
	if creadoPor <= 0 {
		return errors.New("creado_por is required")
	}
	if cupoInvitacionId <= 0 {
		return errors.New("cupo_invitacion_id is required")
	}
	return nil
}
