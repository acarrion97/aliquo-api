package resource

import "github.com/henvisi-1994/api-golang/internal/model"

type RolResource struct {
	ID     int    `json:"rol_id"`
	Nombre string `json:"nombre"`
}

func NewRolResource(rol model.Rol) RolResource {
	return RolResource{
		ID:     rol.RolId,
		Nombre: rol.Nombre,
	}
}
