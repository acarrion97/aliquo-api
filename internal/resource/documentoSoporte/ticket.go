package resource

import (
	model "github.com/acarrion97/aliquo-api/internal/model/documentoSoporte"
)

type TicketResource struct {
	ID            int    `json:"ticket_id"`
	Estado        string `json:"estado"`
	ComunidadId   int    `json:"comunidad_id"`
	SolicitanteId int    `json:"solicitante_id"`
	ResponsableId *int   `json:"responsable_id"`
	Prioridad     string `json:"prioridad"`
	UnidadId      int    `json:"unidad_id"`
	Categoria     string `json:"categoria"`
	Titulo        string `json:"titulo"`
	Descripcion   string `json:"descripcion"`
}

func NewTicketResource(ticket model.Ticket) TicketResource {
	return TicketResource{
		ID:            ticket.TicketId,
		Estado:        ticket.Estado,
		ComunidadId:   ticket.ComunidadId,
		SolicitanteId: ticket.SolicitanteId,
		ResponsableId: ticket.ResponsableId,
		Prioridad:     ticket.Prioridad,
		UnidadId:      ticket.UnidadId,
		Categoria:     ticket.Categoria,
		Titulo:        ticket.Titulo,
		Descripcion:   ticket.Descripcion,
	}
}
