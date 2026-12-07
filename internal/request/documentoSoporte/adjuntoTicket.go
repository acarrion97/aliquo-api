package request

import (
	"errors"
)

type AdjuntoTicketInsertRequest struct {
	ID          int `json:"adjunto_ticket_id"`
	ComunidadId int `json:"comunidad_id"`
	TicketId    int `json:"ticket_id"`
	AdjuntoId   int `json:"adjunto_id"`
}

func (r AdjuntoTicketInsertRequest) Validate() error {
	if r.ID < 0 {
		return errors.New("id must not be negative")
	}
	return validateAdjuntoTicketFields(r.ComunidadId, r.TicketId, r.AdjuntoId)
}

type AdjuntoTicketUpdateRequest struct {
	ComunidadId int `json:"comunidad_id"`
	TicketId    int `json:"ticket_id"`
	AdjuntoId   int `json:"adjunto_id"`
}

func (r AdjuntoTicketUpdateRequest) Validate() error {
	return validateAdjuntoTicketFields(r.ComunidadId, r.TicketId, r.AdjuntoId)
}

// validateAdjuntoTicketFields: tabla de asociacion pura (10.5): solo las
// tres claves compuestas, sin estado ni fechas propias.
func validateAdjuntoTicketFields(comunidadId int, ticketId int, adjuntoId int) error {
	if comunidadId <= 0 {
		return errors.New("comunidad_id is required")
	}
	if ticketId <= 0 {
		return errors.New("ticket_id is required")
	}
	if adjuntoId <= 0 {
		return errors.New("adjunto_id is required")
	}
	return nil
}
