package request

import (
	"errors"
	"strings"
	"time"
)

type TicketEventoInsertRequest struct {
	ID              int       `json:"ticket_evento_id"`
	FechaIncidencia time.Time `json:"fecha_incidencia"`
	Descripcion     string    `json:"descripcion"`
	UsuarioId       int       `json:"usuario_id"`
	TicketId        int       `json:"ticket_id"`
	ComunidadId     int       `json:"comunidad_id"`
}

func (r TicketEventoInsertRequest) Validate() error {
	if r.ID < 0 {
		return errors.New("id must not be negative")
	}
	return validateTicketEventoFields(r.ComunidadId, r.FechaIncidencia, r.Descripcion, r.UsuarioId, r.TicketId)
}

type TicketEventoUpdateRequest struct {
	FechaIncidencia time.Time `json:"fecha_incidencia"`
	Descripcion     string    `json:"descripcion"`
	UsuarioId       int       `json:"usuario_id"`
	TicketId        int       `json:"ticket_id"`
	ComunidadId     int       `json:"comunidad_id"`
}

func (r TicketEventoUpdateRequest) Validate() error {
	return validateTicketEventoFields(r.ComunidadId, r.FechaIncidencia, r.Descripcion, r.UsuarioId, r.TicketId)
}

// validateTicketEventoFields: el evento no tiene estado propio (10.5); la
// fecha de creacion la pone la base y la incidencia se registra con su
// fecha de ocurrencia.
func validateTicketEventoFields(comunidadId int, fechaIncidencia time.Time, descripcion string, usuarioId int, ticketId int) error {
	if comunidadId <= 0 {
		return errors.New("comunidad_id is required")
	}
	if fechaIncidencia.IsZero() {
		return errors.New("fecha_incidencia is required")
	}
	if strings.TrimSpace(descripcion) == "" {
		return errors.New("descripcion is required")
	}
	if usuarioId <= 0 {
		return errors.New("usuario_id is required")
	}
	if ticketId <= 0 {
		return errors.New("ticket_id is required")
	}
	return nil
}
