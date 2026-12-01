package request

import (
	"errors"
	"strings"
	"time"
)

type RelacionUnidadInsertRequest struct {
	ID                string     `json:"relacion_unidad_id"`
	PersonaID         int        `json:"persona_id"`
	UnidadID          int        `json:"unidad_id"`
	Tipo              string     `json:"tipo"`
	FechaInicio       time.Time  `json:"fecha_inicio"`
	FechaFin          *time.Time `json:"fecha_fin,omitempty"` // Puntero por si la fecha fin puede ser nula (NULL)
	EsResponsablePago bool       `json:"es_responsable_pago"`
	ComunidadID       string     `json:"comunidad_id"`
	PuedeInvitar      bool       `json:"puede_invitar"`
}

func (r RelacionUnidadInsertRequest) Validate() error {
	if r.ID != "" && strings.TrimSpace(r.ID) == "" {
		return errors.New("id must not be blank")
	}
	return validateRelacionUnidadFields(r.PersonaID, r.UnidadID, r.Tipo, r.FechaInicio, r.FechaFin, r.EsResponsablePago, r.ComunidadID, r.PuedeInvitar)
}

type RelacionUnidadUpdateRequest struct {
	PersonaID         int        `json:"persona_id"`
	UnidadID          int        `json:"unidad_id"`
	Tipo              string     `json:"tipo"`
	FechaInicio       time.Time  `json:"fecha_inicio"`
	FechaFin          *time.Time `json:"fecha_fin,omitempty"` // Puntero por si la fecha fin puede ser nula (NULL)
	EsResponsablePago bool       `json:"es_responsable_pago"`
	ComunidadID       string     `json:"comunidad_id"`
	PuedeInvitar      bool       `json:"puede_invitar"`
}

func (r RelacionUnidadUpdateRequest) Validate() error {
	return validateRelacionUnidadFields(r.PersonaID, r.UnidadID, r.Tipo, r.FechaInicio, r.FechaFin, r.EsResponsablePago, r.ComunidadID, r.PuedeInvitar)
}

func validateRelacionUnidadFields(personaID int, unidadID int, tipo string, fechaInicio time.Time, fechaFin *time.Time, esResponsablePago bool, comunidadID string, puedeInvitar bool) error {
	// Add validation logic here
	return nil
}
