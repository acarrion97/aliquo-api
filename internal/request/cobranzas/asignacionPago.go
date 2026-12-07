package request

import (
	"errors"
	"strings"
)

type AsignacionPagoInsertRequest struct {
	ID                int     `json:"asignacion_pago_id"`
	Monto             float64 `json:"monto"`
	PagoId            int     `json:"pago_id"`
	CargoId           int     `json:"cargo_id"`
	CreditoUnidadId   *int    `json:"credito_unidad_id"`
	ComunidadId       int     `json:"comunidad_id"`
	ReversaDeId       *int    `json:"reversa_de_id"`
	ClaveIdempotencia string  `json:"clave_idempotencia"`
	Estado            string  `json:"estado"`
}

func (r AsignacionPagoInsertRequest) Validate() error {
	if r.ID < 0 {
		return errors.New("id must not be negative")
	}
	return validateAsignacionPagoFields(r.Monto, r.PagoId, r.CargoId, r.ComunidadId, r.Estado)
}

type AsignacionPagoUpdateRequest struct {
	Monto           float64 `json:"monto"`
	PagoId          int     `json:"pago_id"`
	CargoId         int     `json:"cargo_id"`
	CreditoUnidadId *int    `json:"credito_unidad_id"`
	ComunidadId     int     `json:"comunidad_id"`
	ReversaDeId     *int    `json:"reversa_de_id"`
	Estado          string  `json:"estado"`
}

func (r AsignacionPagoUpdateRequest) Validate() error {
	return validateAsignacionPagoFields(r.Monto, r.PagoId, r.CargoId, r.ComunidadId, r.Estado)
}

// validateAsignacionPagoFields: credito_unidad_id y reversa_de_id opcionales (10.3).
func validateAsignacionPagoFields(monto float64, pagoId int, cargoId int, comunidadId int, estado string) error {
	if monto <= 0 {
		return errors.New("monto must be greater than zero")
	}
	if pagoId <= 0 {
		return errors.New("pago_id is required")
	}
	if cargoId <= 0 {
		return errors.New("cargo_id is required")
	}
	if comunidadId <= 0 {
		return errors.New("comunidad_id is required")
	}
	if strings.TrimSpace(estado) == "" {
		return errors.New("estado is required")
	}
	return nil
}
