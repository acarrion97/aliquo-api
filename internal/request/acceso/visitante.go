package request

import (
	"errors"
	"strings"
)

type VisitanteInsertRequest struct {
	ID                   int     `json:"visitante_id"`
	Nombres              string  `json:"nombres"`
	Apellidos            string  `json:"apellidos"`
	TipoVisitante        string  `json:"tipo_visitante"`
	TelefonoContacto     *string `json:"telefono_contacto"`
	NumeroIdentificacion *string `json:"numero_identificacion"`
	TipoIdentificacion   *string `json:"tipo_identificacion"`
	ComunidadId          int     `json:"comunidad_id"`
	Estado               string  `json:"estado"`
}

func (r VisitanteInsertRequest) Validate() error {
	if r.ID < 0 {
		return errors.New("id must not be negative")
	}
	return validateVisitanteFields(r.Nombres, r.Apellidos, r.TipoVisitante, r.ComunidadId, r.Estado)
}

type VisitanteUpdateRequest struct {
	Nombres              string  `json:"nombres"`
	Apellidos            string  `json:"apellidos"`
	TipoVisitante        string  `json:"tipo_visitante"`
	TelefonoContacto     *string `json:"telefono_contacto"`
	NumeroIdentificacion *string `json:"numero_identificacion"`
	TipoIdentificacion   *string `json:"tipo_identificacion"`
	ComunidadId          int     `json:"comunidad_id"`
	Estado               string  `json:"estado"`
}

func (r VisitanteUpdateRequest) Validate() error {
	return validateVisitanteFields(r.Nombres, r.Apellidos, r.TipoVisitante, r.ComunidadId, r.Estado)
}

// validateVisitanteFields: telefono_contacto, numero_identificacion y
// tipo_identificacion son opcionales; se protegen como dato personal (10.4).
func validateVisitanteFields(nombres string, apellidos string, tipoVisitante string, comunidadId int, estado string) error {
	if strings.TrimSpace(nombres) == "" {
		return errors.New("nombres is required")
	}
	if strings.TrimSpace(apellidos) == "" {
		return errors.New("apellidos is required")
	}
	if strings.TrimSpace(tipoVisitante) == "" {
		return errors.New("tipo_visitante is required")
	}
	if comunidadId <= 0 {
		return errors.New("comunidad_id is required")
	}
	if strings.TrimSpace(estado) == "" {
		return errors.New("estado is required")
	}
	return nil
}
