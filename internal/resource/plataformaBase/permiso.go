package resource

import "github.com/acarrion97/aliquo-api/internal/model/plataformaBase"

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
