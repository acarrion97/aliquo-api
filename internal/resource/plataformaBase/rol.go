package resource

import "github.com/acarrion97/aliquo-api/internal/model/plataformaBase"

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
