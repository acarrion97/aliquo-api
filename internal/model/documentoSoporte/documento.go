package model

import (
	"time"

	basemodel "github.com/acarrion97/aliquo-api/internal/model"
)

// Documento: expediente documental por comunidad, unidad o persona y
// vigencia (Documento Maestro v2.3, seccion 10.5).
type Documento struct {
	DocumentoId int `json:"documento_id"`
	basemodel.Base
	Titulo       string     `json:"titulo"`
	Tipo         string     `json:"tipo"`
	Visibilidad  bool       `json:"visibilidad"`
	ComunidadId  int        `json:"comunidad_id"`
	UnidadId     *int       `json:"unidad_id"`
	PersonaId    *int       `json:"persona_id"`
	VigenteDesde *time.Time `json:"vigente_desde"`
	VigenteHasta *time.Time `json:"vigente_hasta"`
}
