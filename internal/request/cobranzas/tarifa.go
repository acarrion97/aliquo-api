package request

import (
	"errors"
	"strings"
	"time"
)

type TarifaInsertRequest struct {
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

func (r TarifaInsertRequest) Validate() error {
	if r.ID < 0 {
		return errors.New("id must not be negative")
	}
	return validateTarifaFields(r.Nombre, r.Monto, r.Frecuencia, r.DiaVencimiento, r.ComunidadId, r.VigenciaDesde, r.ConceptoId, r.Estado)
}

type TarifaUpdateRequest struct {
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

func (r TarifaUpdateRequest) Validate() error {
	return validateTarifaFields(r.Nombre, r.Monto, r.Frecuencia, r.DiaVencimiento, r.ComunidadId, r.VigenciaDesde, r.ConceptoId, r.Estado)
}

// validateTarifaFields: unidad_id y vigencia_hasta son opcionales (10.3).
func validateTarifaFields(nombre string, monto float64, frecuencia string, diaVencimiento int, comunidadId int, vigenciaDesde time.Time, conceptoId int, estado string) error {
	if strings.TrimSpace(nombre) == "" {
		return errors.New("nombre is required")
	}
	if monto <= 0 {
		return errors.New("monto must be greater than zero")
	}
	if strings.TrimSpace(frecuencia) == "" {
		return errors.New("frecuencia is required")
	}
	if diaVencimiento < 1 || diaVencimiento > 31 {
		return errors.New("dia_vencimiento must be between 1 and 31")
	}
	if comunidadId <= 0 {
		return errors.New("comunidad_id is required")
	}
	if vigenciaDesde.IsZero() {
		return errors.New("vigencia_desde is required")
	}
	if conceptoId <= 0 {
		return errors.New("concepto_id is required")
	}
	if strings.TrimSpace(estado) == "" {
		return errors.New("estado is required")
	}
	return nil
}
