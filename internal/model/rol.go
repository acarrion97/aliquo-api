package model

type Rol struct {
	RolId int `json:"rol_id"`
	Base
	Nombre string `json:"nombre"`
}
