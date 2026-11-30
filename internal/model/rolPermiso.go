package model

type RolPermiso struct {
	RolPermisoId int `json:"rol_permiso_id"`
	Base
	RolID     int `json:"rol_id"`
	PermisoID int `json:"permiso_id"`
}
