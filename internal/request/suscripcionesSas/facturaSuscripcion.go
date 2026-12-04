package request

import (
	"errors"
	"strings"
	"time"
)

type FacturaSuscripcionInsertRequest struct {
	ID                int       `json:"factura_suscripcion_id"`
	SuscripcionId     int       `json:"suscripcion_id"`
	Periodo           time.Time `json:"periodo"`
	Monto             float64   `json:"monto"`
	FechaVencimiento  time.Time `json:"fecha_vencimiento"`
	Estado            string    `json:"estado"`
	ClaveIdempotencia string    `json:"clave_idempotencia"`
}

func (r FacturaSuscripcionInsertRequest) Validate() error {
	if r.ID < 0 {
		return errors.New("id must not be negative")
	}
	return validateFacturaSuscripcionFields(r.SuscripcionId, r.Periodo, r.Monto, r.FechaVencimiento, r.Estado)
}

type FacturaSuscripcionUpdateRequest struct {
	SuscripcionId    int       `json:"suscripcion_id"`
	Periodo          time.Time `json:"periodo"`
	Monto            float64   `json:"monto"`
	FechaVencimiento time.Time `json:"fecha_vencimiento"`
	Estado           string    `json:"estado"`
}

func (r FacturaSuscripcionUpdateRequest) Validate() error {
	return validateFacturaSuscripcionFields(r.SuscripcionId, r.Periodo, r.Monto, r.FechaVencimiento, r.Estado)
}

func validateFacturaSuscripcionFields(suscripcionId int, periodo time.Time, monto float64, fechaVencimiento time.Time, estado string) error {
	if suscripcionId <= 0 {
		return errors.New("suscripcion_id is required")
	}
	if periodo.IsZero() {
		return errors.New("periodo is required")
	}
	if monto <= 0 {
		return errors.New("monto must be greater than zero")
	}
	if fechaVencimiento.IsZero() {
		return errors.New("fecha_vencimiento is required")
	}
	if strings.TrimSpace(estado) == "" {
		return errors.New("estado is required")
	}
	return nil
}
