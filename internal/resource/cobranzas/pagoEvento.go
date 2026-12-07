package resource

import (
	"time"

	model "github.com/acarrion97/aliquo-api/internal/model/cobranzas"
)

type PagoEventoResource struct {
	ID             int       `json:"pago_evento_id"`
	PagoId         int       `json:"pago_id"`
	EstadoAnterior *string   `json:"estado_anterior"`
	EstadoNuevo    string    `json:"estado_nuevo"`
	ActorId        int       `json:"actor_id"`
	Motivo         *string   `json:"motivo"`
	ComunidadId    int       `json:"comunidad_id"`
	FechaCreacion  time.Time `json:"fecha_creacion"`
}

func NewPagoEventoResource(evento model.PagoEvento) PagoEventoResource {
	return PagoEventoResource{
		ID:             evento.PagoEventoId,
		PagoId:         evento.PagoId,
		EstadoAnterior: evento.EstadoAnterior,
		EstadoNuevo:    evento.EstadoNuevo,
		ActorId:        evento.ActorId,
		Motivo:         evento.Motivo,
		ComunidadId:    evento.ComunidadId,
		FechaCreacion:  evento.FechaCreacion,
	}
}
