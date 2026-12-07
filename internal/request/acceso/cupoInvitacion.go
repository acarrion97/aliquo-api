package request

import (
	"errors"
	"strings"
	"time"
)

type CupoInvitacionInsertRequest struct {
	ID               int        `json:"cupo_invitacion_id"`
	ComunidadId      int        `json:"comunidad_id"`
	PersonaId        *int       `json:"persona_id"`
	TipoInvitacion   *string    `json:"tipo_invitacion"`
	LimiteMensual    int        `json:"limite_mensual"`
	PermiteExcepcion bool       `json:"permite_excepcion"`
	VigenteDesde     time.Time  `json:"vigente_desde"`
	VigenteHasta     *time.Time `json:"vigente_hasta"`
	Estado           string     `json:"estado"`
}

func (r CupoInvitacionInsertRequest) Validate() error {
	if r.ID < 0 {
		return errors.New("id must not be negative")
	}
	return validateCupoInvitacionFields(r.ComunidadId, r.LimiteMensual, r.VigenteDesde, r.VigenteHasta, r.Estado)
}

type CupoInvitacionUpdateRequest struct {
	ComunidadId      int        `json:"comunidad_id"`
	PersonaId        *int       `json:"persona_id"`
	TipoInvitacion   *string    `json:"tipo_invitacion"`
	LimiteMensual    int        `json:"limite_mensual"`
	PermiteExcepcion bool       `json:"permite_excepcion"`
	VigenteDesde     time.Time  `json:"vigente_desde"`
	VigenteHasta     *time.Time `json:"vigente_hasta"`
	Estado           string     `json:"estado"`
}

func (r CupoInvitacionUpdateRequest) Validate() error {
	return validateCupoInvitacionFields(r.ComunidadId, r.LimiteMensual, r.VigenteDesde, r.VigenteHasta, r.Estado)
}

// validateCupoInvitacionFields: persona_id y tipo_invitacion son opcionales;
// sin ellos la regla aplica a toda la comunidad (10.4).
func validateCupoInvitacionFields(comunidadId int, limiteMensual int, vigenteDesde time.Time, vigenteHasta *time.Time, estado string) error {
	if comunidadId <= 0 {
		return errors.New("comunidad_id is required")
	}
	if limiteMensual < 0 {
		return errors.New("limite_mensual must not be negative")
	}
	if vigenteDesde.IsZero() {
		return errors.New("vigente_desde is required")
	}
	if vigenteHasta != nil && !vigenteHasta.After(vigenteDesde) {
		return errors.New("vigente_hasta must be after vigente_desde")
	}
	if strings.TrimSpace(estado) == "" {
		return errors.New("estado is required")
	}
	return nil
}
