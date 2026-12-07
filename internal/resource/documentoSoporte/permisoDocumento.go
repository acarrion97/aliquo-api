package resource

import (
	"time"

	model "github.com/acarrion97/aliquo-api/internal/model/documentoSoporte"
)

type PermisoDocumentoResource struct {
	ID           int        `json:"permiso_documento_id"`
	ComunidadId  int        `json:"comunidad_id"`
	DocumentoId  int        `json:"documento_id"`
	PersonaId    int        `json:"persona_id"`
	OtorgadoPor  int        `json:"otorgado_por"`
	VigenteDesde time.Time  `json:"vigente_desde"`
	VigenteHasta *time.Time `json:"vigente_hasta"`
}

func NewPermisoDocumentoResource(permiso model.PermisoDocumento) PermisoDocumentoResource {
	return PermisoDocumentoResource{
		ID:           permiso.PermisoDocumentoId,
		ComunidadId:  permiso.ComunidadId,
		DocumentoId:  permiso.DocumentoId,
		PersonaId:    permiso.PersonaId,
		OtorgadoPor:  permiso.OtorgadoPor,
		VigenteDesde: permiso.VigenteDesde,
		VigenteHasta: permiso.VigenteHasta,
	}
}
