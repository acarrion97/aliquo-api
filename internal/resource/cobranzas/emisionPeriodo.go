package resource

import (
	"time"

	model "github.com/acarrion97/aliquo-api/internal/model/cobranzas"
)

type EmisionPeriodoResource struct {
	ID              int        `json:"emision_periodo_id"`
	ComunidadId     int        `json:"comunidad_id"`
	Periodo         time.Time  `json:"periodo"`
	CargosGenerados int        `json:"cargos_generados"`
	EjecutadaPor    int        `json:"ejecutada_por"`
	FechaEjecucion  *time.Time `json:"fecha_ejecucion"`
	Estado          string     `json:"estado"`
}

func NewEmisionPeriodoResource(emision model.EmisionPeriodo) EmisionPeriodoResource {
	return EmisionPeriodoResource{
		ID:              emision.EmisionPeriodoId,
		ComunidadId:     emision.ComunidadId,
		Periodo:         emision.Periodo,
		CargosGenerados: emision.CargosGenerados,
		EjecutadaPor:    emision.EjecutadaPor,
		FechaEjecucion:  emision.FechaEjecucion,
		Estado:          emision.Estado,
	}
}
