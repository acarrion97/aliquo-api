package request

import (
	"errors"
	"strings"
)

type TicketInsertRequest struct {
	ID            int    `json:"ticket_id"`
	ComunidadId   int    `json:"comunidad_id"`
	SolicitanteId int    `json:"solicitante_id"`
	ResponsableId *int   `json:"responsable_id"`
	Prioridad     string `json:"prioridad"`
	UnidadId      int    `json:"unidad_id"`
	Categoria     string `json:"categoria"`
	Titulo        string `json:"titulo"`
	Descripcion   string `json:"descripcion"`
	Estado        string `json:"estado"`
}

func (r TicketInsertRequest) Validate() error {
	if r.ID < 0 {
		return errors.New("id must not be negative")
	}
	return validateTicketFields(r.ComunidadId, r.SolicitanteId, r.Prioridad, r.UnidadId, r.Categoria, r.Titulo, r.Descripcion, r.Estado)
}

type TicketUpdateRequest struct {
	ComunidadId   int    `json:"comunidad_id"`
	SolicitanteId int    `json:"solicitante_id"`
	ResponsableId *int   `json:"responsable_id"`
	Prioridad     string `json:"prioridad"`
	UnidadId      int    `json:"unidad_id"`
	Categoria     string `json:"categoria"`
	Titulo        string `json:"titulo"`
	Descripcion   string `json:"descripcion"`
	Estado        string `json:"estado"`
}

func (r TicketUpdateRequest) Validate() error {
	return validateTicketFields(r.ComunidadId, r.SolicitanteId, r.Prioridad, r.UnidadId, r.Categoria, r.Titulo, r.Descripcion, r.Estado)
}

// validateTicketFields: responsable_id es opcional hasta asignar gestion
// (10.5); titulo se limita a 30 caracteres segun el diccionario.
func validateTicketFields(comunidadId int, solicitanteId int, prioridad string, unidadId int, categoria string, titulo string, descripcion string, estado string) error {
	if comunidadId <= 0 {
		return errors.New("comunidad_id is required")
	}
	if solicitanteId <= 0 {
		return errors.New("solicitante_id is required")
	}
	if strings.TrimSpace(prioridad) == "" {
		return errors.New("prioridad is required")
	}
	if len(prioridad) > 20 {
		return errors.New("prioridad must be at most 20 characters")
	}
	if unidadId <= 0 {
		return errors.New("unidad_id is required")
	}
	if strings.TrimSpace(categoria) == "" {
		return errors.New("categoria is required")
	}
	if len(categoria) > 20 {
		return errors.New("categoria must be at most 20 characters")
	}
	if strings.TrimSpace(titulo) == "" {
		return errors.New("titulo is required")
	}
	if len(titulo) > 30 {
		return errors.New("titulo must be at most 30 characters")
	}
	if strings.TrimSpace(descripcion) == "" {
		return errors.New("descripcion is required")
	}
	if strings.TrimSpace(estado) == "" {
		return errors.New("estado is required")
	}
	return nil
}
