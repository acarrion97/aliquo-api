package model

import basemodel "github.com/acarrion97/aliquo-api/internal/model"

// PuntoAcceso: garita o punto fisico de acceso de la comunidad
// (Documento Maestro v2.3, seccion 10.4).
type PuntoAcceso struct {
	PuntoAccesoId int `json:"punto_acceso_id"`
	basemodel.Base
	Nombre      string `json:"nombre"`
	Tipo        string `json:"tipo"`
	Direccion   string `json:"direccion"`
	ComunidadId int    `json:"comunidad_id"`
}
