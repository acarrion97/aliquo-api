package request

import (
	"errors"
	"strings"
	"time"
)

type SuscripcionComplementoInsertRequest struct {
	ID              int       `json:"suscripcion_complemento_id"`
	SuscripcionId   int       `json:"suscripcion_id"`
	ComunidadId     int       `json:"comunidad_id"`
	CodigoModulo    string    `json:"codigo_modulo"`
	LimiteGaritas   int       `json:"limite_garitas"`
	LimiteQrMensual int       `json:"limite_qr_mensual"`
	PrecioMensual   float64   `json:"precio_mensual"`
	FechaInicio     time.Time `json:"fecha_inicio"`
	FechaFin        time.Time `json:"fecha_fin"`
	Estado          string    `json:"estado"`
}

func (r SuscripcionComplementoInsertRequest) Validate() error {
	if r.ID < 0 {
		return errors.New("id must not be negative")
	}
	return validateSuscripcionComplementoFields(r.SuscripcionId, r.ComunidadId, r.CodigoModulo, r.LimiteGaritas, r.FechaInicio, r.Estado)
}

type SuscripcionComplementoUpdateRequest struct {
	SuscripcionId   int       `json:"suscripcion_id"`
	ComunidadId     int       `json:"comunidad_id"`
	CodigoModulo    string    `json:"codigo_modulo"`
	LimiteGaritas   int       `json:"limite_garitas"`
	LimiteQrMensual int       `json:"limite_qr_mensual"`
	PrecioMensual   float64   `json:"precio_mensual"`
	FechaInicio     time.Time `json:"fecha_inicio"`
	FechaFin        time.Time `json:"fecha_fin"`
	Estado          string    `json:"estado"`
}

func (r SuscripcionComplementoUpdateRequest) Validate() error {
	return validateSuscripcionComplementoFields(r.SuscripcionId, r.ComunidadId, r.CodigoModulo, r.LimiteGaritas, r.FechaInicio, r.Estado)
}

func validateSuscripcionComplementoFields(suscripcionId int, comunidadId int, codigoModulo string, limiteGaritas int, fechaInicio time.Time, estado string) error {
	if suscripcionId <= 0 {
		return errors.New("suscripcion_id is required")
	}
	if comunidadId <= 0 {
		return errors.New("comunidad_id is required")
	}
	if strings.TrimSpace(codigoModulo) == "" {
		return errors.New("codigo_modulo is required")
	}
	if limiteGaritas < 0 {
		return errors.New("limite_garitas must not be negative")
	}
	if fechaInicio.IsZero() {
		return errors.New("fecha_inicio is required")
	}
	if strings.TrimSpace(estado) == "" {
		return errors.New("estado is required")
	}
	return nil
}
