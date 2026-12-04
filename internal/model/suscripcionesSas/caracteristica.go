package model

import basemodel "github.com/acarrion97/aliquo-api/internal/model"

// Caracteristica: catalogo de funcionalidades SaaS (Documento Maestro v2.3,
// seccion 10.2). unidad_medida es opcional.
type Caracteristica struct {
	CaracteristicaId int `json:"caracteristica_id"`
	basemodel.Base
	Codigo       string `json:"codigo"`
	Nombre       string `json:"nombre"`
	UnidadMedida string `json:"unidad_medida"`
}
