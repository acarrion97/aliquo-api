package request

import (
	"errors"
	"strings"
)

type ComunidadInsertRequest struct {
	ID                    string `json:"comunidad_id"`
	Nombre                string `json:"nombre"`
	Ruc                   string `json:"ruc"`
	RazonSocial           string `json:"razon_social"`
	DiaVencimientoDefecto string `json:"dia_vencimiento_defecto"`
	ZonaHoraria           string `json:"zona_horaria"`
	MoraHabilitada        bool   `json:"mora_habilitada"`
	EmpresaID             string `json:"empresa_id"`
}

func (r ComunidadInsertRequest) Validate() error {
	if r.ID != "" && strings.TrimSpace(r.ID) == "" {
		return errors.New("id must not be blank")
	}
	return validateComunidadFields(r.Nombre, r.Ruc, r.RazonSocial, r.DiaVencimientoDefecto, r.ZonaHoraria, r.MoraHabilitada, r.EmpresaID)
}

type ComunidadUpdateRequest struct {
	Nombre                string `json:"nombre"`
	Ruc                   string `json:"ruc"`
	RazonSocial           string `json:"razon_social"`
	DiaVencimientoDefecto string `json:"dia_vencimiento_defecto"`
	ZonaHoraria           string `json:"zona_horaria"`
	MoraHabilitada        bool   `json:"mora_habilitada"`
	EmpresaID             string `json:"empresa_id"`
}

func (r ComunidadUpdateRequest) Validate() error {
	return validateComunidadFields(r.Nombre, r.Ruc, r.RazonSocial, r.DiaVencimientoDefecto, r.ZonaHoraria, r.MoraHabilitada, r.EmpresaID)
}

func validateComunidadFields(nombre string, ruc string, razonSocial string, diaVencimientoDefecto string, zonaHoraria string, moraHabilitada bool, empresaID string) error {
	if strings.TrimSpace(nombre) == "" {
		return errors.New("nombre is required")
	}
	if strings.TrimSpace(ruc) == "" {
		return errors.New("ruc is required")
	}
	if strings.TrimSpace(razonSocial) == "" {
		return errors.New("razon_social is required")
	}
	if strings.TrimSpace(diaVencimientoDefecto) == "" {
		return errors.New("dia_vencimiento_defecto is required")
	}
	if strings.TrimSpace(zonaHoraria) == "" {
		return errors.New("zona_horaria is required")
	}
	if strings.TrimSpace(empresaID) == "" {
		return errors.New("empresa_id is required")
	}
	return nil
}
