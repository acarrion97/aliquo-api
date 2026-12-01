package request

import (
	"errors"
	"strconv"
	"strings"
)

type UsuarioInsertRequest struct {
	ID                    string `json:"usuario_id"`
	NombreUsuario         string `json:"nombre_usuario"`
	Email                 string `json:"email"`
	PasswordTemporalHasta string `json:"password_temporal_hasta"`
	EmpresaID             string `json:"empresa_id"`
}

func (r UsuarioInsertRequest) Validate() error {
	if r.ID != "" && strings.TrimSpace(r.ID) == "" {
		return errors.New("id must not be blank")
	}
	return validateUsuarioFields(r.NombreUsuario, r.Email, r.PasswordTemporalHasta, r.EmpresaID)
}

type UsuarioUpdateRequest struct {
	NombreUsuario         string `json:"nombre_usuario"`
	Email                 string `json:"email"`
	PasswordTemporalHasta string `json:"password_temporal_hasta"`
	EmpresaID             int    `json:"empresa_id"`
}

func (r UsuarioUpdateRequest) Validate() error {
	return validateUsuarioFields(r.NombreUsuario, r.Email, r.PasswordTemporalHasta, strconv.Itoa(r.EmpresaID))
}

func validateUsuarioFields(nombreUsuario string, email string, passwordTemporalHasta string, empresaID string) error {
	if strings.TrimSpace(nombreUsuario) == "" {
		return errors.New("nombre_usuario is required")
	}
	if strings.TrimSpace(email) == "" {
		return errors.New("email is required")
	}
	if strings.TrimSpace(passwordTemporalHasta) == "" {
		return errors.New("password_temporal_hasta is required")
	}
	if strings.TrimSpace(empresaID) == "" {
		return errors.New("empresa_id is required")
	}
	return nil
}
