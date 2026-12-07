package request

import (
	"errors"
	"strings"
)

type CaracteristicaInsertRequest struct {
	ID           int    `json:"caracteristica_id"`
	Codigo       string `json:"codigo"`
	Nombre       string `json:"nombre"`
	UnidadMedida string `json:"unidad_medida"`
	Estado       string `json:"estado"`
}

func (r CaracteristicaInsertRequest) Validate() error {
	if r.ID < 0 {
		return errors.New("id must not be negative")
	}
	return validateCaracteristicaFields(r.Codigo, r.Nombre, r.Estado)
}

type CaracteristicaUpdateRequest struct {
	Codigo       string `json:"codigo"`
	Nombre       string `json:"nombre"`
	UnidadMedida string `json:"unidad_medida"`
	Estado       string `json:"estado"`
}

func (r CaracteristicaUpdateRequest) Validate() error {
	return validateCaracteristicaFields(r.Codigo, r.Nombre, r.Estado)
}

// validateCaracteristicaFields: unidad_medida es opcional (diccionario v2.3).
func validateCaracteristicaFields(codigo string, nombre string, estado string) error {
	if strings.TrimSpace(codigo) == "" {
		return errors.New("codigo is required")
	}
	if strings.TrimSpace(nombre) == "" {
		return errors.New("nombre is required")
	}
	if strings.TrimSpace(estado) == "" {
		return errors.New("estado is required")
	}
	return nil
}
