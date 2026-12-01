package model

import basemodel "github.com/acarrion97/aliquo-api/internal/model"

type Rol struct {
	RolId int `json:"rol_id"`
	basemodel.Base
	Nombre string `json:"nombre"`
}
