package resource

import (
	"time"

	model "github.com/acarrion97/aliquo-api/internal/model/acceso"
)

type GuardiaPuntoAccesoResource struct {
	ID            int        `json:"guardia_punto_acceso_id"`
	ComunidadId   int        `json:"comunidad_id"`
	UsuarioId     int        `json:"usuario_id"`
	PuntoAccesoId int        `json:"punto_acceso_id"`
	VigenteDesde  time.Time  `json:"vigente_desde"`
	VigenteHasta  *time.Time `json:"vigente_hasta"`
	Estado        string     `json:"estado"`
}

func NewGuardiaPuntoAccesoResource(guardia model.GuardiaPuntoAcceso) GuardiaPuntoAccesoResource {
	return GuardiaPuntoAccesoResource{
		ID:            guardia.GuardiaPuntoAccesoId,
		ComunidadId:   guardia.ComunidadId,
		UsuarioId:     guardia.UsuarioId,
		PuntoAccesoId: guardia.PuntoAccesoId,
		VigenteDesde:  guardia.VigenteDesde,
		VigenteHasta:  guardia.VigenteHasta,
		Estado:        guardia.Estado,
	}
}
