package request

import (
	"errors"
	"strings"
	"time"
)

type PagoSuscripcionInsertRequest struct {
	ID                   int        `json:"pago_suscripcion_id"`
	FacturaSuscripcionId int        `json:"factura_suscripcion_id"`
	Monto                float64    `json:"monto"`
	Referencia           string     `json:"referencia"`
	Estado               string     `json:"estado"`
	ClaveIdempotencia    string     `json:"clave_idempotencia"`
	FechaPago            *time.Time `json:"fecha_pago"`
	ConfirmadoPor        int        `json:"confirmado_por"`
	FechaConfirmacion    *time.Time `json:"fecha_confirmacion"`
}

func (r PagoSuscripcionInsertRequest) Validate() error {
	if r.ID < 0 {
		return errors.New("id must not be negative")
	}
	return validatePagoSuscripcionFields(r.FacturaSuscripcionId, r.Monto, r.Estado)
}

type PagoSuscripcionUpdateRequest struct {
	FacturaSuscripcionId int        `json:"factura_suscripcion_id"`
	Monto                float64    `json:"monto"`
	Referencia           string     `json:"referencia"`
	Estado               string     `json:"estado"`
	FechaPago            *time.Time `json:"fecha_pago"`
	ConfirmadoPor        int        `json:"confirmado_por"`
	FechaConfirmacion    *time.Time `json:"fecha_confirmacion"`
}

func (r PagoSuscripcionUpdateRequest) Validate() error {
	return validatePagoSuscripcionFields(r.FacturaSuscripcionId, r.Monto, r.Estado)
}

func validatePagoSuscripcionFields(facturaSuscripcionId int, monto float64, estado string) error {
	if facturaSuscripcionId <= 0 {
		return errors.New("factura_suscripcion_id is required")
	}
	if monto <= 0 {
		return errors.New("monto must be greater than zero")
	}
	if strings.TrimSpace(estado) == "" {
		return errors.New("estado is required")
	}
	return nil
}
