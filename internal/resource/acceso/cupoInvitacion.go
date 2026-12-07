package resource

import (
	"time"

	model "github.com/acarrion97/aliquo-api/internal/model/acceso"
)

type CupoInvitacionResource struct {
	ID               int        `json:"cupo_invitacion_id"`
	ComunidadId      int        `json:"comunidad_id"`
	PersonaId        *int       `json:"persona_id"`
	TipoInvitacion   *string    `json:"tipo_invitacion"`
	LimiteMensual    int        `json:"limite_mensual"`
	PermiteExcepcion bool       `json:"permite_excepcion"`
	VigenteDesde     time.Time  `json:"vigente_desde"`
	VigenteHasta     *time.Time `json:"vigente_hasta"`
	Estado           string     `json:"estado"`
}

func NewCupoInvitacionResource(cupo model.CupoInvitacion) CupoInvitacionResource {
	return CupoInvitacionResource{
		ID:               cupo.CupoInvitacionId,
		ComunidadId:      cupo.ComunidadId,
		PersonaId:        cupo.PersonaId,
		TipoInvitacion:   cupo.TipoInvitacion,
		LimiteMensual:    cupo.LimiteMensual,
		PermiteExcepcion: cupo.PermiteExcepcion,
		VigenteDesde:     cupo.VigenteDesde,
		VigenteHasta:     cupo.VigenteHasta,
		Estado:           cupo.Estado,
	}
}
