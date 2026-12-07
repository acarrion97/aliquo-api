package model

import basemodel "github.com/acarrion97/aliquo-api/internal/model"

// ConceptoCobro: catalogo por comunidad de conceptos de obligaciones
// residenciales (Documento Maestro v2.3, seccion 10.3).
type ConceptoCobro struct {
	ConceptoId int `json:"concepto_id"`
	basemodel.Base
	ComunidadId int    `json:"comunidad_id"`
	Codigo      string `json:"codigo"`
	Nombre      string `json:"nombre"`
	Tipo        string `json:"tipo"`
}
