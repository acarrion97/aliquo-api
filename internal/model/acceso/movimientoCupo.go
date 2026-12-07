package model

import "time"

// MovimientoCupo: consumo y devolucion de cupos de invitaciones
// (Documento Maestro v2.3, seccion 10.4). No lleva estado propio: el estado
// vive en cupos_invitaciones.
type MovimientoCupo struct {
	MovimientoCupoId  int       `json:"movimiento_cupo_id"`
	ComunidadId       int       `json:"comunidad_id"`
	PersonaId         int       `json:"persona_id"`
	InvitacionId      int       `json:"invitacion_id"`
	Periodo           time.Time `json:"periodo"`
	Delta             int       `json:"delta"`
	Motivo            string    `json:"motivo"`
	CreadoPor         int       `json:"creado_por"`
	FechaCreacion     time.Time `json:"fecha_creacion"`
	CupoInvitacionId  int       `json:"cupo_invitacion_id"`
	ClaveIdempotencia string    `json:"clave_idempotencia"`
}
