package request

import (
	"errors"
	"strings"
	"time"
)

type CargoInsertRequest struct {
	ID                   int       `json:"cargo_id"`
	Periodo              time.Time `json:"periodo"`
	Monto                float64   `json:"monto"`
	FechaVencimiento     time.Time `json:"fecha_vencimiento"`
	TarifaId             *int      `json:"tarifa_id"`
	UnidadId             int       `json:"unidad_id"`
	Tipo                 string    `json:"tipo"`
	FechaEmision         time.Time `json:"fecha_emision"`
	ComunidadId          int       `json:"comunidad_id"`
	EmisionPeriodoId     *int      `json:"emision_periodo_id"`
	ClaveIdempotencia    string    `json:"clave_idempotencia"`
	ResponsablePersonaId *int      `json:"responsable_persona_id"`
	ConceptoId           int       `json:"concepto_id"`
	Estado               string    `json:"estado"`
}

func (r CargoInsertRequest) Validate() error {
	if r.ID < 0 {
		return errors.New("id must not be negative")
	}
	return validateCargoFields(r.Periodo, r.Monto, r.FechaVencimiento, r.UnidadId, r.Tipo, r.FechaEmision, r.ComunidadId, r.ConceptoId, r.Estado)
}

type CargoUpdateRequest struct {
	Periodo              time.Time `json:"periodo"`
	Monto                float64   `json:"monto"`
	FechaVencimiento     time.Time `json:"fecha_vencimiento"`
	TarifaId             *int      `json:"tarifa_id"`
	UnidadId             int       `json:"unidad_id"`
	Tipo                 string    `json:"tipo"`
	FechaEmision         time.Time `json:"fecha_emision"`
	ComunidadId          int       `json:"comunidad_id"`
	EmisionPeriodoId     *int      `json:"emision_periodo_id"`
	ResponsablePersonaId *int      `json:"responsable_persona_id"`
	ConceptoId           int       `json:"concepto_id"`
	Estado               string    `json:"estado"`
}

func (r CargoUpdateRequest) Validate() error {
	return validateCargoFields(r.Periodo, r.Monto, r.FechaVencimiento, r.UnidadId, r.Tipo, r.FechaEmision, r.ComunidadId, r.ConceptoId, r.Estado)
}

// validateCargoFields: tarifa_id, emision_periodo_id, responsable_persona_id
// y clave_idempotencia son opcionales (10.3).
func validateCargoFields(periodo time.Time, monto float64, fechaVencimiento time.Time, unidadId int, tipo string, fechaEmision time.Time, comunidadId int, conceptoId int, estado string) error {
	if periodo.IsZero() {
		return errors.New("periodo is required")
	}
	if monto <= 0 {
		return errors.New("monto must be greater than zero")
	}
	if fechaVencimiento.IsZero() {
		return errors.New("fecha_vencimiento is required")
	}
	if unidadId <= 0 {
		return errors.New("unidad_id is required")
	}
	if strings.TrimSpace(tipo) == "" {
		return errors.New("tipo is required")
	}
	if fechaEmision.IsZero() {
		return errors.New("fecha_emision is required")
	}
	if comunidadId <= 0 {
		return errors.New("comunidad_id is required")
	}
	if conceptoId <= 0 {
		return errors.New("concepto_id is required")
	}
	if strings.TrimSpace(estado) == "" {
		return errors.New("estado is required")
	}
	return nil
}
