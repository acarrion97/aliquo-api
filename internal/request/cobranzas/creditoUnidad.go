package request

import (
	"errors"
	"strings"
)

type CreditoUnidadInsertRequest struct {
	ID                int     `json:"credito_unidad_id"`
	UnidadId          int     `json:"unidad_id"`
	MontoOriginal     float64 `json:"monto_original"`
	Saldo             float64 `json:"saldo"`
	ComunidadId       int     `json:"comunidad_id"`
	PagoId            int     `json:"pago_id"`
	ClaveIdempotencia string  `json:"clave_idempotencia"`
	Estado            string  `json:"estado"`
}

func (r CreditoUnidadInsertRequest) Validate() error {
	if r.ID < 0 {
		return errors.New("id must not be negative")
	}
	return validateCreditoUnidadFields(r.UnidadId, r.MontoOriginal, r.Saldo, r.ComunidadId, r.PagoId, r.Estado)
}

type CreditoUnidadUpdateRequest struct {
	UnidadId      int     `json:"unidad_id"`
	MontoOriginal float64 `json:"monto_original"`
	Saldo         float64 `json:"saldo"`
	ComunidadId   int     `json:"comunidad_id"`
	PagoId        int     `json:"pago_id"`
	Estado        string  `json:"estado"`
}

func (r CreditoUnidadUpdateRequest) Validate() error {
	return validateCreditoUnidadFields(r.UnidadId, r.MontoOriginal, r.Saldo, r.ComunidadId, r.PagoId, r.Estado)
}

// validateCreditoUnidadFields: saldo admite 0 cuando el credito esta agotado.
func validateCreditoUnidadFields(unidadId int, montoOriginal float64, saldo float64, comunidadId int, pagoId int, estado string) error {
	if unidadId <= 0 {
		return errors.New("unidad_id is required")
	}
	if montoOriginal <= 0 {
		return errors.New("monto_original must be greater than zero")
	}
	if saldo < 0 {
		return errors.New("saldo must not be negative")
	}
	if comunidadId <= 0 {
		return errors.New("comunidad_id is required")
	}
	if pagoId <= 0 {
		return errors.New("pago_id is required")
	}
	if strings.TrimSpace(estado) == "" {
		return errors.New("estado is required")
	}
	return nil
}
