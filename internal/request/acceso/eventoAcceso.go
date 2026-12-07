package request

import (
	"errors"
	"strings"
	"time"
)

type EventoAccesoInsertRequest struct {
	ID                  int       `json:"evento_acceso_id"`
	TipoEvento          string    `json:"tipo_evento"`
	Resultado           string    `json:"resultado"`
	Razon               *string   `json:"razon"`
	FechaOurrencia      time.Time `json:"fecha_ocurrencia"`
	InvitacionId        *int      `json:"invitacion_id"`
	PuntoAccesoId       int       `json:"punto_acceso_id"`
	GuardiaUsuarioId    int       `json:"guardia_usuario_id"`
	DispositivoAccesoId int       `json:"dispositivo_acceso_id"`
	ComunidadId         int       `json:"comunidad_id"`
	CredencialQrId      *int      `json:"credencial_qr_id"`
	EventoOrigenId      *int      `json:"evento_origen_id"`
	SesionDispositivoId int       `json:"sesion_dispositivo_id"`
	UnidadId            *int      `json:"unidad_id"`
	ClaveIdempotencia   string    `json:"clave_idempotencia"`
	IdentidadVerificada *bool     `json:"identidad_verificada"`
}

func (r EventoAccesoInsertRequest) Validate() error {
	if r.ID < 0 {
		return errors.New("id must not be negative")
	}
	return validateEventoAccesoFields(r.TipoEvento, r.Resultado, r.FechaOurrencia, r.PuntoAccesoId, r.GuardiaUsuarioId, r.DispositivoAccesoId, r.ComunidadId, r.SesionDispositivoId)
}

type EventoAccesoUpdateRequest struct {
	TipoEvento          string    `json:"tipo_evento"`
	Resultado           string    `json:"resultado"`
	Razon               *string   `json:"razon"`
	FechaOurrencia      time.Time `json:"fecha_ocurrencia"`
	InvitacionId        *int      `json:"invitacion_id"`
	PuntoAccesoId       int       `json:"punto_acceso_id"`
	GuardiaUsuarioId    int       `json:"guardia_usuario_id"`
	DispositivoAccesoId int       `json:"dispositivo_acceso_id"`
	ComunidadId         int       `json:"comunidad_id"`
	CredencialQrId      *int      `json:"credencial_qr_id"`
	EventoOrigenId      *int      `json:"evento_origen_id"`
	SesionDispositivoId int       `json:"sesion_dispositivo_id"`
	UnidadId            *int      `json:"unidad_id"`
	ClaveIdempotencia   string    `json:"clave_idempotencia"`
	IdentidadVerificada *bool     `json:"identidad_verificada"`
}

func (r EventoAccesoUpdateRequest) Validate() error {
	return validateEventoAccesoFields(r.TipoEvento, r.Resultado, r.FechaOurrencia, r.PuntoAccesoId, r.GuardiaUsuarioId, r.DispositivoAccesoId, r.ComunidadId, r.SesionDispositivoId)
}

// validateEventoAccesoFields: razon, invitacion_id, credencial_qr_id,
// evento_origen_id, unidad_id e identidad_verificada son opcionales; el QR
// desconocido no trae invitacion ni unidad (10.4).
func validateEventoAccesoFields(tipoEvento string, resultado string, fechaOurrencia time.Time, puntoAccesoId int, guardiaUsuarioId int, dispositivoAccesoId int, comunidadId int, sesionDispositivoId int) error {
	if strings.TrimSpace(tipoEvento) == "" {
		return errors.New("tipo_evento is required")
	}
	if strings.TrimSpace(resultado) == "" {
		return errors.New("resultado is required")
	}
	if fechaOurrencia.IsZero() {
		return errors.New("fecha_ocurrencia is required")
	}
	if puntoAccesoId <= 0 {
		return errors.New("punto_acceso_id is required")
	}
	if guardiaUsuarioId <= 0 {
		return errors.New("guardia_usuario_id is required")
	}
	if dispositivoAccesoId <= 0 {
		return errors.New("dispositivo_acceso_id is required")
	}
	if comunidadId <= 0 {
		return errors.New("comunidad_id is required")
	}
	if sesionDispositivoId <= 0 {
		return errors.New("sesion_dispositivo_id is required")
	}
	return nil
}
