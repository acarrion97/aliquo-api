package request

import (
	"errors"
	"strings"
	"time"
)

type SuscripcionInsertRequest struct {
	ID                int       `json:"suscripcion_id"`
	FechaInicio       time.Time `json:"fecha_inicio"`
	FechaFin          time.Time `json:"fecha_fin"`
	EmpresaId         int       `json:"empresa_id"`
	ComunidadId       int       `json:"comunidad_id"`
	EstadoFacturacion string    `json:"estado_de_facturacion"`
	Estado            string    `json:"estado"`
	PlanSuscripcionId int       `json:"plan_suscripcion_id"`
	PrecioContratado  float64   `json:"precio_contratado"`
}

func (r SuscripcionInsertRequest) Validate() error {
	if r.ID < 0 {
		return errors.New("id must not be negative")
	}
	return validateSuscripcionFields(r.FechaInicio, r.EmpresaId, r.ComunidadId, r.EstadoFacturacion, r.Estado, r.PlanSuscripcionId, r.PrecioContratado)
}

type SuscripcionUpdateRequest struct {
	FechaInicio       time.Time `json:"fecha_inicio"`
	FechaFin          time.Time `json:"fecha_fin"`
	EmpresaId         int       `json:"empresa_id"`
	ComunidadId       int       `json:"comunidad_id"`
	EstadoFacturacion string    `json:"estado_de_facturacion"`
	Estado            string    `json:"estado"`
	PlanSuscripcionId int       `json:"plan_suscripcion_id"`
	PrecioContratado  float64   `json:"precio_contratado"`
}

func (r SuscripcionUpdateRequest) Validate() error {
	return validateSuscripcionFields(r.FechaInicio, r.EmpresaId, r.ComunidadId, r.EstadoFacturacion, r.Estado, r.PlanSuscripcionId, r.PrecioContratado)
}

func validateSuscripcionFields(fechaInicio time.Time, empresaId int, comunidadId int, estadoFacturacion string, estado string, planSuscripcionId int, precioContratado float64) error {
	if fechaInicio.IsZero() {
		return errors.New("fecha_inicio is required")
	}
	if empresaId <= 0 {
		return errors.New("empresa_id is required")
	}
	if comunidadId <= 0 {
		return errors.New("comunidad_id is required")
	}
	if strings.TrimSpace(estadoFacturacion) == "" {
		return errors.New("estado_de_facturacion is required")
	}
	if strings.TrimSpace(estado) == "" {
		return errors.New("estado is required")
	}
	if planSuscripcionId <= 0 {
		return errors.New("plan_suscripcion_id is required")
	}
	if precioContratado < 0 {
		return errors.New("precio_contratado must not be negative")
	}
	return nil
}
