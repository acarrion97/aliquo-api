package request

import (
	"errors"
	"strings"
	"time"
)

type GuardiaPuntoAccesoInsertRequest struct {
	ID            int        `json:"guardia_punto_acceso_id"`
	ComunidadId   int        `json:"comunidad_id"`
	UsuarioId     int        `json:"usuario_id"`
	PuntoAccesoId int        `json:"punto_acceso_id"`
	VigenteDesde  time.Time  `json:"vigente_desde"`
	VigenteHasta  *time.Time `json:"vigente_hasta"`
	Estado        string     `json:"estado"`
}

func (r GuardiaPuntoAccesoInsertRequest) Validate() error {
	if r.ID < 0 {
		return errors.New("id must not be negative")
	}
	return validateGuardiaPuntoAccesoFields(r.ComunidadId, r.UsuarioId, r.PuntoAccesoId, r.VigenteDesde, r.VigenteHasta, r.Estado)
}

type GuardiaPuntoAccesoUpdateRequest struct {
	ComunidadId   int        `json:"comunidad_id"`
	UsuarioId     int        `json:"usuario_id"`
	PuntoAccesoId int        `json:"punto_acceso_id"`
	VigenteDesde  time.Time  `json:"vigente_desde"`
	VigenteHasta  *time.Time `json:"vigente_hasta"`
	Estado        string     `json:"estado"`
}

func (r GuardiaPuntoAccesoUpdateRequest) Validate() error {
	return validateGuardiaPuntoAccesoFields(r.ComunidadId, r.UsuarioId, r.PuntoAccesoId, r.VigenteDesde, r.VigenteHasta, r.Estado)
}

// validateGuardiaPuntoAccesoFields: vigente_hasta es opcional para
// autorizaciones abiertas (10.4).
func validateGuardiaPuntoAccesoFields(comunidadId int, usuarioId int, puntoAccesoId int, vigenteDesde time.Time, vigenteHasta *time.Time, estado string) error {
	if comunidadId <= 0 {
		return errors.New("comunidad_id is required")
	}
	if usuarioId <= 0 {
		return errors.New("usuario_id is required")
	}
	if puntoAccesoId <= 0 {
		return errors.New("punto_acceso_id is required")
	}
	if vigenteDesde.IsZero() {
		return errors.New("vigente_desde is required")
	}
	if vigenteHasta != nil && !vigenteHasta.After(vigenteDesde) {
		return errors.New("vigente_hasta must be after vigente_desde")
	}
	if strings.TrimSpace(estado) == "" {
		return errors.New("estado is required")
	}
	return nil
}
