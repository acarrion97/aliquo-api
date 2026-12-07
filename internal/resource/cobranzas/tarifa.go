package resource

import (
	"time"

	model "github.com/acarrion97/aliquo-api/internal/model/cobranzas"
)

type TarifaResource struct {
	ID             int        `json:"tarifa_id"`
	Nombre         string     `json:"nombre"`
	Monto          float64    `json:"monto"`
	Frecuencia     string     `json:"frecuencia"`
	DiaVencimiento int        `json:"dia_vencimiento"`
	ComunidadId    int        `json:"comunidad_id"`
	VigenciaDesde  time.Time  `json:"vigencia_desde"`
	VigenciaHasta  *time.Time `json:"vigencia_hasta"`
	ConceptoId     int        `json:"concepto_id"`
	UnidadId       *int       `json:"unidad_id"`
	Estado         string     `json:"estado"`
}

func NewTarifaResource(tarifa model.Tarifa) TarifaResource {
	return TarifaResource{
		ID:             tarifa.TarifaId,
		Nombre:         tarifa.Nombre,
		Monto:          tarifa.Monto,
		Frecuencia:     tarifa.Frecuencia,
		DiaVencimiento: tarifa.DiaVencimiento,
		ComunidadId:    tarifa.ComunidadId,
		VigenciaDesde:  tarifa.VigenciaDesde,
		VigenciaHasta:  tarifa.VigenciaHasta,
		ConceptoId:     tarifa.ConceptoId,
		UnidadId:       tarifa.UnidadId,
		Estado:         tarifa.Estado,
	}
}
