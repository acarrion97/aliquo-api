package model

type Usuario struct {
	UsuarioId int `json:"usuario_id"`
	Base
	NombreUsuario         string `json:"nombre_usuario"`
	Email                 string `json:"email"`
	PasswordTemporalHasta string `json:"password_temporal_hasta"`
	EmpresaID             int    `json:"empresa_id"`
}
