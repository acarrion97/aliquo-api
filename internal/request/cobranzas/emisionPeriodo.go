package request

import (
	"errors"
	"time"
)

type EmisionPeriodoInsertRequest struct {
	ID              int        `json:"emision_periodo_id"`
	ComunidadId     int        `json:"comunidad_id"`
	Periodo         time.Time  `json:"periodo"`
	CargosGenerados int        `json:"cargos_generados"`
	EjecutadaPor    int        `json:"ejecutada_por"`
	FechaEjecucion  *time.Time `json:"fecha_ejecucion"`
	Estado          string     `json:"estado"`
}

func (r EmisionPeriodoInsertRequest) Validate() error {
	if r.ID < 0 {
		return errors.New("id must not be negative")
	}
	return validateEmisionPeriodoFields(r.ComunidadId, r.Periodo, r.CargosGenerados, r.EjecutadaPor, r.Estado)
}

type EmisionPeriodoUpdateRequest struct {
	ComunidadId     int        `json:"comunidad_id"`
	Periodo         time.Time  `json:"periodo"`
	CargosGenerados int        `json:"cargos_generados"`
	EjecutadaPor    int        `json:"ejecutada_por"`
	FechaEjecucion  *time.Time `json:"fecha_ejecucion"`
	Estado          string     `json:"estado"`
}

func (r EmisionPeriodoUpdateRequest) Validate() error {
	return validateEmisionPeriodoFields(r.ComunidadId, r.Periodo, r.CargosGenerados, r.EjecutadaPor, r.Estado)
}

// validateEmisionPeriodoFields: fecha_ejecucion es opcional hasta correr el
// proceso (10.3); cargos_generados admite 0 si todo estaba duplicado.
func validateEmisionPeriodoFields(comunidadId int, periodo time.Time, cargosGenerados int, ejecutadaPor int, estado string) error {
	if comunidadId <= 0 {
		return errors.New("comunidad_id is required")
	}
	if periodo.IsZero() {
		return errors.New("periodo is required")
	}
	if cargosGenerados < 0 {
		return errors.New("cargos_generados must not be negative")
	}
	if ejecutadaPor <= 0 {
		return errors.New("ejecutada_por is required")
	}
	if estado == "" {
		return errors.New("estado is required")
	}
	return nil
}
