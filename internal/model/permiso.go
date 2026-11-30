package model

type Permiso struct {
	PermisoId int `json:"permiso_id"`
	Base
	Nombre string `json:"nombre"`
}
