package model

import "time"

// PagoEvento: historial de transiciones de estado de pagos y sus
// responsables (Documento Maestro v2.3, seccion 10.3). No lleva estado
// propio: el estado vive en pagos.
type PagoEvento struct {
	PagoEventoId   int       `json:"pago_evento_id"`
	PagoId         int       `json:"pago_id"`
	EstadoAnterior *string   `json:"estado_anterior"`
	EstadoNuevo    string    `json:"estado_nuevo"`
	ActorId        int       `json:"actor_id"`
	Motivo         *string   `json:"motivo"`
	ComunidadId    int       `json:"comunidad_id"`
	FechaCreacion  time.Time `json:"fecha_creacion"`
}
