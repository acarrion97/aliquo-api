package model

import (
	"time"

	basemodel "github.com/acarrion97/aliquo-api/internal/model"
)

// GuardiaPuntoAcceso: autorizacion temporal de un guardia sobre un punto
// de acceso (Documento Maestro v2.3, seccion 10.4).
type GuardiaPuntoAcceso struct {
	GuardiaPuntoAccesoId int `json:"guardia_punto_acceso_id"`
	basemodel.Base
	ComunidadId   int        `json:"comunidad_id"`
	UsuarioId     int        `json:"usuario_id"`
	PuntoAccesoId int        `json:"punto_acceso_id"`
	VigenteDesde  time.Time  `json:"vigente_desde"`
	VigenteHasta  *time.Time `json:"vigente_hasta"`
}
