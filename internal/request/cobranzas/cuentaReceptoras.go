package request

import (
	"errors"
	"strings"
)

type CuentaReceptoraInsertRequest struct {
	ID                    int    `json:"cuenta_receptora_id"`
	Banco                 string `json:"banco"`
	TipoCuenta            string `json:"tipo_cuenta"`
	NumeroCuenta          string `json:"numero_cuenta"`
	Titular               string `json:"titular"`
	IdentificacionTitular string `json:"identificacion_titular"`
	ComunidadId           int    `json:"comunidad_id"`
	Estado                string `json:"estado"`
}

func (r CuentaReceptoraInsertRequest) Validate() error {
	if r.ID < 0 {
		return errors.New("id must not be negative")
	}
	return validateCuentaReceptoraFields(r.Banco, r.TipoCuenta, r.NumeroCuenta, r.Titular, r.IdentificacionTitular, r.ComunidadId, r.Estado)
}

type CuentaReceptoraUpdateRequest struct {
	Banco                 string `json:"banco"`
	TipoCuenta            string `json:"tipo_cuenta"`
	NumeroCuenta          string `json:"numero_cuenta"`
	Titular               string `json:"titular"`
	IdentificacionTitular string `json:"identificacion_titular"`
	ComunidadId           int    `json:"comunidad_id"`
	Estado                string `json:"estado"`
}

func (r CuentaReceptoraUpdateRequest) Validate() error {
	return validateCuentaReceptoraFields(r.Banco, r.TipoCuenta, r.NumeroCuenta, r.Titular, r.IdentificacionTitular, r.ComunidadId, r.Estado)
}

func validateCuentaReceptoraFields(banco string, tipoCuenta string, numeroCuenta string, titular string, identificacionTitular string, comunidadId int, estado string) error {
	if strings.TrimSpace(banco) == "" {
		return errors.New("banco is required")
	}
	if strings.TrimSpace(tipoCuenta) == "" {
		return errors.New("tipo_cuenta is required")
	}
	if strings.TrimSpace(numeroCuenta) == "" {
		return errors.New("numero_cuenta is required")
	}
	if strings.TrimSpace(titular) == "" {
		return errors.New("titular is required")
	}
	if strings.TrimSpace(identificacionTitular) == "" {
		return errors.New("identificacion_titular is required")
	}
	if comunidadId <= 0 {
		return errors.New("comunidad_id is required")
	}
	if strings.TrimSpace(estado) == "" {
		return errors.New("estado is required")
	}
	return nil
}
