package resource

import (
	"time"

	model "github.com/acarrion97/aliquo-api/internal/model/acceso"
)

type InvitacionResource struct {
	ID                int        `json:"invitacion_id"`
	ValidezInicio     time.Time  `json:"validez_inicio"`
	ValidezFinal      time.Time  `json:"validez_final"`
	UsuarioId         int        `json:"usuario_id"`
	UnidadId          int        `json:"unidad_id"`
	ComunidadId       int        `json:"comunidad_id"`
	VisitanteId       *int       `json:"visitante_id"`
	TipoInvitacion    string     `json:"tipo_invitacion"`
	Motivo            *string    `json:"motivo"`
	CanceladaEn       *time.Time `json:"cancelada_en"`
	CanceladaPor      *int       `json:"cancelada_por"`
	RelacionUnidadId  *int       `json:"relacion_unidad_id"`
	ClaveIdempotencia string     `json:"clave_idempotencia"`
	Estado            string     `json:"estado"`
}

func NewInvitacionResource(invitacion model.Invitacion) InvitacionResource {
	return InvitacionResource{
		ID:                invitacion.InvitacionId,
		ValidezInicio:     invitacion.ValidezInicio,
		ValidezFinal:      invitacion.ValidezFinal,
		UsuarioId:         invitacion.UsuarioId,
		UnidadId:          invitacion.UnidadId,
		ComunidadId:       invitacion.ComunidadId,
		VisitanteId:       invitacion.VisitanteId,
		TipoInvitacion:    invitacion.TipoInvitacion,
		Motivo:            invitacion.Motivo,
		CanceladaEn:       invitacion.CanceladaEn,
		CanceladaPor:      invitacion.CanceladaPor,
		RelacionUnidadId:  invitacion.RelacionUnidadId,
		ClaveIdempotencia: invitacion.ClaveIdempotencia,
		Estado:            invitacion.Estado,
	}
}
