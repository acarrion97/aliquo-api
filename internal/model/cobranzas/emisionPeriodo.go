package model

import (
	"time"

	basemodel "github.com/acarrion97/aliquo-api/internal/model"
)

// EmisionPeriodo: ejecucion de generacion de cargos por periodo
// (Documento Maestro v2.3, seccion 10.3).
type EmisionPeriodo struct {
	EmisionPeriodoId int `json:"emision_periodo_id"`
	basemodel.Base
	ComunidadId     int        `json:"comunidad_id"`
	Periodo         time.Time  `json:"periodo"`
	CargosGenerados int        `json:"cargos_generados"`
	EjecutadaPor    int        `json:"ejecutada_por"`
	FechaEjecucion  *time.Time `json:"fecha_ejecucion"`
}
