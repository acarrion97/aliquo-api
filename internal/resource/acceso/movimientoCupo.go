package resource

import (
	"time"

	model "github.com/acarrion97/aliquo-api/internal/model/acceso"
)

type MovimientoCupoResource struct {
	ID                int       `json:"movimiento_cupo_id"`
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

func NewMovimientoCupoResource(movimiento model.MovimientoCupo) MovimientoCupoResource {
	return MovimientoCupoResource{
		ID:                movimiento.MovimientoCupoId,
		ComunidadId:       movimiento.ComunidadId,
		PersonaId:         movimiento.PersonaId,
		InvitacionId:      movimiento.InvitacionId,
		Periodo:           movimiento.Periodo,
		Delta:             movimiento.Delta,
		Motivo:            movimiento.Motivo,
		CreadoPor:         movimiento.CreadoPor,
		FechaCreacion:     movimiento.FechaCreacion,
		CupoInvitacionId:  movimiento.CupoInvitacionId,
		ClaveIdempotencia: movimiento.ClaveIdempotencia,
	}
}
