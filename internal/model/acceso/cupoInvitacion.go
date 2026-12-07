package model

import (
	"time"

	basemodel "github.com/acarrion97/aliquo-api/internal/model"
)

// CupoInvitacion: regla de cupo mensual de invitaciones por persona,
// comunidad y tipo de visita (Documento Maestro v2.3, seccion 10.4).
type CupoInvitacion struct {
	CupoInvitacionId int `json:"cupo_invitacion_id"`
	basemodel.Base
	ComunidadId      int        `json:"comunidad_id"`
	PersonaId        *int       `json:"persona_id"`
	TipoInvitacion   *string    `json:"tipo_invitacion"`
	LimiteMensual    int        `json:"limite_mensual"`
	PermiteExcepcion bool       `json:"permite_excepcion"`
	VigenteDesde     time.Time  `json:"vigente_desde"`
	VigenteHasta     *time.Time `json:"vigente_hasta"`
}
