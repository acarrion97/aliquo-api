package resource

import (
	"time"

	model "github.com/acarrion97/aliquo-api/internal/model/documentoSoporte"
)

type AdjuntoTicketResource struct {
	ID            int       `json:"adjunto_ticket_id"`
	ComunidadId   int       `json:"comunidad_id"`
	TicketId      int       `json:"ticket_id"`
	AdjuntoId     int       `json:"adjunto_id"`
	FechaCreacion time.Time `json:"fecha_creacion"`
}

func NewAdjuntoTicketResource(enlace model.AdjuntoTicket) AdjuntoTicketResource {
	return AdjuntoTicketResource{
		ID:            enlace.AdjuntoTicketId,
		ComunidadId:   enlace.ComunidadId,
		TicketId:      enlace.TicketId,
		AdjuntoId:     enlace.AdjuntoId,
		FechaCreacion: enlace.FechaCreacion,
	}
}
