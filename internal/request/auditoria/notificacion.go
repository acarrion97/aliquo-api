package request

import (
	"errors"
	"strings"
	"time"
)

type NotificacionInsertRequest struct {
	ID                      int        `json:"notificacion_id"`
	Titulo                  string     `json:"titulo"`
	Tipo                    string     `json:"tipo"`
	Cuerpo                  string     `json:"cuerpo"`
	ComunidadId             int        `json:"comunidad_id"`
	PlantillaNotificacionId *int       `json:"plantilla_notificacion_id"`
	ProgramadaPara          *time.Time `json:"programada_para"`
	ClaveIdempotencia       string     `json:"clave_idempotencia"`
}

func (r NotificacionInsertRequest) Validate() error {
	if r.ID < 0 {
		return errors.New("id must not be negative")
	}
	return validateNotificacionFields(r.Titulo, r.Tipo, r.Cuerpo, r.ComunidadId, r.ProgramadaPara)
}

type NotificacionUpdateRequest struct {
	Titulo                  string     `json:"titulo"`
	Tipo                    string     `json:"tipo"`
	Cuerpo                  string     `json:"cuerpo"`
	ComunidadId             int        `json:"comunidad_id"`
	PlantillaNotificacionId *int       `json:"plantilla_notificacion_id"`
	ProgramadaPara          *time.Time `json:"programada_para"`
	ClaveIdempotencia       string     `json:"clave_idempotencia"`
}

func (r NotificacionUpdateRequest) Validate() error {
	return validateNotificacionFields(r.Titulo, r.Tipo, r.Cuerpo, r.ComunidadId, r.ProgramadaPara)
}

// validateNotificacionFields exige los campos NOT NULL del diccionario 10.6
// (titulo, tipo, cuerpo, comunidad_id y estado via select). plantilla y
// fecha programada son opcionales.
func validateNotificacionFields(titulo string, tipo string, cuerpo string, comunidadId int, programadaPara *time.Time) error {
	if strings.TrimSpace(titulo) == "" {
		return errors.New("titulo is required")
	}
	if len(titulo) > 30 {
		return errors.New("titulo must be at most 30 characters")
	}
	if strings.TrimSpace(tipo) == "" {
		return errors.New("tipo is required")
	}
	if strings.TrimSpace(cuerpo) == "" {
		return errors.New("cuerpo is required")
	}
	if comunidadId <= 0 {
		return errors.New("comunidad_id is required")
	}
	if programadaPara != nil && programadaPara.IsZero() {
		return errors.New("programada_para must be a valid instant")
	}
	return nil
}
