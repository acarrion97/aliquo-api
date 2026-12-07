package model

import (
	"time"
)

// PermisoDocumento: autorizacion individual de acceso a documentos durante
// una vigencia (Documento Maestro v2.3, seccion 10.5). No tiene estado
// propio: la vigencia deriva del par de fechas.
type PermisoDocumento struct {
	PermisoDocumentoId int        `json:"permiso_documento_id"`
	ComunidadId        int        `json:"comunidad_id"`
	DocumentoId        int        `json:"documento_id"`
	PersonaId          int        `json:"persona_id"`
	OtorgadoPor        int        `json:"otorgado_por"`
	VigenteDesde       time.Time  `json:"vigente_desde"`
	VigenteHasta       *time.Time `json:"vigente_hasta"`
}
