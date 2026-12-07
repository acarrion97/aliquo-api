package model

import (
	"time"

	basemodel "github.com/acarrion97/aliquo-api/internal/model"
)

// Invitacion: autorizacion de visita a una unidad durante una ventana de
// validez (Documento Maestro v2.3, seccion 10.4).
type Invitacion struct {
	InvitacionId int `json:"invitacion_id"`
	basemodel.Base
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
}
