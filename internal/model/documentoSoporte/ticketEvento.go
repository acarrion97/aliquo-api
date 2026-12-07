package model

import (
	"time"
)

// TicketEvento: historial de incidencias y acciones de un ticket
// (Documento Maestro v2.3, seccion 10.5). No tiene estado propio: el ciclo
// de vida lo lleva el ticket.
type TicketEvento struct {
	TicketEventoId  int        `json:"ticket_evento_id"`
	FechaIncidencia time.Time  `json:"fecha_incidencia"`
	Descripcion     string     `json:"descripcion"`
	UsuarioId       int        `json:"usuario_id"`
	TicketId        int        `json:"ticket_id"`
	FechaCreacion   *time.Time `json:"fecha_creacion"`
	ComunidadId     int        `json:"comunidad_id"`
}
