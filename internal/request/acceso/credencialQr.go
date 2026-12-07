package request

import (
	"errors"
	"strings"
	"time"
)

type CredencialQrInsertRequest struct {
	ID              int        `json:"credencial_qr_id"`
	TokenHash       string     `json:"token_hash"`
	FechaExpiracion time.Time  `json:"fecha_expiracion"`
	UsosConsumidos  int        `json:"usos_consumidos"`
	LimiteUsos      int        `json:"limite_usos"`
	InvitacionId    int        `json:"invitacion_id"`
	RevocadoEn      *time.Time `json:"revocado_en"`
	ComunidadId     int        `json:"comunidad_id"`
	Estado          string     `json:"estado"`
}

func (r CredencialQrInsertRequest) Validate() error {
	if r.ID < 0 {
		return errors.New("id must not be negative")
	}
	return validateCredencialQrFields(r.TokenHash, r.FechaExpiracion, r.UsosConsumidos, r.LimiteUsos, r.InvitacionId, r.ComunidadId, r.Estado)
}

type CredencialQrUpdateRequest struct {
	TokenHash       string     `json:"token_hash"`
	FechaExpiracion time.Time  `json:"fecha_expiracion"`
	UsosConsumidos  int        `json:"usos_consumidos"`
	LimiteUsos      int        `json:"limite_usos"`
	InvitacionId    int        `json:"invitacion_id"`
	RevocadoEn      *time.Time `json:"revocado_en"`
	ComunidadId     int        `json:"comunidad_id"`
	Estado          string     `json:"estado"`
}

func (r CredencialQrUpdateRequest) Validate() error {
	return validateCredencialQrFields(r.TokenHash, r.FechaExpiracion, r.UsosConsumidos, r.LimiteUsos, r.InvitacionId, r.ComunidadId, r.Estado)
}

// validateCredencialQrFields: revocado_en es opcional hasta revocar la
// credencial (10.4); el token viaja ya hasheado, nunca en claro.
func validateCredencialQrFields(tokenHash string, fechaExpiracion time.Time, usosConsumidos int, limiteUsos int, invitacionId int, comunidadId int, estado string) error {
	if strings.TrimSpace(tokenHash) == "" {
		return errors.New("token_hash is required")
	}
	if len(tokenHash) != 64 {
		return errors.New("token_hash must be 64 characters")
	}
	if fechaExpiracion.IsZero() {
		return errors.New("fecha_expiracion is required")
	}
	if usosConsumidos < 0 {
		return errors.New("usos_consumidos must not be negative")
	}
	if limiteUsos < 1 {
		return errors.New("limite_usos must be greater than zero")
	}
	if usosConsumidos > limiteUsos {
		return errors.New("usos_consumidos must not exceed limite_usos")
	}
	if invitacionId <= 0 {
		return errors.New("invitacion_id is required")
	}
	if comunidadId <= 0 {
		return errors.New("comunidad_id is required")
	}
	if strings.TrimSpace(estado) == "" {
		return errors.New("estado is required")
	}
	return nil
}
