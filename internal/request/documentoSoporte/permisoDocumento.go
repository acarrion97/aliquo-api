package request

import (
	"errors"
	"time"
)

type PermisoDocumentoInsertRequest struct {
	ID           int        `json:"permiso_documento_id"`
	ComunidadId  int        `json:"comunidad_id"`
	DocumentoId  int        `json:"documento_id"`
	PersonaId    int        `json:"persona_id"`
	OtorgadoPor  int        `json:"otorgado_por"`
	VigenteDesde time.Time  `json:"vigente_desde"`
	VigenteHasta *time.Time `json:"vigente_hasta"`
}

func (r PermisoDocumentoInsertRequest) Validate() error {
	if r.ID < 0 {
		return errors.New("id must not be negative")
	}
	return validatePermisoDocumentoFields(r.ComunidadId, r.DocumentoId, r.PersonaId, r.OtorgadoPor, r.VigenteDesde, r.VigenteHasta)
}

type PermisoDocumentoUpdateRequest struct {
	ComunidadId  int        `json:"comunidad_id"`
	DocumentoId  int        `json:"documento_id"`
	PersonaId    int        `json:"persona_id"`
	OtorgadoPor  int        `json:"otorgado_por"`
	VigenteDesde time.Time  `json:"vigente_desde"`
	VigenteHasta *time.Time `json:"vigente_hasta"`
}

func (r PermisoDocumentoUpdateRequest) Validate() error {
	return validatePermisoDocumentoFields(r.ComunidadId, r.DocumentoId, r.PersonaId, r.OtorgadoPor, r.VigenteDesde, r.VigenteHasta)
}

// validatePermisoDocumentoFields: vigente_hasta es opcional (autorizacion
// abierta, 10.5); sin estado propio, la vigencia deriva de las fechas.
func validatePermisoDocumentoFields(comunidadId int, documentoId int, personaId int, otorgadoPor int, vigenteDesde time.Time, vigenteHasta *time.Time) error {
	if comunidadId <= 0 {
		return errors.New("comunidad_id is required")
	}
	if documentoId <= 0 {
		return errors.New("documento_id is required")
	}
	if personaId <= 0 {
		return errors.New("persona_id is required")
	}
	if otorgadoPor <= 0 {
		return errors.New("otorgado_por is required")
	}
	if vigenteDesde.IsZero() {
		return errors.New("vigente_desde is required")
	}
	if vigenteHasta != nil && !vigenteHasta.After(vigenteDesde) {
		return errors.New("vigente_hasta must be after vigente_desde")
	}
	return nil
}
