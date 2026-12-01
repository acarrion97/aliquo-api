package resource

import (
	"time"

	"github.com/acarrion97/aliquo-api/internal/model/plataformaBase"
)

type MembresiaResource struct {
	ID           int               `json:"membresia_id"`
	UsuarioID    string            `json:"usuario_id"`
	ComunidadID  string            `json:"comunidad_id"`
	RolID        string            `json:"rol_id"`
	VigenteDesde time.Time         `json:"vigente_desde"`
	VigenteHasta *time.Time        `json:"vigente_hasta,omitempty"`
	Comunidad    ComunidadResource `json:"comunidad"`
	Usuario      UsuarioResource   `json:"usuario"`
}

func NewMembresiaResource(membresia model.Membresia, usuario model.Usuario, comunidad model.Comunidad) MembresiaResource {
	return MembresiaResource{
		ID:           membresia.MembresiaID,
		UsuarioID:    membresia.UsuarioID,
		ComunidadID:  membresia.ComunidadID,
		RolID:        membresia.RolID,
		VigenteDesde: membresia.VigenteDesde,
		VigenteHasta: membresia.VigenteHasta,
		Comunidad:    ComunidadResource{ID: comunidad.ComunidadId, Nombre: comunidad.Nombre},
		Usuario:      UsuarioResource{ID: usuario.UsuarioId, NombreUsuario: usuario.NombreUsuario},
	}
}
