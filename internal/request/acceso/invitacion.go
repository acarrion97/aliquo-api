package request

import (
	"errors"
	"strings"
	"time"
)

type InvitacionInsertRequest struct {
	ID                int        `json:"invitacion_id"`
	ValidezInicio     time.Time  `json:"validez_inicio"`
	ValidezFinal      time.Time  `json:"validez_final"`
	UsuarioId         int        `json:"usuario_id"`
	UnidadId          int        `json:"unidad_id"`
	ComunidadId       int        `json:"comunidad_id"`
	VisitanteId       *int       `json:"visitante_id"`
	TipoInvitacion    string     `json:"tipo_invitacion"`
	Motivo            *string    `json:"motivo"`
	CanceladaEn       *time.Time `json:"cancelada_en"`
	CanceladaPor      *int       `json:"cancelada_por"`
	RelacionUnidadId  *int       `json:"relacion_unidad_id"`
	ClaveIdempotencia string     `json:"clave_idempotencia"`
	Estado            string     `json:"estado"`
}

func (r InvitacionInsertRequest) Validate() error {
	if r.ID < 0 {
		return errors.New("id must not be negative")
	}
	return validateInvitacionFields(r.ValidezInicio, r.ValidezFinal, r.UsuarioId, r.UnidadId, r.ComunidadId, r.TipoInvitacion, r.Estado)
}

type InvitacionUpdateRequest struct {
	ValidezInicio     time.Time  `json:"validez_inicio"`
	ValidezFinal      time.Time  `json:"validez_final"`
	UsuarioId         int        `json:"usuario_id"`
	UnidadId          int        `json:"unidad_id"`
	ComunidadId       int        `json:"comunidad_id"`
	VisitanteId       *int       `json:"visitante_id"`
	TipoInvitacion    string     `json:"tipo_invitacion"`
	Motivo            *string    `json:"motivo"`
	CanceladaEn       *time.Time `json:"cancelada_en"`
	CanceladaPor      *int       `json:"cancelada_por"`
	RelacionUnidadId  *int       `json:"relacion_unidad_id"`
	ClaveIdempotencia string     `json:"clave_idempotencia"`
	Estado            string     `json:"estado"`
}

func (r InvitacionUpdateRequest) Validate() error {
	return validateInvitacionFields(r.ValidezInicio, r.ValidezFinal, r.UsuarioId, r.UnidadId, r.ComunidadId, r.TipoInvitacion, r.Estado)
}

// validateInvitacionFields: visitante_id, motivo, cancelada_en, cancelada_por,
// relacion_unidad_id y clave_idempotencia son opcionales (10.4).
func validateInvitacionFields(validezInicio time.Time, validezFinal time.Time, usuarioId int, unidadId int, comunidadId int, tipoInvitacion string, estado string) error {
	if validezInicio.IsZero() {
		return errors.New("validez_inicio is required")
	}
	if validezFinal.IsZero() {
		return errors.New("validez_final is required")
	}
	if !validezFinal.After(validezInicio) {
		return errors.New("validez_final must be after validez_inicio")
	}
	if usuarioId <= 0 {
		return errors.New("usuario_id is required")
	}
	if unidadId <= 0 {
		return errors.New("unidad_id is required")
	}
	if comunidadId <= 0 {
		return errors.New("comunidad_id is required")
	}
	if strings.TrimSpace(tipoInvitacion) == "" {
		return errors.New("tipo_invitacion is required")
	}
	if strings.TrimSpace(estado) == "" {
		return errors.New("estado is required")
	}
	return nil
}
