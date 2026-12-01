package model

import basemodel "github.com/acarrion97/aliquo-api/internal/model"

type Usuario struct {
	UsuarioId int `json:"usuario_id"`
	basemodel.Base
	NombreUsuario         string `json:"nombre_usuario"`
	Email                 string `json:"email"`
	PasswordTemporalHasta string `json:"password_temporal_hasta"`
	EmpresaID             int    `json:"empresa_id"`
}
