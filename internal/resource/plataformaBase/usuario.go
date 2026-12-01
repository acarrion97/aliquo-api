package resource

import "github.com/acarrion97/aliquo-api/internal/model/plataformaBase"

type UsuarioResource struct {
	ID                    int             `json:"usuario_id"`
	NombreUsuario         string          `json:"nombre_usuario"`
	Email                 string          `json:"email"`
	PasswordTemporalHasta string          `json:"password_temporal_hasta"`
	EmpresaID             int             `json:"empresa_id"`
	Empresa               EmpresaResource `json:"empresa"`
}

func NewUsuarioResource(usuario model.Usuario, empresa model.Empresa) UsuarioResource {
	return UsuarioResource{
		ID:                    usuario.UsuarioId,
		NombreUsuario:         usuario.NombreUsuario,
		Email:                 usuario.Email,
		PasswordTemporalHasta: usuario.PasswordTemporalHasta,
		EmpresaID:             usuario.EmpresaID,
		Empresa: EmpresaResource{empresa.EmpresaId,
			empresa.NombreComercial,
			empresa.RazonSocial,
			empresa.Ruc},
	}
}
