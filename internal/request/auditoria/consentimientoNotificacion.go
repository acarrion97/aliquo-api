package request

import (
	"errors"
	"strings"
	"time"
)

type ConsentimientoNotificacionInsertRequest struct {
	ID            int       `json:"consentimiento_notificacion_id"`
	ComunidadId   int       `json:"comunidad_id"`
	PersonaId     int       `json:"persona_id"`
	Canal         string    `json:"canal"`
	Otorgado      bool      `json:"otorgado"`
	Fuente        string    `json:"fuente"`
	FechaRegistro time.Time `json:"fecha_registro"`
}

func (r ConsentimientoNotificacionInsertRequest) Validate() error {
	if r.ID < 0 {
		return errors.New("id must not be negative")
	}
	return validateConsentimientoNotificacionFields(r.ComunidadId, r.PersonaId, r.Canal, r.Otorgado, r.Fuente, r.FechaRegistro)
}

type ConsentimientoNotificacionUpdateRequest struct {
	ComunidadId   int       `json:"comunidad_id"`
	PersonaId     int       `json:"persona_id"`
	Canal         string    `json:"canal"`
	Otorgado      bool      `json:"otorgado"`
	Fuente        string    `json:"fuente"`
	FechaRegistro time.Time `json:"fecha_registro"`
}

func (r ConsentimientoNotificacionUpdateRequest) Validate() error {
	return validateConsentimientoNotificacionFields(r.ComunidadId, r.PersonaId, r.Canal, r.Otorgado, r.Fuente, r.FechaRegistro)
}

func validateConsentimientoNotificacionFields(comunidadId int, personaId int, canal string, otorgado bool, fuente string, fechaRegistro time.Time) error {
	if comunidadId <= 0 {
		return errors.New("comunidad_id is required")
	}
	if personaId <= 0 {
		return errors.New("persona_id is required")
	}
	if strings.TrimSpace(canal) == "" {
		return errors.New("canal is required")
	}
	if strings.TrimSpace(fuente) == "" {
		return errors.New("fuente is required")
	}
	if fechaRegistro.IsZero() {
		return errors.New("fecha_registro is required")
	}
	return nil
}
