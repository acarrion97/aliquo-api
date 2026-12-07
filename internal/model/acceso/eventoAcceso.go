package model

import "time"

// EventoAcceso: bitacora de validaciones, decisiones, ingresos, salidas y
// correcciones de acceso (Documento Maestro v2.3, seccion 10.4). No lleva
// estado propio: el ciclo de vida se deriva de su resultado.
type EventoAcceso struct {
	EventoAccesoId      int       `json:"evento_acceso_id"`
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
	FechaCreacion       time.Time `json:"fecha_creacion"`
	UnidadId            *int      `json:"unidad_id"`
	ClaveIdempotencia   string    `json:"clave_idempotencia"`
	IdentidadVerificada *bool     `json:"identidad_verificada"`
}
