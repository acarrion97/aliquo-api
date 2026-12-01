package request

import (
	"errors"
	"strings"
)

type EmpresaInsertRequest struct {
	ID              string `json:"empresa_id"`
	NombreComercial string `json:"nombre_comercial"`
	RazonSocial     string `json:"razon_social"`
	Ruc             string `json:"ruc"`
}

func (r EmpresaInsertRequest) Validate() error {
	if r.ID != "" && strings.TrimSpace(r.ID) == "" {
		return errors.New("id must not be blank")
	}
	return validateEmpresaFields(r.NombreComercial, r.RazonSocial, r.Ruc)
}

type EmpresaUpdateRequest struct {
	NombreComercial string `json:"nombre_comercial"`
	RazonSocial     string `json:"razon_social"`
	Ruc             string `json:"ruc"`
}

func (r EmpresaUpdateRequest) Validate() error {
	return validateEmpresaFields(r.NombreComercial, r.RazonSocial, r.Ruc)
}

func validateEmpresaFields(nombreComercial string, razonSocial string, ruc string) error {
	if strings.TrimSpace(nombreComercial) == "" {
		return errors.New("nombre_comercial is required")
	}
	if strings.TrimSpace(razonSocial) == "" {
		return errors.New("razon_social is required")
	}
	if strings.TrimSpace(ruc) == "" {
		return errors.New("ruc is required")
	}
	return nil
}
