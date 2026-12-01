package request

import (
	"errors"
	"strings"
	"time"
)

type MembresiaInsertRequest struct {
	ID           string     `json:"membresia_id"`
	UsuarioID    string     `json:"usuario_id"`
	ComunidadID  string     `json:"comunidad_id"`
	RolID        string     `json:"rol_id"`
	VigenteDesde time.Time  `json:"vigente_desde"`
	VigenteHasta *time.Time `json:"vigente_hasta,omitempty"`
}

func (r MembresiaInsertRequest) Validate() error {
	if r.ID != "" && strings.TrimSpace(r.ID) == "" {
		return errors.New("id must not be blank")
	}
	return validateMebresiaFields(r.UsuarioID, r.ComunidadID, r.RolID, r.VigenteDesde, r.VigenteHasta)
}

type MebresiaUpdateRequest struct {
	UsuarioID    string     `json:"usuario_id"`
	ComunidadID  string     `json:"comunidad_id"`
	RolID        string     `json:"rol_id"`
	VigenteDesde time.Time  `json:"vigente_desde"`
	VigenteHasta *time.Time `json:"vigente_hasta,omitempty"`
}

func (r MebresiaUpdateRequest) Validate() error {
	return validateMebresiaFields(r.UsuarioID, r.ComunidadID, r.RolID, r.VigenteDesde, r.VigenteHasta)
}

func validateMebresiaFields(usuarioID string, comunidadID string, rolID string, vigenteDesde time.Time, vigenteHasta *time.Time) error {
	if strings.TrimSpace(usuarioID) == "" {
		return errors.New("usuario_id is required")
	}
	if strings.TrimSpace(comunidadID) == "" {
		return errors.New("comunidad_id is required")
	}
	if strings.TrimSpace(rolID) == "" {
		return errors.New("rol_id is required")
	}
	if vigenteDesde.IsZero() {
		return errors.New("vigente_desde is required")
	}
	return nil
}
