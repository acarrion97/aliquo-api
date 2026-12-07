package resource

import (
	"time"

	model "github.com/acarrion97/aliquo-api/internal/model/documentoSoporte"
)

type DocumentoResource struct {
	ID            int        `json:"documento_id"`
	Estado        string     `json:"estado"`
	Titulo        string     `json:"titulo"`
	Tipo          string     `json:"tipo"`
	Visibilidad   bool       `json:"visibilidad"`
	ComunidadId   int        `json:"comunidad_id"`
	UnidadId      *int       `json:"unidad_id"`
	PersonaId     *int       `json:"persona_id"`
	VigenteDesde  *time.Time `json:"vigente_desde"`
	VigenteHasta  *time.Time `json:"vigente_hasta"`
	FechaCreacion time.Time  `json:"fecha_creacion"`
}

func NewDocumentoResource(documento model.Documento) DocumentoResource {
	return DocumentoResource{
		ID:            documento.DocumentoId,
		Estado:        documento.Estado,
		Titulo:        documento.Titulo,
		Tipo:          documento.Tipo,
		Visibilidad:   documento.Visibilidad,
		ComunidadId:   documento.ComunidadId,
		UnidadId:      documento.UnidadId,
		PersonaId:     documento.PersonaId,
		VigenteDesde:  documento.VigenteDesde,
		VigenteHasta:  documento.VigenteHasta,
		FechaCreacion: documento.FechaCreacion,
	}
}
