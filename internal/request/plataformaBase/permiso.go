package request

import (
	"errors"
	"strings"
)

type PermisoInsertRequest struct {
	ID     string `json:"permiso_id"`
	Nombre string `json:"nombre"`
}

func (r PermisoInsertRequest) Validate() error {
	if r.ID != "" && strings.TrimSpace(r.ID) == "" {
		return errors.New("id must not be blank")
	}
	return validatePermisoFields(r.Nombre)
}

type PermisoUpdateRequest struct {
	Nombre string `json:"nombre"`
}

func (r PermisoUpdateRequest) Validate() error {
	return validatePermisoFields(r.Nombre)
}

func validatePermisoFields(nombre string) error {
	if strings.TrimSpace(nombre) == "" {
		return errors.New("nombre is required")
	}
	return nil
}
