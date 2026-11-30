package resource

import "github.com/henvisi-1994/api-golang/internal/model"

type PermisoResource struct {
	ID     int    `json:"permiso_id"`
	Nombre string `json:"nombre"`
}

func NewPermisoResource(permiso model.Permiso) PermisoResource {
	return PermisoResource{
		ID:     permiso.PermisoId,
		Nombre: permiso.Nombre,
	}
}
