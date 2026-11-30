package resource

import (
	"github.com/henvisi-1994/api-golang/internal/model"
)

type RolPermisoResource struct {
	ID        int             `json:"mebresia_id"`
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
