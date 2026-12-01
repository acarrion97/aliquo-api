package request

import (
	"errors"
	"strings"
)

type PersonaInsertRequest struct {
	ID                   string `json:"persona_id"`
	Nombres              string `json:"nombres"`
	Apellidos            string `json:"apellidos"`
	Genero               string `json:"genero"`
	TipoIdentificacion   string `json:"tipo_identificacion"`
	NumeroIdentificacion string `json:"numero_identificacion"`
	Email                string `json:"email"`
	EmpresaID            string `json:"empresa_id"`
	Telefono             string `json:"telefono"`
}

func (r PersonaInsertRequest) Validate() error {
	if r.ID != "" && strings.TrimSpace(r.ID) == "" {
		return errors.New("id must not be blank")
	}
	return validatePersonaFields(r.Nombres, r.Apellidos, r.Genero, r.TipoIdentificacion, r.NumeroIdentificacion, r.Email, r.EmpresaID, r.Telefono)
}

type PersonaUpdateRequest struct {
	Nombres              string `json:"nombres"`
	Apellidos            string `json:"apellidos"`
	Genero               string `json:"genero"`
	TipoIdentificacion   string `json:"tipo_identificacion"`
	NumeroIdentificacion string `json:"numero_identificacion"`
	Email                string `json:"email"`
	EmpresaID            string `json:"empresa_id"`
	Telefono             string `json:"telefono"`
}

func (r PersonaUpdateRequest) Validate() error {
	return validatePersonaFields(r.Nombres, r.Apellidos, r.Genero, r.TipoIdentificacion, r.NumeroIdentificacion, r.Email, r.EmpresaID, r.Telefono)
}

func validatePersonaFields(nombres string, apellidos string, genero string, tipoIdentificacion string, numeroIdentificacion string, email string, empresaID string, telefono string) error {
	if strings.TrimSpace(nombres) == "" {
		return errors.New("nombres is required")
	}
	if strings.TrimSpace(apellidos) == "" {
		return errors.New("apellidos is required")
	}
	if strings.TrimSpace(genero) == "" {
		return errors.New("genero is required")
	}
	if strings.TrimSpace(tipoIdentificacion) == "" {
		return errors.New("tipo_identificacion is required")
	}
	if strings.TrimSpace(numeroIdentificacion) == "" {
		return errors.New("numero_identificacion is required")
	}
	if strings.TrimSpace(email) == "" {
		return errors.New("email is required")
	}
	if strings.TrimSpace(empresaID) == "" {
		return errors.New("empresa_id is required")
	}
	if strings.TrimSpace(telefono) == "" {
		return errors.New("telefono is required")
	}
	return nil
}
