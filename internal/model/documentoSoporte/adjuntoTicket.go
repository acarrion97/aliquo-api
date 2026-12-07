package model

import "time"

// AdjuntoTicket: asocia varios archivos a una solicitud comunitaria
// (Documento Maestro v2.3, seccion 10.5). No tiene estado propio.
type AdjuntoTicket struct {
	AdjuntoTicketId int       `json:"adjunto_ticket_id"`
	ComunidadId     int       `json:"comunidad_id"`
	TicketId        int       `json:"ticket_id"`
	AdjuntoId       int       `json:"adjunto_id"`
	FechaCreacion   time.Time `json:"fecha_creacion"`
}
