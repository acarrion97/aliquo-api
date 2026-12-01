package resource

import (
	"github.com/acarrion97/aliquo-api/internal/model/plataformaBase"
)

type RolPermisoResource struct {
	ID        int             `json:"membresia_id"`
	RolID     int             `json:"rol_id"`
	PermisoID int             `json:"permiso_id"`
	Rol       RolResource     `json:"rol"`
	Permiso   PermisoResource `json:"permiso"`
}

func NewRolPermisoResource(rolpermiso model.RolPermiso, rol model.Rol, permiso model.Permiso) RolPermisoResource {
	return RolPermisoResource{
		ID:        rolpermiso.RolPermisoId,
		RolID:     rolpermiso.RolID,
		PermisoID: rolpermiso.PermisoID,
		Rol: RolResource{
			rol.RolId,
			rol.Nombre,
		},
		Permiso: PermisoResource{
			permiso.PermisoId,
			permiso.Nombre,
		},
	}
}
