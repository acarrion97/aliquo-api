package model

import (
	"time"

	basemodel "github.com/acarrion97/aliquo-api/internal/model"
)

// Tarifa: regla de monto, frecuencia y vigencia por comunidad o unidad
// (Documento Maestro v2.3, seccion 10.3).
type Tarifa struct {
	TarifaId int `json:"tarifa_id"`
	basemodel.Base
	Nombre         string     `json:"nombre"`
	Monto          float64    `json:"monto"`
	Frecuencia     string     `json:"frecuencia"`
	DiaVencimiento int        `json:"dia_vencimiento"`
	ComunidadId    int        `json:"comunidad_id"`
	VigenciaDesde  time.Time  `json:"vigencia_desde"`
	VigenciaHasta  *time.Time `json:"vigencia_hasta"`
	ConceptoId     int        `json:"concepto_id"`
	UnidadId       *int       `json:"unidad_id"`
}
