package model

import (
	basemodel "github.com/acarrion97/aliquo-api/internal/model"
)

// Ticket: solicitud comunitaria con responsable, prioridad y estado
// (Documento Maestro v2.3, seccion 10.5).
type Ticket struct {
	TicketId int `json:"ticket_id"`
	basemodel.Base
	ComunidadId   int    `json:"comunidad_id"`
	SolicitanteId int    `json:"solicitante_id"`
	ResponsableId *int   `json:"responsable_id"`
	Prioridad     string `json:"prioridad"`
	UnidadId      int    `json:"unidad_id"`
	Categoria     string `json:"categoria"`
	Titulo        string `json:"titulo"`
	Descripcion   string `json:"descripcion"`
}
