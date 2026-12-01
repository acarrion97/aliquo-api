package model

import basemodel "github.com/acarrion97/aliquo-api/internal/model"

import "time"

type Membresia struct {
	MembresiaID int `json:"membresia_id"`
	basemodel.Base
	UsuarioID    string     `json:"usuario_id"`
	ComunidadID  string     `json:"comunidad_id"`
	RolID        string     `json:"rol_id"`
	VigenteDesde time.Time  `json:"vigente_desde"`
	VigenteHasta *time.Time `json:"vigente_hasta,omitempty"` // Puntero por si la fecha fin puede ser nula (NULL)
}
