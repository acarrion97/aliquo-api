package resource

import model "github.com/acarrion97/aliquo-api/internal/model/cobranzas"

type ConceptoCobroResource struct {
	ID          int    `json:"concepto_id"`
	ComunidadId int    `json:"comunidad_id"`
	Codigo      string `json:"codigo"`
	Nombre      string `json:"nombre"`
	Tipo        string `json:"tipo"`
	Estado      string `json:"estado"`
}

func NewConceptoCobroResource(concepto model.ConceptoCobro) ConceptoCobroResource {
	return ConceptoCobroResource{
		ID:          concepto.ConceptoId,
		ComunidadId: concepto.ComunidadId,
		Codigo:      concepto.Codigo,
		Nombre:      concepto.Nombre,
		Tipo:        concepto.Tipo,
		Estado:      concepto.Estado,
	}
}
