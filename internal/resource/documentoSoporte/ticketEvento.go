package resource

import (
	"time"

	model "github.com/acarrion97/aliquo-api/internal/model/documentoSoporte"
)

type TicketEventoResource struct {
	ID              int        `json:"ticket_evento_id"`
	FechaIncidencia time.Time  `json:"fecha_incidencia"`
	Descripcion     string     `json:"descripcion"`
	UsuarioId       int        `json:"usuario_id"`
	TicketId        int        `json:"ticket_id"`
	FechaCreacion   *time.Time `json:"fecha_creacion"`
	ComunidadId     int        `json:"comunidad_id"`
}

func NewTicketEventoResource(evento model.TicketEvento) TicketEventoResource {
	return TicketEventoResource{
		ID:              evento.TicketEventoId,
		FechaIncidencia: evento.FechaIncidencia,
		Descripcion:     evento.Descripcion,
		UsuarioId:       evento.UsuarioId,
		TicketId:        evento.TicketId,
		FechaCreacion:   evento.FechaCreacion,
		ComunidadId:     evento.ComunidadId,
	}
}
