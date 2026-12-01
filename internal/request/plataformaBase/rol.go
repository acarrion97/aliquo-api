package request

import (
	"errors"
	"strings"
)

type RolInsertRequest struct {
	ID     string `json:"rol_id"`
	Nombre string `json:"nombre"`
}

func (r RolInsertRequest) Validate() error {
	if r.ID != "" && strings.TrimSpace(r.ID) == "" {
		return errors.New("id must not be blank")
	}
	return validateRolFields(r.Nombre)
}

type RolUpdateRequest struct {
	Nombre string `json:"nombre"`
}

func (r RolUpdateRequest) Validate() error {
	return validateRolFields(r.Nombre)
}

func validateRolFields(nombre string) error {
	if strings.TrimSpace(nombre) == "" {
		return errors.New("nombre is required")
	}
	return nil
}
