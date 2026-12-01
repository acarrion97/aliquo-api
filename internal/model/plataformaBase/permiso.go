package model

import basemodel "github.com/acarrion97/aliquo-api/internal/model"

type Permiso struct {
	PermisoId int `json:"permiso_id"`
	basemodel.Base
	Nombre string `json:"nombre"`
}
