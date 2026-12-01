package request

import (
	"errors"
)

type RolPermisoInsertRequest struct {
	RolPermisoId int `json:"rol_permiso_id"`
	RolID        int `json:"rol_id"`
	PermisoID    int `json:"permiso_id"`
}

func (r RolPermisoInsertRequest) Validate() error {
	if r.RolID == 0 {
		return errors.New("rol_id is required")
	}
	if r.PermisoID == 0 {
		return errors.New("permiso_id is required")
	}
	return nil
}

type RolPermisoUpdateRequest struct {
	RolID     int `json:"rol_id"`
	PermisoID int `json:"permiso_id"`
}

func (r RolPermisoUpdateRequest) Validate() error {
	if r.RolID == 0 {
		return errors.New("rol_id is required")
	}
	if r.PermisoID == 0 {
		return errors.New("permiso_id is required")
	}
	return nil
}
