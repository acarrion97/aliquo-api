package model

import basemodel "github.com/acarrion97/aliquo-api/internal/model"

type RolPermiso struct {
	RolPermisoId int `json:"rol_permiso_id"`
	basemodel.Base
	RolID     int `json:"rol_id"`
	PermisoID int `json:"permiso_id"`
}
