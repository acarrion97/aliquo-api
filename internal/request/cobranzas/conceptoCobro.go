package request

import (
	"errors"
	"strings"
)

type ConceptoCobroInsertRequest struct {
	ID          int    `json:"concepto_id"`
	ComunidadId int    `json:"comunidad_id"`
	Codigo      string `json:"codigo"`
	Nombre      string `json:"nombre"`
	Tipo        string `json:"tipo"`
	Estado      string `json:"estado"`
}

func (r ConceptoCobroInsertRequest) Validate() error {
	if r.ID < 0 {
		return errors.New("id must not be negative")
	}
	return validateConceptoCobroFields(r.ComunidadId, r.Codigo, r.Nombre, r.Tipo, r.Estado)
}

type ConceptoCobroUpdateRequest struct {
	ComunidadId int    `json:"comunidad_id"`
	Codigo      string `json:"codigo"`
	Nombre      string `json:"nombre"`
	Tipo        string `json:"tipo"`
	Estado      string `json:"estado"`
}

func (r ConceptoCobroUpdateRequest) Validate() error {
	return validateConceptoCobroFields(r.ComunidadId, r.Codigo, r.Nombre, r.Tipo, r.Estado)
}

// validateConceptoCobroFields: campos no nulos del diccionario v2.3 (10.3).
func validateConceptoCobroFields(comunidadId int, codigo string, nombre string, tipo string, estado string) error {
	if comunidadId <= 0 {
		return errors.New("comunidad_id is required")
	}
	if strings.TrimSpace(codigo) == "" {
		return errors.New("codigo is required")
	}
	if strings.TrimSpace(nombre) == "" {
		return errors.New("nombre is required")
	}
	if strings.TrimSpace(tipo) == "" {
		return errors.New("tipo is required")
	}
	if strings.TrimSpace(estado) == "" {
		return errors.New("estado is required")
	}
	return nil
}
