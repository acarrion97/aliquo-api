package request

import (
	"errors"
	"strings"
	"time"
)

type DocumentoInsertRequest struct {
	ID           int        `json:"documento_id"`
	Titulo       string     `json:"titulo"`
	Tipo         string     `json:"tipo"`
	Visibilidad  bool       `json:"visibilidad"`
	ComunidadId  int        `json:"comunidad_id"`
	UnidadId     *int       `json:"unidad_id"`
	PersonaId    *int       `json:"persona_id"`
	VigenteDesde *time.Time `json:"vigente_desde"`
	VigenteHasta *time.Time `json:"vigente_hasta"`
	Estado       string     `json:"estado"`
}

func (r DocumentoInsertRequest) Validate() error {
	if r.ID < 0 {
		return errors.New("id must not be negative")
	}
	return validateDocumentoFields(r.Titulo, r.Tipo, r.ComunidadId, r.Estado)
}

type DocumentoUpdateRequest struct {
	Titulo       string     `json:"titulo"`
	Tipo         string     `json:"tipo"`
	Visibilidad  bool       `json:"visibilidad"`
	ComunidadId  int        `json:"comunidad_id"`
	UnidadId     *int       `json:"unidad_id"`
	PersonaId    *int       `json:"persona_id"`
	VigenteDesde *time.Time `json:"vigente_desde"`
	VigenteHasta *time.Time `json:"vigente_hasta"`
	Estado       string     `json:"estado"`
}

func (r DocumentoUpdateRequest) Validate() error {
	return validateDocumentoFields(r.Titulo, r.Tipo, r.ComunidadId, r.Estado)
}

// validateDocumentoFields: unidad_id, persona_id y las vigencias son
// opcionales (10.5); tipo y estado se restringen por catalogo en la base.
func validateDocumentoFields(titulo string, tipo string, comunidadId int, estado string) error {
	if strings.TrimSpace(titulo) == "" {
		return errors.New("titulo is required")
	}
	if len(titulo) > 50 {
		return errors.New("titulo must be at most 50 characters")
	}
	if strings.TrimSpace(tipo) == "" {
		return errors.New("tipo is required")
	}
	if len(tipo) > 20 {
		return errors.New("tipo must be at most 20 characters")
	}
	if comunidadId <= 0 {
		return errors.New("comunidad_id is required")
	}
	if strings.TrimSpace(estado) == "" {
		return errors.New("estado is required")
	}
	return nil
}
