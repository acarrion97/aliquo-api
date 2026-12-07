package request

import (
	"errors"
	"strings"
	"time"
)

type SesionDispositivoInsertRequest struct {
	ID                  int        `json:"sesion_dispositivo_id"`
	DispositivoAccesoId int        `json:"dispositivo_acceso_id"`
	ComunidadId         int        `json:"comunidad_id"`
	UsuarioId           int        `json:"usuario_id"`
	Inicio              time.Time  `json:"inicio"`
	Fin                 *time.Time `json:"fin"`
	Ip                  string     `json:"ip"`
	UserAgent           string     `json:"user_agent"`
	MotivoCierre        *string    `json:"motivo_cierre"`
	Estado              string     `json:"estado"`
}

func (r SesionDispositivoInsertRequest) Validate() error {
	if r.ID < 0 {
		return errors.New("id must not be negative")
	}
	return validateSesionDispositivoFields(r.DispositivoAccesoId, r.ComunidadId, r.UsuarioId, r.Inicio, r.Ip, r.UserAgent, r.Estado)
}

type SesionDispositivoUpdateRequest struct {
	DispositivoAccesoId int        `json:"dispositivo_acceso_id"`
	ComunidadId         int        `json:"comunidad_id"`
	UsuarioId           int        `json:"usuario_id"`
	Inicio              time.Time  `json:"inicio"`
	Fin                 *time.Time `json:"fin"`
	Ip                  string     `json:"ip"`
	UserAgent           string     `json:"user_agent"`
	MotivoCierre        *string    `json:"motivo_cierre"`
	Estado              string     `json:"estado"`
}

func (r SesionDispositivoUpdateRequest) Validate() error {
	return validateSesionDispositivoFields(r.DispositivoAccesoId, r.ComunidadId, r.UsuarioId, r.Inicio, r.Ip, r.UserAgent, r.Estado)
}

// validateSesionDispositivoFields: fin y motivo_cierre son opcionales; se
// llenan al cerrar la sesion. La IP se guarda con retencion restringida (10.4).
func validateSesionDispositivoFields(dispositivoAccesoId int, comunidadId int, usuarioId int, inicio time.Time, ip string, userAgent string, estado string) error {
	if dispositivoAccesoId <= 0 {
		return errors.New("dispositivo_acceso_id is required")
	}
	if comunidadId <= 0 {
		return errors.New("comunidad_id is required")
	}
	if usuarioId <= 0 {
		return errors.New("usuario_id is required")
	}
	if inicio.IsZero() {
		return errors.New("inicio is required")
	}
	if strings.TrimSpace(ip) == "" {
		return errors.New("ip is required")
	}
	if strings.TrimSpace(userAgent) == "" {
		return errors.New("user_agent is required")
	}
	if strings.TrimSpace(estado) == "" {
		return errors.New("estado is required")
	}
	return nil
}
