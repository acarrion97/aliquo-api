package request

import (
	"errors"
	"strings"
)

type AjusteCargoInsertRequest struct {
	ID          int     `json:"ajuste_cargo_id"`
	TipoAjuste  string  `json:"tipo_ajuste"`
	Monto       float64 `json:"monto"`
	Razon       string  `json:"razon"`
	CargoId     int     `json:"cargo_id"`
	CreadoPor   int     `json:"creado_por"`
	ComunidadId int     `json:"comunidad_id"`
	Estado      string  `json:"estado"`
}

func (r AjusteCargoInsertRequest) Validate() error {
	if r.ID < 0 {
		return errors.New("id must not be negative")
	}
	return validateAjusteCargoFields(r.TipoAjuste, r.Monto, r.Razon, r.CargoId, r.CreadoPor, r.ComunidadId, r.Estado)
}

type AjusteCargoUpdateRequest struct {
	TipoAjuste  string  `json:"tipo_ajuste"`
	Monto       float64 `json:"monto"`
	Razon       string  `json:"razon"`
	CargoId     int     `json:"cargo_id"`
	CreadoPor   int     `json:"creado_por"`
	ComunidadId int     `json:"comunidad_id"`
	Estado      string  `json:"estado"`
}

func (r AjusteCargoUpdateRequest) Validate() error {
	return validateAjusteCargoFields(r.TipoAjuste, r.Monto, r.Razon, r.CargoId, r.CreadoPor, r.ComunidadId, r.Estado)
}

func validateAjusteCargoFields(tipoAjuste string, monto float64, razon string, cargoId int, creadoPor int, comunidadId int, estado string) error {
	if strings.TrimSpace(tipoAjuste) == "" {
		return errors.New("tipo_ajuste is required")
	}
	if monto <= 0 {
		return errors.New("monto must be greater than zero")
	}
	if strings.TrimSpace(razon) == "" {
		return errors.New("razon is required")
	}
	if cargoId <= 0 {
		return errors.New("cargo_id is required")
	}
	if creadoPor <= 0 {
		return errors.New("creado_por is required")
	}
	if comunidadId <= 0 {
		return errors.New("comunidad_id is required")
	}
	if strings.TrimSpace(estado) == "" {
		return errors.New("estado is required")
	}
	return nil
}
